package qqbotgateway

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/coder/websocket"
)

const (
	// QQ 开放平台 v2 Intents：GROUP_AND_C2C_EVENT（群聊与单聊事件）。
	qqIntentGroupAndC2C = 1 << 25

	qqOpDispatch       = 0
	qqOpHeartbeat      = 1
	qqOpIdentify       = 2
	qqOpReconnect      = 7
	qqOpInvalidSession = 9
	qqOpHello          = 10
	qqOpHeartbeatAck   = 11
)

const defaultTriggerRefreshInterval = 30 * time.Second

// Gateway 负责连接 QQ WebSocket 网关、接收群消息事件、调用 sub2api 并被动回复。
type Gateway struct {
	cfg                    Config
	qq                     *QQClient
	backend                *BackendClient
	logger                 *slog.Logger
	dedupe                 *dedupeCache
	heartbeatWait          time.Duration // 测试可缩短；0 表示按 QQ Hello 下发的间隔
	triggerRefreshInterval time.Duration // 测试可缩短；0 表示默认 30 秒
	triggersMu             sync.RWMutex
	triggers               TriggerWords
}

// NewGateway 创建机器人网关。
func NewGateway(cfg Config, logger *slog.Logger) *Gateway {
	if logger == nil {
		logger = slog.Default()
	}
	return &Gateway{
		cfg:      cfg,
		qq:       NewQQClient(cfg),
		backend:  NewBackendClient(cfg),
		logger:   logger,
		dedupe:   newDedupeCache(2*time.Minute, 4096),
		triggers: DefaultTriggerWords(),
	}
}

func (g *Gateway) triggersSnapshot() TriggerWords {
	g.triggersMu.RLock()
	defer g.triggersMu.RUnlock()
	return g.triggers
}

func (g *Gateway) setTriggers(triggers TriggerWords) {
	if triggers.isEmpty() {
		triggers = DefaultTriggerWords()
	}
	g.triggersMu.Lock()
	g.triggers = triggers
	g.triggersMu.Unlock()
}

// refreshTriggers 从 sub2api 拉取后台配置的触发词；失败时沿用当前配置（启动默认）。
func (g *Gateway) refreshTriggers(ctx context.Context) {
	reqCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	triggers, err := g.backend.FetchTriggers(reqCtx)
	if err != nil {
		g.logger.Debug("拉取 QQ 触发词配置失败，沿用当前触发词", "error", err)
		return
	}
	g.setTriggers(triggers)
}

func (g *Gateway) triggerRefreshLoop(ctx context.Context) {
	interval := g.triggerRefreshInterval
	if interval <= 0 {
		interval = defaultTriggerRefreshInterval
	}
	g.refreshTriggers(ctx)
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			g.refreshTriggers(ctx)
		}
	}
}

type wsPayload struct {
	Op int             `json:"op"`
	S  *int64          `json:"s,omitempty"`
	T  string          `json:"t,omitempty"`
	D  json.RawMessage `json:"d,omitempty"`
}

// Run 启动长连接循环，断线自动重连，直到 ctx 取消。
func (g *Gateway) Run(ctx context.Context) error {
	go g.triggerRefreshLoop(ctx)
	backoff := time.Second
	const maxBackoff = 30 * time.Second
	for {
		if ctx.Err() != nil {
			return nil
		}
		started := time.Now()
		err := g.runOnce(ctx)
		if ctx.Err() != nil {
			return nil
		}
		if time.Since(started) > 30*time.Second {
			backoff = time.Second
		}
		if err != nil {
			g.logger.Warn("qq bot gateway 连接中断，准备重连", "error", err, "backoff", backoff.String())
		}
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(backoff):
		}
		backoff *= 2
		if backoff > maxBackoff {
			backoff = maxBackoff
		}
	}
}

func (g *Gateway) runOnce(ctx context.Context) error {
	wsURL, err := g.qq.GatewayURL(ctx)
	if err != nil {
		return err
	}
	conn, _, err := websocket.Dial(ctx, wsURL, nil)
	if err != nil {
		return fmt.Errorf("连接 QQ WebSocket 失败: %w", err)
	}
	defer conn.CloseNow()

	connCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	go func() {
		<-connCtx.Done()
		conn.CloseNow()
	}()

	var writeMu sync.Mutex
	send := func(payload any) error {
		raw, err := json.Marshal(payload)
		if err != nil {
			return err
		}
		writeCtx, writeCancel := context.WithTimeout(connCtx, 5*time.Second)
		defer writeCancel()
		writeMu.Lock()
		defer writeMu.Unlock()
		return conn.Write(writeCtx, websocket.MessageText, raw)
	}

	// 先读取 op10 Hello，拿到心跳间隔。
	var hello wsPayload
	if err := readWSMessage(connCtx, conn, &hello); err != nil {
		return fmt.Errorf("读取 QQ Hello 失败: %w", err)
	}
	if hello.Op != qqOpHello {
		return fmt.Errorf("期望 QQ Hello(op10)，实际 op=%d", hello.Op)
	}
	var helloData struct {
		HeartbeatInterval int `json:"heartbeat_interval"`
	}
	_ = json.Unmarshal(hello.D, &helloData)
	interval := time.Duration(helloData.HeartbeatInterval) * time.Millisecond
	if interval <= 0 {
		interval = 30 * time.Second
	}
	if g.heartbeatWait > 0 {
		interval = g.heartbeatWait
	}

	// Identify：使用 AppAccessToken 鉴权，订阅群聊与单聊事件。
	token, err := g.qq.AccessToken(connCtx)
	if err != nil {
		return err
	}
	if err := send(map[string]any{
		"op": qqOpIdentify,
		"d": map[string]any{
			"token":   "QQBot " + token,
			"intents": qqIntentGroupAndC2C,
			"shard":   []int{0, 1},
			"properties": map[string]string{
				"$os":      "linux",
				"$browser": "sub2api-qqbot-gateway",
				"$device":  "sub2api-qqbot-gateway",
			},
		},
	}); err != nil {
		return fmt.Errorf("发送 QQ Identify 失败: %w", err)
	}

	var seqMu sync.Mutex
	var lastSeq *int64
	var lastAck atomic.Int64
	lastAck.Store(time.Now().UnixNano())

	// 心跳协程：按间隔发送 op1，超过 2 个周期未收到 op11 ACK 判定连接失效。
	heartbeatDone := make(chan struct{})
	go func() {
		defer close(heartbeatDone)
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-connCtx.Done():
				return
			case <-ticker.C:
				if time.Since(time.Unix(0, lastAck.Load())) > 2*interval+5*time.Second {
					cancel()
					return
				}
				seqMu.Lock()
				var d any
				if lastSeq != nil {
					d = *lastSeq
				}
				seqMu.Unlock()
				if err := send(map[string]any{"op": qqOpHeartbeat, "d": d}); err != nil {
					cancel()
					return
				}
			}
		}
	}()

	g.logger.Info("qq bot gateway 已连接 QQ WebSocket", "heartbeat_interval", interval.String())

	for {
		var payload wsPayload
		if err := readWSMessage(connCtx, conn, &payload); err != nil {
			select {
			case <-connCtx.Done():
				return errors.New("连接已关闭")
			default:
				return err
			}
		}
		switch payload.Op {
		case qqOpDispatch:
			if payload.S != nil {
				seqMu.Lock()
				seq := *payload.S
				lastSeq = &seq
				seqMu.Unlock()
			}
			g.handleDispatch(connCtx, payload)
		case qqOpHeartbeatAck:
			lastAck.Store(time.Now().UnixNano())
		case qqOpHeartbeat:
			seqMu.Lock()
			var d any
			if lastSeq != nil {
				d = *lastSeq
			}
			seqMu.Unlock()
			_ = send(map[string]any{"op": qqOpHeartbeat, "d": d})
		case qqOpReconnect:
			return errors.New("QQ 网关要求重连(op7)")
		case qqOpInvalidSession:
			return errors.New("QQ 会话失效(op9)")
		}
	}
}

func readWSMessage(ctx context.Context, conn *websocket.Conn, out any) error {
	_, data, err := conn.Read(ctx)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, out); err != nil {
		return fmt.Errorf("解析 QQ 网关消息失败: %w", err)
	}
	return nil
}

func (g *Gateway) handleDispatch(ctx context.Context, payload wsPayload) {
	g.logger.Debug("收到 QQ 网关事件", "event_type", payload.T)
	switch payload.T {
	case "GROUP_AT_MESSAGE_CREATE", "GROUP_MESSAGE_CREATE":
	default:
		return
	}
	var msg groupMessageEvent
	if err := json.Unmarshal(payload.D, &msg); err != nil {
		g.logger.Warn("解析 QQ 群消息事件失败", "error", err)
		return
	}
	g.handleGroupMessage(ctx, msg)
}

func (g *Gateway) handleGroupMessage(ctx context.Context, msg groupMessageEvent) {
	groupOpenID := strings.TrimSpace(msg.GroupOpenID)
	openID := msg.Author.ResolveOpenID()
	msgID := strings.TrimSpace(msg.ID)
	if groupOpenID == "" || openID == "" || msgID == "" {
		g.logger.Debug("忽略字段不完整的群消息事件", "group_openid", groupOpenID, "has_openid", openID != "", "has_msg_id", msgID != "")
		return
	}
	if !g.cfg.IsGroupAllowed(groupOpenID) {
		g.logger.Debug("忽略非网关白名单群消息", "group_openid", groupOpenID)
		return
	}
	cmd, ok := ParseCommandWithTriggers(msg.Content, g.triggersSnapshot())
	if !ok {
		g.logger.Debug("群消息未命中触发词，忽略", "group_openid", groupOpenID, "normalized", NormalizeContent(msg.Content))
		return
	}
	if g.dedupe.Seen(msgID, time.Now()) {
		g.logger.Debug("忽略重复事件", "msg_id", msgID)
		return
	}
	reqCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	reply, err := g.backend.Send(reqCtx, cmd, msgID, openID, groupOpenID)
	if err != nil {
		g.logger.Warn("调用 sub2api 机器人接口失败", "action", cmd.Action, "group_openid", groupOpenID, "msg_id", msgID, "error", err)
		return
	}
	reply = strings.TrimSpace(reply)
	if reply == "" {
		return
	}
	if err := g.qq.ReplyGroupMessage(reqCtx, groupOpenID, msgID, reply); err != nil {
		g.logger.Warn("发送 QQ 群回复失败", "action", cmd.Action, "group_openid", groupOpenID, "msg_id", msgID, "error", err)
		return
	}
	g.logger.Info("已处理 QQ 群消息", "action", cmd.Action, "group_openid", groupOpenID, "msg_id", msgID)
}
