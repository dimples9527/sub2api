package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/httpclient"
	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
	"github.com/Wei-Shaw/sub2api/internal/util/urlvalidator"
	"go.uber.org/zap"
)

const (
	// 逻辑题的单题超时。回答只有一句话，60s 足够。
	modelDegradationPerTaskTimeout = 60 * time.Second
	// 生成题的单题超时默认值。这题要吐整份作品源码（实测成品 10~14KB），
	// 上游慢起来远超预期：生产实测同一道题在 codex 系路由上要 354.9s，
	// 另两次直接撞满当时 6 分钟的上限被掐断；而同一模型在非 codex 分组
	// 只要 83~118s —— 这是上游路由速度差异，不是故障。
	//
	// 15 分钟是默认值，用户可在发起检测时按需调整（见下面的 Min/Max），
	// 让慢路由也能跑完，而不是把它误判成「上游超时」。
	modelDegradationRenderTaskTimeout = 15 * time.Minute
	// 生成题单题超时的可调范围。
	// 下限 1 分钟：比逻辑题的 60s 还短没有意义；上限 60 分钟：再长一轮检测就占用太久，
	// 用户等不下去，执行名额也被压住。
	modelDegradationRenderTaskTimeoutMin = time.Minute
	modelDegradationRenderTaskTimeoutMax = 60 * time.Minute
	// 失效窗口里「与生成题超时无关」的那部分秒数 = 逻辑题预算 + 收尾余量 + 宽限期。
	// 每轮检测的失效窗口 = 该轮自己的 render_timeout_seconds + 这个基数 —— 逐行算，
	// 选了 60 分钟的轮次才不会被按 15 分钟的窗口提前判失败。
	modelDegradationStaleBaseSeconds = int((modelDegradationPerTaskTimeout + time.Minute + modelDegradationStaleGrace) / time.Second)
	// 同时执行的检测任务数上限，避免批量发起打满上游与本地连接。
	modelDegradationMaxConcurrent = 4
	// 上游响应体读取上限，防止异常上游返回超大内容拖垮内存。
	modelDegradationMaxResponseBytes = 256 << 10
	// 错误信息里回显上游响应片段的长度上限。
	modelDegradationErrorSnippetLimit = 300
	// 列表查询默认与最大条数。
	modelDegradationDefaultListLimit = 20
	modelDegradationMaxListLimit     = 100
	// 管理端「上游主机」候选清单的条数上限。它只是给管理员挑选的选项列表，
	// 不需要覆盖全部历史主机。
	modelDegradationHistoryHostStatLimit = 100
	// 检测历史的保留窗口与条数上限（两道闸，见 PruneHistory）。
	// 体积几乎全在 model_audit_items.response（单条最多 modelDegradationMaxResponseBytes），
	// 一轮最多 2 道题 ⇒ 条数闸才是磁盘占用的硬顶：500 条 × 2 × 256KB ≈ 256MB。
	modelDegradationHistoryRetentionDays = 30
	modelDegradationHistoryMaxRuns       = 500
	// 单次 DELETE 的行数上限：分批删，别用一条语句锁住整张表。
	modelDegradationPruneBatchSize = 200
	// 判定 running 任务已失效的宽限期。
	modelDegradationStaleGrace = time.Minute
	// 读取上游模型列表的超时。这个请求比检测题轻得多。
	modelDegradationModelsTimeout = 20 * time.Second
	// Anthropic Messages 必须显式声明 API 版本，缺失会直接 400。
	modelDegradationAnthropicVersion = "2023-06-01"
	// Anthropic Messages 的 max_tokens 是必填项，且各代模型的上限并不一致：
	// 老 haiku / claude-2 / claude-3 只有 4096 或 8192，传超了直接 400；
	// 新一代 opus / sonnet 能到 32k 以上。因此这里分两档，默认值按模型名现算
	// （见 modelDegradationDefaultMaxOutputTokens），而不是像 chat / responses
	// 那样只用一个统一常量。
	//
	// 为什么不能统一压到 8192：opus 这类模型把思考与正文算进同一个预算，生成题
	// 又要求整份 SVG 源码（实测 11~31KB），8192 很容易在生成中途撞顶，整题只剩
	// 「未响应」（生产实测 claude-opus-5-5 跑到 98s 被截断）。也不能统一抬到 32k：
	// 老 haiku 会直接 400，把本来能跑的模型跑成失败。
	modelDegradationAnthropicMaxTokensLegacy = 8192
	modelDegradationAnthropicMaxTokensModern = 32000
	// chat / responses 的输出上限（含推理 token）。对齐 manxue-ai 的默认值：
	// 不封顶时推理模型会按模型自身极限思考生成（可达 128k），单题明显更慢、
	// 更容易撞上超时；封顶后思考与生成的总量可控。
	modelDegradationMaxOutputTokens = 16000
	// 每轮可覆盖的输出上限范围（token）。下限比逻辑题的一句话还小就没有意义；
	// 上限取 64000：再高的取值已超出在用模型的实际能力，只会换回一次 400。
	modelDegradationMaxOutputTokensMin = 1024
	modelDegradationMaxOutputTokensMax = 64000
	// 各协议在 Base URL 之后要拼的终端路径。
	modelDegradationChatCompletionsPath = "/chat/completions"
	modelDegradationResponsesPath       = "/responses"
	modelDegradationMessagesPath        = "/messages"
	// 模型列表路径。OpenAI 与 Anthropic 都是 {base}/v1/models。
	modelDegradationModelsPath = "/models"
)

// modelDegradationRunTotalTimeout 一轮检测的整体上限：逻辑题预算 + 该轮的生成题超时 + 收尾余量。
// 必须严格大于各题上限之和，否则生成题会被整体上限提前掐断。
func modelDegradationRunTotalTimeout(renderTimeout time.Duration) time.Duration {
	return modelDegradationPerTaskTimeout + renderTimeout + time.Minute
}

// modelDegradationRenderTimeout 把入参里的秒数解析成实际要用的单题超时。
// 未指定（<=0）落到默认值；这里的兜底只为容错，正常入参已由
// normalizeModelDegradationRenderTimeout 校验过。
func modelDegradationRenderTimeout(seconds int) time.Duration {
	if seconds <= 0 {
		return modelDegradationRenderTaskTimeout
	}
	return time.Duration(seconds) * time.Second
}

// normalizeModelDegradationRenderTimeout 校验并归一化生成题的单题超时（秒）。
//
// 未指定（<=0）落到默认值；超出可调范围直接拒绝 —— 放行一个离谱的值只会让用户
// 白等一轮，或者干脆在整体上限之外被掐断，两种都比一个明确的 400 差。
func normalizeModelDegradationRenderTimeout(seconds int) (int, error) {
	if seconds <= 0 {
		return int(modelDegradationRenderTaskTimeout / time.Second), nil
	}
	minSeconds := int(modelDegradationRenderTaskTimeoutMin / time.Second)
	maxSeconds := int(modelDegradationRenderTaskTimeoutMax / time.Second)
	if seconds < minSeconds || seconds > maxSeconds {
		return 0, fmt.Errorf("生成题超时需在 %d~%d 分钟之间", minSeconds/60, maxSeconds/60)
	}
	return seconds, nil
}

// normalizeModelDegradationMaxOutputTokens 校验并归一化每轮覆盖的输出上限（token）。
//
// 0 合法且含义是「不指定」—— 具体数值由协议与模型名决定（见
// modelDegradationDefaultMaxOutputTokens）。其余取值必须落在可调范围内：
// 放行一个超出模型能力的值只会换回一次难懂的 400，不如在这里明确拒绝。
func normalizeModelDegradationMaxOutputTokens(tokens int) (int, error) {
	if tokens <= 0 {
		return 0, nil
	}
	if tokens < modelDegradationMaxOutputTokensMin || tokens > modelDegradationMaxOutputTokensMax {
		return 0, fmt.Errorf(
			"输出上限需在 %d~%d tokens 之间",
			modelDegradationMaxOutputTokensMin,
			modelDegradationMaxOutputTokensMax,
		)
	}
	return tokens, nil
}

// modelDegradationLegacyClaudePattern 匹配「只能收 8192 max_tokens」的老一代 Claude。
//
// claude-2 / claude-2.1 / claude-3 / claude-3-5-sonnet / claude-instant 都在这一代；
// 后面必须紧跟分隔符或结尾，否则 claude-35 之类的幻名会被误判进来。
var modelDegradationLegacyClaudePattern = regexp.MustCompile(`claude-(?:2|3)(?:$|[-._@:])`)

// modelDegradationAnthropicNeedsLegacyMaxTokens 判断这个名字是否属于「只能收 8192」的一代。
//
// 名字里带 haiku 的一律保守：haiku 各代的上限普遍比 opus / sonnet 低一档。
// 认不出的名字按新一代处理 —— 这条链路本来就只在 Anthropic 协议下使用，绝大多数是
// Claude 家族；万一遇到真的老模型，上游会明确回 400 参数错误，比默认撞顶更好定位。
func modelDegradationAnthropicNeedsLegacyMaxTokens(modelID string) bool {
	name := strings.ToLower(strings.TrimSpace(modelID))
	if name == "" {
		return false
	}
	if strings.Contains(name, "haiku") || strings.Contains(name, "instant") {
		return true
	}
	return modelDegradationLegacyClaudePattern.MatchString(name)
}

// modelDegradationDefaultMaxOutputTokens 按协议与模型给出默认输出上限（token）。
//
// chat / responses 沿用统一值；messages 按模型分两档（见常量处的说明）。
func modelDegradationDefaultMaxOutputTokens(protocol, modelID string) int {
	if protocol != ModelDegradationProtocolMessages {
		return modelDegradationMaxOutputTokens
	}
	if modelDegradationAnthropicNeedsLegacyMaxTokens(modelID) {
		return modelDegradationAnthropicMaxTokensLegacy
	}
	return modelDegradationAnthropicMaxTokensModern
}

// modelDegradationEffectiveMaxOutputTokens 本次请求实际使用的输出上限：
// 用户显式指定优先，否则按协议与模型取默认档。
func modelDegradationEffectiveMaxOutputTokens(protocol, modelID string, configured int) int {
	if configured > 0 {
		return configured
	}
	return modelDegradationDefaultMaxOutputTokens(protocol, modelID)
}

// maxOutputTokens 本次检测实际使用的输出上限。入参在校验阶段已解析成确定值，
// 这里再兜一次默认档，避免老调用方（不带该字段）拿到 0 传给上游。
func (in ModelDegradationInput) maxOutputTokens() int {
	return modelDegradationEffectiveMaxOutputTokens(in.Protocol, in.ModelID, in.MaxOutputTokens)
}

// modelDegradationTerminalPaths 已知的终端路径，用来剥掉用户可能直接粘进来的完整端点。
// 顺序无关：这几个后缀互不为前缀。
var modelDegradationTerminalPaths = []string{
	modelDegradationChatCompletionsPath,
	modelDegradationResponsesPath,
	modelDegradationMessagesPath,
	modelDegradationModelsPath,
}

// modelDegradationEndpointPaths 依据用户填的 Base URL 与协议终端路径给出候选端点，按可能性从高到低。
//
// 用户通常只填一个域名（连 /v1 都不带），而各家网关的路径约定并不一致：
// OpenAI 与 Anthropic 的官方端点都是 {base}/v1/{path}，但也有网关只暴露 {base}/{path}。
// 因此先做归一化 —— 路径里没有版本段就补 /v1 —— 再给出「不补 /v1」的兜底候选，
// 由调用方在 404/405 时换下一个候选重试。
//
// 这条兜底不是可有可无的：光靠归一化，用户没有任何办法表达「这个网关就是不要 /v1」。
func modelDegradationEndpointPaths(baseURL, terminalPath string) []string {
	raw := strings.TrimSpace(baseURL)

	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return []string{strings.TrimRight(raw, "/") + terminalPath}
	}

	// 丢掉 query / fragment：端点路径必须拼在它们前面。
	// 同时剥掉用户可能粘进来的完整终端路径（…/v1/chat/completions），
	// 这样中途改协议也不用重新填地址。
	path := strings.TrimRight(parsed.Path, "/")
	for _, known := range modelDegradationTerminalPaths {
		if strings.HasSuffix(path, known) {
			path = strings.TrimRight(strings.TrimSuffix(path, known), "/")
			break
		}
	}

	base := parsed.Scheme + "://" + parsed.Host + path

	// 地址里已经带了版本段（…/v1、…/openai/v1）就不再自作主张补一次。
	if modelDegradationPathHasVersion(path) {
		return []string{base + terminalPath}
	}
	return []string{base + "/v1" + terminalPath, base + terminalPath}
}

// modelDegradationPathHasVersion 判断路径最后一段是否是版本段（v1 / v2 / v1beta / v1alpha …）。
func modelDegradationPathHasVersion(path string) bool {
	segments := strings.Split(strings.Trim(path, "/"), "/")
	last := segments[len(segments)-1]
	if len(last) < 2 || (last[0] != 'v' && last[0] != 'V') {
		return false
	}
	return last[1] >= '0' && last[1] <= '9'
}

// modelDegradationPathMissing 判断状态码是否表示「这个路径不存在」。
// 只有这种情况才值得换下一个候选端点重试。
func modelDegradationPathMissing(status int) bool {
	return status == http.StatusNotFound || status == http.StatusMethodNotAllowed
}

// ModelDegradationService 上游模型降智检测服务。
//
// 凭据（API Key）由用户在每次检测时提交，只存在于当次调用栈中：
// 不落库、不回传、不进日志。
type ModelDegradationService struct {
	repo ModelDegradationRepository
	// sem 限制并发执行的检测任务数；拿不到名额的任务排队等待而不是直接失败。
	sem chan struct{}
	// cancels 登记每轮执行协程的取消函数：runID → context.CancelFunc。
	// 中止时既断掉正在发出的上游请求，也让 execute 的循环提前收尾；
	// 直接改库状态是不够的 —— 协程不知道状态变了，还会把剩下的题继续跑完。
	cancels sync.Map
	// retrying 标记「这一轮检测当前有题目正在自动重试（含退避等待）」：runID → struct{}。
	// 只活在内存里、由执行协程写入；读取详情时据此补 Retrying 字段，
	// 让前端轮询时能显示「重试中」。进程重启后自然清空，与残留 running 行的处理一致。
	retrying sync.Map
	// startAsync 异步启动一轮检测。默认起 goroutine 执行；仅单测覆盖为同步钩子，
	// 避免用例真的向上游发请求。
	startAsync func(run *ModelDegradationRun, input ModelDegradationInput)
}

// launchRun 异步执行一轮检测；测试可替换 startAsync 捕获入参而不访问网络。
func (s *ModelDegradationService) launchRun(run *ModelDegradationRun, input ModelDegradationInput) {
	if s.startAsync != nil {
		s.startAsync(run, input)
		return
	}
	go s.execute(context.Background(), run, input)
}

// NewModelDegradationService 创建降智检测服务。
func NewModelDegradationService(repo ModelDegradationRepository) *ModelDegradationService {
	return &ModelDegradationService{
		repo: repo,
		sem:  make(chan struct{}, modelDegradationMaxConcurrent),
	}
}

// Start 创建一次检测任务并异步执行，立即返回任务记录供前端轮询。
func (s *ModelDegradationService) Start(ctx context.Context, userID int64, input ModelDegradationInput) (*ModelDegradationRun, error) {
	normalized, err := s.validateInput(ctx, input)
	if err != nil {
		return nil, err
	}

	// 同一用户同一时间只允许一轮检测。
	//
	// 执行名额（modelDegradationMaxConcurrent）是进程级共享的，而单轮最长能占用它
	// 约 62 分钟（生成题超时上限 60 分钟 + 逻辑题 60s + 收尾余量）；放开并发提交的话，
	// 多出来的请求不会失败，而是变成无上限的 goroutine 排队（每个排队协程还攥着用户提交的 API Key）。
	//
	// 只看「有效期内的」running：进程上次异常退出留下的行不算占用，否则一次崩溃
	// 就会把该用户永久锁死。有效期逐行按该轮自己的生成题超时算（见仓储实现），
	// 所以这里只需要给出与超时无关的基数。这里没有事务，两个同时到达的请求理论上
	// 可能都通过检查 —— 代价只是退回「两轮并行」，比加唯一索引动迁移划算。
	active, err := s.repo.HasActiveRun(ctx, userID, modelDegradationStaleBaseSeconds)
	if err != nil {
		return nil, err
	}
	if active {
		return nil, ErrModelDegradationRunInProgress
	}

	run := &ModelDegradationRun{
		UserID:               userID,
		BaseURL:              normalized.BaseURL,
		ModelID:              normalized.ModelID,
		Protocol:             normalized.Protocol,
		ReasoningEffort:      normalized.ReasoningEffort,
		RenderTimeoutSeconds: normalized.RenderTimeoutSeconds,
		MaxOutputTokens:      normalized.MaxOutputTokens,
		Status:               ModelDegradationStatusRunning,
		Verdict:              ModelDegradationVerdictUnknown,
		TriggerSource:        ModelDegradationTriggerManual,
		ReviewStatus:         ModelDegradationReviewApproved,
	}
	// 识别这次检测是不是在测平台自身链路：填的 Key 若命中发起者本人名下的平台 Key，
	// 就记下它绑定的分组 —— 分组决定了平台会把它转发到哪些渠道，是事后归因的关键维度。
	// 命中不了（填的是第三方上游 Key）是常态，不影响检测本身；查库出错也只告警不阻断。
	groupID, groupName, lookupErr := s.repo.LookupAPIKeyGroup(ctx, userID, normalized.APIKey)
	if lookupErr != nil {
		logger.FromContext(ctx).Warn("model_degradation.lookup_group", zap.Error(lookupErr))
	} else {
		run.GroupID = groupID
		run.GroupName = groupName
	}
	if err := s.repo.CreateRun(ctx, run); err != nil {
		return nil, err
	}

	// 刻意使用 Background：检测要在请求返回后继续跑完，
	// 不能随用户那次 HTTP 请求的 ctx 一起被取消。
	s.launchRun(run, normalized)

	return run, nil
}

// StartScheduled 为定时鹈鹕测试创建一轮检测并异步执行。
//
// 与手动 Start 的差异：
//   - BaseURL 来自系统设置里的平台网关地址，允许私网/本机与 http（服务端可信配置）；
//   - API Key 由调度器按同名密钥规则解析后传入，仍不落库；
//   - 题目由定时配置从默认题库指定（可按配置带场景）；
//   - 结果先写 review_status=pending，审核通过后才进入现有历史墙；
//   - 不受「同一用户只能有一轮手动检测」限制，由调度器按 schedule_id 控制轮次互斥。
func (s *ModelDegradationService) StartScheduled(ctx context.Context, in ModelDegradationScheduledInput) (*ModelDegradationRun, error) {
	normalized, err := s.validateModelDegradationScheduledInput(ctx, in)
	if err != nil {
		return nil, err
	}

	groupID := in.GroupID
	scheduleID := in.ScheduleID
	run := &ModelDegradationRun{
		UserID:               in.UserID,
		BaseURL:              normalized.BaseURL,
		ModelID:              normalized.ModelID,
		Protocol:             normalized.Protocol,
		ReasoningEffort:      normalized.ReasoningEffort,
		RenderTimeoutSeconds: normalized.RenderTimeoutSeconds,
		MaxOutputTokens:      normalized.MaxOutputTokens,
		Status:               ModelDegradationStatusRunning,
		Verdict:              ModelDegradationVerdictUnknown,
		GroupID:              &groupID,
		GroupName:            in.GroupName,
		TriggerSource:        ModelDegradationTriggerScheduled,
		ScheduleID:           &scheduleID,
		ReviewStatus:         ModelDegradationReviewPending,
		RoundID:              in.RoundID,
	}
	if err := s.repo.CreateRun(ctx, run); err != nil {
		return nil, err
	}

	// 与手动检测一致：后台执行不能跟随请求 ctx 取消。
	s.launchRun(run, normalized)
	return run, nil
}

// RecordScheduledFailure 记录一条启动失败的定时检测（密钥缺失、网关地址未配置等）。
// 失败结果同样进入定时结果页待审核，但审核接口只允许 completed 记录通过。
func (s *ModelDegradationService) RecordScheduledFailure(ctx context.Context, in ModelDegradationScheduledInput, message string) (*ModelDegradationRun, error) {
	protocol, err := normalizeModelDegradationProtocol(in.Protocol)
	if err != nil {
		protocol = ModelDegradationProtocolChatCompletions
	}
	effort, err := normalizeModelDegradationReasoningEffort(in.ReasoningEffort)
	if err != nil {
		effort = ""
	}
	renderTimeout, err := normalizeModelDegradationRenderTimeout(in.RenderTimeoutSeconds)
	if err != nil {
		renderTimeout = int(modelDegradationRenderTaskTimeout / time.Second)
	}
	maxTokens, err := normalizeModelDegradationMaxOutputTokens(in.MaxOutputTokens)
	if err != nil {
		maxTokens = 0
	}
	maxTokens = modelDegradationEffectiveMaxOutputTokens(protocol, strings.TrimSpace(in.ModelID), maxTokens)

	groupID := in.GroupID
	scheduleID := in.ScheduleID
	category := strings.TrimSpace(in.FailureCategory)
	if category == "" {
		category = classifyModelDegradationScheduledFailureMessage(message)
	}
	run := &ModelDegradationRun{
		UserID:               in.UserID,
		BaseURL:              strings.TrimSpace(in.BaseURL),
		ModelID:              strings.TrimSpace(in.ModelID),
		Protocol:             protocol,
		ReasoningEffort:      effort,
		RenderTimeoutSeconds: renderTimeout,
		MaxOutputTokens:      maxTokens,
		Status:               ModelDegradationStatusFailed,
		Verdict:              ModelDegradationVerdictUnknown,
		ErrorMessage:         strings.TrimSpace(message),
		GroupID:              &groupID,
		GroupName:            in.GroupName,
		TriggerSource:        ModelDegradationTriggerScheduled,
		ScheduleID:           &scheduleID,
		ReviewStatus:         ModelDegradationReviewPending,
		RoundID:              in.RoundID,
		FailureCategory:      category,
	}
	if err := s.repo.CreateRun(ctx, run); err != nil {
		return nil, err
	}
	if err := s.repo.FinishRun(ctx, run); err != nil {
		return nil, err
	}
	return run, nil
}

// validateModelDegradationScheduledBaseURL 校验定时任务使用的平台网关地址。
// 这是系统设置中的服务端可信配置，允许 http 与私网/本机地址，只做 URL 格式与 scheme 校验。
func validateModelDegradationScheduledBaseURL(rawBaseURL string) (string, error) {
	baseURL := strings.TrimSpace(rawBaseURL)
	if baseURL == "" {
		return "", fmt.Errorf("系统设置未配置 API Base URL，请先在系统设置中填写")
	}
	validated, err := urlvalidator.ValidateHTTPURL(baseURL, true, urlvalidator.ValidationOptions{AllowPrivate: true})
	if err != nil {
		return "", fmt.Errorf("平台网关地址无效：%w", err)
	}
	return validated, nil
}

// validateModelDegradationScheduledInput 校验并归一化定时检测入参，
// 题目按配置从题库解析；未指定时兼容旧行为，取排序最靠前的预制生成题。
func (s *ModelDegradationService) validateModelDegradationScheduledInput(ctx context.Context, in ModelDegradationScheduledInput) (ModelDegradationInput, error) {
	modelID := strings.TrimSpace(in.ModelID)
	if modelID == "" {
		return ModelDegradationInput{}, fmt.Errorf("请填写模型名称")
	}
	apiKey := strings.TrimSpace(in.APIKey)
	if apiKey == "" {
		return ModelDegradationInput{}, fmt.Errorf("同名密钥缺少可用值")
	}
	baseURL, err := validateModelDegradationScheduledBaseURL(in.BaseURL)
	if err != nil {
		return ModelDegradationInput{}, err
	}
	protocol, err := normalizeModelDegradationProtocol(in.Protocol)
	if err != nil {
		return ModelDegradationInput{}, err
	}
	effort, err := normalizeModelDegradationReasoningEffort(in.ReasoningEffort)
	if err != nil {
		return ModelDegradationInput{}, err
	}
	renderTimeout, err := normalizeModelDegradationRenderTimeout(in.RenderTimeoutSeconds)
	if err != nil {
		return ModelDegradationInput{}, err
	}
	maxOutputTokens, err := normalizeModelDegradationMaxOutputTokens(in.MaxOutputTokens)
	if err != nil {
		return ModelDegradationInput{}, err
	}
	maxOutputTokens = modelDegradationEffectiveMaxOutputTokens(protocol, modelID, maxOutputTokens)
	presets, err := s.loadTaskPresets(ctx)
	if err != nil {
		return ModelDegradationInput{}, err
	}
	taskType := strings.TrimSpace(in.TaskType)
	taskKey := strings.TrimSpace(in.TaskKey)
	if taskType == "" && taskKey == "" {
		preset, ok := firstModelDegradationTaskPreset(presets, ModelDegradationTaskRender)
		if !ok {
			return ModelDegradationInput{}, fmt.Errorf("题库里没有可用的生成题")
		}
		taskType, taskKey = preset.TaskType, preset.Key
	}
	question, err := resolveModelDegradationQuestionWithPresets(presets, ModelDegradationQuestion{
		TaskType: taskType,
		Key:      taskKey,
		Scene:    in.Scene,
	})
	if err != nil {
		return ModelDegradationInput{}, err
	}
	questions := []ModelDegradationQuestion{question}
	return ModelDegradationInput{
		BaseURL:              baseURL,
		APIKey:               apiKey,
		ModelID:              modelID,
		Protocol:             protocol,
		ReasoningEffort:      effort,
		RenderTimeoutSeconds: renderTimeout,
		MaxOutputTokens:      maxOutputTokens,
		Questions:            questions,
	}, nil
}

// Get 读取单次检测详情。历史是共享的，不做归属过滤；返回 nil 表示记录不存在。
func (s *ModelDegradationService) Get(ctx context.Context, runID int64) (*ModelDegradationRun, error) {
	run, err := s.repo.GetRun(ctx, runID)
	if err != nil || run == nil {
		return run, err
	}

	// 「重试中」是运行期状态、不在库里：从内存标记补上，供前端轮询展示。
	run.Retrying = s.isRunRetrying(runID)

	// 进程重启会让执行协程消失，这类记录会永远停在 running。
	// 读取时兜底标记，避免前端一直转圈。
	// 有效期按这一行自己的生成题超时算：读出来的是它发起时的取值，不是当前默认值。
	runTotal := modelDegradationRunTotalTimeout(modelDegradationRenderTimeout(run.RenderTimeoutSeconds)) + modelDegradationStaleGrace
	if run.Status == ModelDegradationStatusRunning && time.Since(run.CreatedAt) > runTotal {
		if err := s.repo.MarkStaleRunsFailed(ctx, modelDegradationStaleBaseSeconds); err != nil {
			logger.FromContext(ctx).Warn("model_degradation.mark_stale_failed", zap.Error(err))
		}
		run.Status = ModelDegradationStatusFailed
		run.ErrorMessage = "检测超时或服务重启导致中断"
		run.FailureCategory = ModelDegradationFailureInterrupted
	}
	return run, nil
}

// List 读取共享的检测历史（所有人的记录）。
//
// includeHidden=false 是普通用户视图：按管理端配置隐藏指定分组 / 第三方上游的记录，
// 未命中分组的记录只保留 viewerUserID 自己的；true 是管理端视图，返回全量数据
// （配置只约束普通用户）。
func (s *ModelDegradationService) List(ctx context.Context, limit int, includeHidden bool, viewerUserID int64) ([]ModelDegradationRun, error) {
	if limit <= 0 {
		limit = modelDegradationDefaultListLimit
	}
	if limit > modelDegradationMaxListLimit {
		limit = modelDegradationMaxListLimit
	}
	return s.repo.ListRuns(ctx, limit, includeHidden, viewerUserID)
}

// DeleteRun 管理员软删除单条检测结果：只从普通用户的历史列表与详情中隐藏，
// 管理员仍可见并标注「已删除」，误删后可以恢复。
// 幂等处理为「不存在或已删除即返回 ErrModelDegradationRunNotFound」，不覆盖首次删除时间。
func (s *ModelDegradationService) DeleteRun(ctx context.Context, runID, actorUserID int64) error {
	if runID <= 0 {
		return ErrModelDegradationRunNotFound
	}
	ok, err := s.repo.SoftDeleteRun(ctx, runID, actorUserID)
	if err != nil {
		return err
	}
	if !ok {
		return ErrModelDegradationRunNotFound
	}
	return nil
}

// RestoreRun 管理员撤销单条检测结果的软删除，使其重新对普通用户可见。
func (s *ModelDegradationService) RestoreRun(ctx context.Context, runID int64) error {
	if runID <= 0 {
		return ErrModelDegradationRunNotFound
	}
	ok, err := s.repo.RestoreRun(ctx, runID)
	if err != nil {
		return err
	}
	if !ok {
		return ErrModelDegradationRunNotFound
	}
	return nil
}

// HistoryVisibility 读取管理端「检测历史可见性」配置：
// 隐藏的分组 / 主机清单（普通用户看不到对应记录），以及历史里实际出现过的
// 按主机归桶的第三方上游清单（供管理端挑选，带记录数）。
func (s *ModelDegradationService) HistoryVisibility(ctx context.Context) (*ModelDegradationHistoryVisibility, error) {
	groupIDs, hosts, err := s.repo.ListHiddenHistoryTargets(ctx)
	if err != nil {
		return nil, err
	}
	stats, err := s.repo.ListHistoryHostStats(ctx, modelDegradationHistoryHostStatLimit)
	if err != nil {
		return nil, err
	}
	groupStats, err := s.repo.ListHistoryGroupStats(ctx)
	if err != nil {
		return nil, err
	}
	if groupIDs == nil {
		groupIDs = []int64{}
	}
	if hosts == nil {
		hosts = []string{}
	}
	if stats == nil {
		stats = []ModelDegradationHistoryHostStat{}
	}
	if groupStats == nil {
		groupStats = []ModelDegradationHistoryGroupStat{}
	}
	return &ModelDegradationHistoryVisibility{
		HiddenGroupIDs: groupIDs,
		HiddenHosts:    hosts,
		Hosts:          stats,
		Groups:         groupStats,
	}, nil
}

// SetHistoryGroupHidden 隐藏 / 恢复某个平台分组在检测历史里的展示。
// 不做存在性校验：历史记录里的 group_id 是发起时的快照，分组可能已被改名或删除，
// 隐藏配置要能继续覆盖这些历史记录（表结构也没有外键，见迁移 254）。
func (s *ModelDegradationService) SetHistoryGroupHidden(ctx context.Context, groupID int64, hidden bool) error {
	if groupID <= 0 {
		return ErrModelDegradationHistoryGroupInvalid
	}
	return s.repo.SetHiddenHistoryGroup(ctx, groupID, hidden)
}

// SetHistoryHostHidden 隐藏 / 恢复某个第三方上游主机在检测历史里的展示。
// 主机名先归一化（允许直接粘贴完整地址），再落库。
func (s *ModelDegradationService) SetHistoryHostHidden(ctx context.Context, host string, hidden bool) error {
	normalized, ok := normalizeHistoryHost(host)
	if !ok {
		return ErrModelDegradationHistoryHostInvalid
	}
	return s.repo.SetHiddenHistoryHost(ctx, normalized, hidden)
}

// normalizeHistoryHost 归一化上游主机名：允许管理员直接粘贴完整地址
// （自动去掉 scheme、路径、查询串与端口），统一小写。
//
// 为什么端口不参与匹配：历史过滤按「主机名」比对（见仓储里的 SQL 口径），
// 同一主机换端口仍然是同一上游；把端口算进去只会让管理员配置两次。
// 只接受字母 / 数字 / '.' / '-' / '_'：这是 host 的合法字符集，
// scheme、路径、空格等漏网字符直接判不合法，而不是存进去当摆设。
func normalizeHistoryHost(raw string) (string, bool) {
	host := strings.ToLower(strings.TrimSpace(raw))
	if host == "" {
		return "", false
	}
	// 泛化地剥掉 scheme（'://' 之后才是主机）：只认 http(s) 会漏掉粘贴进来的
	// 其它形式（例如带端口的内部网关），那类值会整串留着然后被字符集拦掉。
	if idx := strings.Index(host, "://"); idx >= 0 {
		host = host[idx+3:]
	}
	if idx := strings.IndexAny(host, "/?#"); idx >= 0 {
		host = host[:idx]
	}
	if base, _, found := strings.Cut(host, ":"); found {
		host = base
	}
	if host == "" || len(host) > 253 {
		return "", false
	}
	for _, r := range host {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '.' || r == '-' || r == '_' {
			continue
		}
		return "", false
	}
	return host, true
}

// PruneHistory 按「保留天数 + 最多条数」双闸清理检测历史。
//
// 两道闸各管一半风险：天数闸管「长期没人测也别一直留着」，条数闸管
// 「短期高频测试把磁盘打满」—— 体积几乎全在 model_audit_items.response，
// 单条最多 modelDegradationMaxResponseBytes，只靠天数挡不住短期爆发。
//
// 由 OpsCleanupService 的每日 cron 调用（共享 schedule 与 leader lock，
// 不另起调度）。分批删到返回 0 行为止；任一道闸出错就直接返回错误，
// 由调用方记日志 —— 清理失败不影响检测本身，也不影响其它维护任务。
//
// 定时鹈鹕测试的待审核（pending）结果不做豁免：与手动记录共用同一套天数 / 条数双闸，
// 避免审核页长期堆积占满磁盘。
func (s *ModelDegradationService) PruneHistory(ctx context.Context) error {
	if s == nil || s.repo == nil {
		return nil
	}
	cutoff := time.Now().UTC().AddDate(0, 0, -modelDegradationHistoryRetentionDays)
	for {
		deleted, err := s.repo.DeleteRunsOlderThan(ctx, cutoff, modelDegradationPruneBatchSize)
		if err != nil {
			return err
		}
		if deleted == 0 {
			break
		}
		logger.FromContext(ctx).Info("model_degradation.prune_by_age", zap.Int64("deleted", deleted))
	}
	for {
		deleted, err := s.repo.DeleteRunsBeyondKeep(ctx, modelDegradationHistoryMaxRuns, modelDegradationPruneBatchSize)
		if err != nil {
			return err
		}
		if deleted == 0 {
			break
		}
		logger.FromContext(ctx).Info("model_degradation.prune_by_count", zap.Int64("deleted", deleted))
	}
	// 同步清理超过保留期的已完结批次；批次被复用降噪时 created_at 会刷新，不会误删仍在告警的配置失败。
	if err := s.repo.DeleteRoundsOlderThan(ctx, cutoff); err != nil {
		return err
	}
	return nil
}

// validateModelDegradationCredentials 校验并归一化用户提交的上游凭据。
//
// 强制 HTTPS 且拒绝私网/回环地址：这个 URL 由服务端发起请求，
// 不校验等于给用户开了一个内网探测入口。
func validateModelDegradationCredentials(rawBaseURL, rawAPIKey string) (string, string, error) {
	baseURL := strings.TrimSpace(rawBaseURL)
	apiKey := strings.TrimSpace(rawAPIKey)
	if baseURL == "" {
		return "", "", fmt.Errorf("请填写上游 Base URL")
	}
	if apiKey == "" {
		return "", "", fmt.Errorf("请填写上游 API Key")
	}

	validated, err := urlvalidator.ValidateHTTPURL(baseURL, false, urlvalidator.ValidationOptions{AllowPrivate: false})
	if err != nil {
		return "", "", fmt.Errorf("Base URL 无效：%w", err)
	}
	return validated, apiKey, nil
}

// validateInput 校验并归一化用户提交的入参，返回可直接使用的入参副本。
func (s *ModelDegradationService) validateInput(ctx context.Context, input ModelDegradationInput) (ModelDegradationInput, error) {
	modelID := strings.TrimSpace(input.ModelID)
	if modelID == "" {
		return ModelDegradationInput{}, fmt.Errorf("请填写模型名称")
	}

	baseURL, apiKey, err := validateModelDegradationCredentials(input.BaseURL, input.APIKey)
	if err != nil {
		return ModelDegradationInput{}, err
	}

	protocol, err := normalizeModelDegradationProtocol(input.Protocol)
	if err != nil {
		return ModelDegradationInput{}, err
	}

	effort, err := normalizeModelDegradationReasoningEffort(input.ReasoningEffort)
	if err != nil {
		return ModelDegradationInput{}, err
	}

	renderTimeout, err := normalizeModelDegradationRenderTimeout(input.RenderTimeoutSeconds)
	if err != nil {
		return ModelDegradationInput{}, err
	}

	// 输出上限在校验阶段就解析成确定值：这样落库、构建请求、界面展示三处
	// 看到的是同一个数字，不会再各自推一遍默认档。
	maxOutputTokens, err := normalizeModelDegradationMaxOutputTokens(input.MaxOutputTokens)
	if err != nil {
		return ModelDegradationInput{}, err
	}
	maxOutputTokens = modelDegradationEffectiveMaxOutputTokens(protocol, modelID, maxOutputTokens)

	// 题目在入参校验阶段就定下来：这样「题号不存在 / 没填期望答案」这类错误
	// 会在建 run 记录之前以 400 返回，而不是变成一个跑完才发现失败的记录。
	presets, err := s.loadTaskPresets(ctx)
	if err != nil {
		return ModelDegradationInput{}, err
	}
	questions, err := resolveModelDegradationQuestionsWithPresets(presets, input.Tasks, input.Questions)
	if err != nil {
		return ModelDegradationInput{}, err
	}

	return ModelDegradationInput{
		BaseURL:              baseURL,
		APIKey:               apiKey,
		ModelID:              modelID,
		Protocol:             protocol,
		ReasoningEffort:      effort,
		RenderTimeoutSeconds: renderTimeout,
		MaxOutputTokens:      maxOutputTokens,
		Tasks:                input.Tasks,
		Questions:            questions,
	}, nil
}

// ListTasks 返回可维护题库（数据库配置，为空时回退内置默认），
// 供前端铺下拉与「查看题目」。
func (s *ModelDegradationService) ListTasks(ctx context.Context) (logic, render []ModelDegradationTaskOption, err error) {
	presets, err := s.loadTaskPresets(ctx)
	if err != nil {
		return nil, nil, err
	}
	logic, render = modelDegradationTaskOptionsFromPresets(presets)
	return logic, render, nil
}

// loadTaskPresets 读取当前题库：数据库有配置就以数据库为准，为空时回退内置默认。
func (s *ModelDegradationService) loadTaskPresets(ctx context.Context) ([]ModelDegradationTaskPreset, error) {
	if s == nil || s.repo == nil {
		return builtinModelDegradationTaskPresets(), nil
	}
	presets, err := s.repo.ListModelDegradationTaskPresets(ctx)
	if err != nil {
		return nil, fmt.Errorf("读取模型降智检测题库失败：%w", err)
	}
	if len(presets) == 0 {
		return builtinModelDegradationTaskPresets(), nil
	}
	return presets, nil
}

// ensureTaskPresets 确保内置默认题已落库，供管理端在空题库上直接编辑。
func (s *ModelDegradationService) ensureTaskPresets(ctx context.Context) ([]ModelDegradationTaskPreset, error) {
	presets, err := s.repo.ListModelDegradationTaskPresets(ctx)
	if err != nil {
		return nil, fmt.Errorf("读取模型降智检测题库失败：%w", err)
	}
	if len(presets) > 0 {
		return presets, nil
	}
	builtins := builtinModelDegradationTaskPresets()
	for i := range builtins {
		preset := builtins[i]
		if err := s.repo.CreateModelDegradationTaskPreset(ctx, &preset); err != nil {
			return nil, err
		}
		presets = append(presets, preset)
	}
	return presets, nil
}

// ListTaskPresets 管理端列出全部预制题（原始模板，不替换占位符）。
func (s *ModelDegradationService) ListTaskPresets(ctx context.Context) ([]ModelDegradationTaskPreset, error) {
	return s.ensureTaskPresets(ctx)
}

// CreateTaskPreset 管理端新建一道预制题。
func (s *ModelDegradationService) CreateTaskPreset(ctx context.Context, input ModelDegradationTaskPresetInput) (*ModelDegradationTaskPreset, error) {
	preset, err := normalizeModelDegradationTaskPresetInput(input)
	if err != nil {
		return nil, err
	}
	existing, err := s.ensureTaskPresets(ctx)
	if err != nil {
		return nil, err
	}
	for _, item := range existing {
		if item.TaskType == preset.TaskType && item.Key == preset.Key {
			return nil, ErrModelDegradationTaskPresetKeyExists
		}
	}
	if err := s.repo.CreateModelDegradationTaskPreset(ctx, &preset); err != nil {
		return nil, err
	}
	return &preset, nil
}

// UpdateTaskPreset 管理端更新一道预制题（类型不可修改）。
func (s *ModelDegradationService) UpdateTaskPreset(ctx context.Context, id int64, input ModelDegradationTaskPresetInput) (*ModelDegradationTaskPreset, error) {
	existing, err := s.repo.GetModelDegradationTaskPreset(ctx, id)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, ErrModelDegradationTaskPresetNotFound
	}
	preset, err := normalizeModelDegradationTaskPresetInput(input)
	if err != nil {
		return nil, err
	}
	if preset.TaskType != existing.TaskType {
		return nil, fmt.Errorf("预制题类型不可修改")
	}
	all, err := s.ensureTaskPresets(ctx)
	if err != nil {
		return nil, err
	}
	for _, item := range all {
		if item.ID != id && item.TaskType == preset.TaskType && item.Key == preset.Key {
			return nil, ErrModelDegradationTaskPresetKeyExists
		}
	}
	preset.ID = id
	preset.CreatedAt = existing.CreatedAt
	if err := s.repo.UpdateModelDegradationTaskPreset(ctx, &preset); err != nil {
		return nil, err
	}
	return &preset, nil
}

// DeleteTaskPreset 管理端删除一道预制题；每种类型至少保留一道。
func (s *ModelDegradationService) DeleteTaskPreset(ctx context.Context, id int64) error {
	existing, err := s.repo.GetModelDegradationTaskPreset(ctx, id)
	if err != nil {
		return err
	}
	if existing == nil {
		return ErrModelDegradationTaskPresetNotFound
	}
	all, err := s.ensureTaskPresets(ctx)
	if err != nil {
		return err
	}
	sameType := 0
	for _, item := range all {
		if item.TaskType == existing.TaskType {
			sameType++
		}
	}
	if sameType <= 1 {
		return ErrModelDegradationTaskPresetLastOfType
	}
	return s.repo.DeleteModelDegradationTaskPreset(ctx, id)
}

// execute 串行跑完全部检测项并落库。
func (s *ModelDegradationService) execute(ctx context.Context, run *ModelDegradationRun, input ModelDegradationInput) {
	defer func() {
		if r := recover(); r != nil {
			logger.FromContext(ctx).Error("model_degradation.panic", zap.Any("recover", r), zap.Int64("run_id", run.ID))
			run.Status = ModelDegradationStatusFailed
			run.ErrorMessage = "检测执行异常"
			if err := s.repo.FinishRun(context.Background(), run); err != nil {
				logger.FromContext(ctx).Warn("model_degradation.finish_failed", zap.Error(err))
			}
		}
	}()

	s.sem <- struct{}{}
	defer func() { <-s.sem }()

	ctx, cancel := context.WithTimeout(ctx, modelDegradationRunTotalTimeout(input.renderTimeout()))
	defer cancel()

	// 再包一层可取消的 ctx 并登记，用户按「停止」时能在下一道题之前收尾。
	// 为什么不在 runLogicTask 内部逐个判断：那些函数拿到 ctx 就会用，
	// 中止只需要保证「不再发起新请求」，在循环入口判断一次就够。
	ctx, cancelRun := context.WithCancel(ctx)
	s.cancels.Store(run.ID, cancelRun)
	defer func() {
		cancelRun()
		s.cancels.Delete(run.ID)
	}()

	started := time.Now()
	items := make([]ModelDegradationItem, 0, len(input.Questions))

	// 每道题一跑完就落库，而不是全部跑完再一次性写。
	// 前端是按固定间隔轮询 /runs/:id 的，只有边跑边写才能逐题看到进度；
	// 顺带的好处是中途超时或失败时，已经跑完的题仍然查得到。
	record := func(item ModelDegradationItem) {
		item.RunID = run.ID
		items = append(items, item)
		if err := s.repo.CreateItems(ctx, []ModelDegradationItem{item}); err != nil {
			logger.FromContext(ctx).Warn("model_degradation.create_item_failed",
				zap.Error(err), zap.Int64("run_id", run.ID), zap.String("task_key", item.TaskKey))
		}
	}

	// 已中止就不再起新请求：已经跑完的题照样算结果，这一轮标记成 cancelled。
	cancelled := false

	// 要跑哪些题在 validateInput 里就解析好了（预制题按 Key 展开、自定义题按正文），
	// 这里只负责按顺序跑；顺序是逻辑题在前、生成题在后。
	for _, question := range input.Questions {
		if ctx.Err() != nil {
			cancelled = true
			break
		}
		if question.TaskType == ModelDegradationTaskLogic {
			record(s.runLogicTask(ctx, run.ID, input, question))
			continue
		}
		record(s.runRenderTask(ctx, run.ID, input, question))
	}

	run.DurationMs = int(time.Since(started).Milliseconds())
	run.LogicPassed, run.LogicTotal, run.RenderVerdict = summarizeModelDegradationItems(items)
	for i := range items {
		if items[i].TaskType != ModelDegradationTaskRender || items[i].Verdict != ModelDegradationItemUnknown {
			continue
		}
		if run.FailureCategory == "" {
			run.FailureCategory = items[i].FailureCategory
		}
		if run.ErrorMessage == "" && strings.TrimSpace(items[i].Detail) != "" {
			run.ErrorMessage = strings.TrimSpace(items[i].Detail)
		}
	}
	if cancelled {
		// 中止是「用户主动结束」，verdict 不该跟着算成 normal / degraded
		// 和历史记录里的自动判定混在一起；已跑题的结果仍在明细里看得到。
		run.Status = ModelDegradationStatusCancelled
		run.Verdict = ModelDegradationVerdictUnknown
		run.ErrorMessage = ModelDegradationCancelledMessage
	} else {
		run.Verdict = summarizeModelDegradationVerdict(run.LogicPassed, run.LogicTotal, run.RenderVerdict, items)
		run.Status = ModelDegradationStatusCompleted
	}

	if err := s.repo.FinishRun(ctx, run); err != nil {
		logger.FromContext(ctx).Warn("model_degradation.finish_failed", zap.Error(err), zap.Int64("run_id", run.ID))
	}
}

// CancelRun 中止用户自己的一轮检测。
//
// 成功路径是「先断请求、再收尾」：cancel 让 execute 的 ctx 立刻取消，
// 正在进行中的上游调用随之失败，循环在下一道题前跳出，最后由 FinishRun
// 把状态写成 cancelled。落库用带 status = running 的条件更新，重复点停止
// （或点到已完结的记录）只会拿到 ErrModelDegradationRunNotCancellable，不会覆盖结果。
//
// 取消函数不在进程内时（服务重启后残留的 running 行），退化成只把库里的行
// 标记掉 —— 那种情况下本来也没有协程在跑。
func (s *ModelDegradationService) CancelRun(ctx context.Context, userID, runID int64) error {
	cancelled, err := s.repo.MarkRunCancelled(ctx, userID, runID)
	if err != nil {
		return err
	}
	if !cancelled {
		return ErrModelDegradationRunNotCancellable
	}

	if v, loaded := s.cancels.LoadAndDelete(runID); loaded {
		if cancel, ok := v.(context.CancelFunc); ok {
			cancel()
		}
	}
	return nil
}

// runLogicTask 跑一道逻辑题。
func (s *ModelDegradationService) runLogicTask(ctx context.Context, runID int64, input ModelDegradationInput, question ModelDegradationQuestion) ModelDegradationItem {
	item := ModelDegradationItem{
		TaskType: ModelDegradationTaskLogic,
		TaskKey:  question.Key,
		Prompt:   question.Prompt,
		Expected: question.Expected,
	}

	started := time.Now()
	// 走带重试的调用：上游瞬时失败（连接被掐断、网关 502/524）不该被算成这一轮的检测结果。
	// 重试共用单题预算，不会把总耗时撑到整体上限（modelDegradationRunTotalTimeout）之外。
	// runID 用于重试期间上报「重试中」，前端轮询时展示。
	response, err := s.callUpstreamWithRetry(ctx, runID, input, question.Prompt, modelDegradationPerTaskTimeout)
	item.DurationMs = int(time.Since(started).Milliseconds())

	if err != nil {
		item.Verdict = ModelDegradationItemUnknown
		item.Detail = modelDegradationFailureDetail(err)
		return item
	}

	item.Response = response
	passed, detail := judgeModelDegradationLogic(response, question.Expected)
	item.Passed = passed
	item.Detail = detail
	if passed {
		item.Verdict = ModelDegradationItemOK
	} else {
		item.Verdict = ModelDegradationItemDegraded
	}
	return item
}

// runRenderTask 跑生成题，并对源码指纹做查重。
func (s *ModelDegradationService) runRenderTask(ctx context.Context, runID int64, input ModelDegradationInput, question ModelDegradationQuestion) ModelDegradationItem {
	item := ModelDegradationItem{
		TaskType: ModelDegradationTaskRender,
		TaskKey:  question.Key,
		Prompt:   question.Prompt,
	}

	started := time.Now()
	// 生成题最容易撞上「连接被 idle timeout 掐断」：单题预算长（默认 15 分钟、可调到 60 分钟）
	// 且输出很长。responses 协议已改走流式（边生成边吐帧），这里再叠一层重试兜住偶发中断。
	// ⚠️ 重试兜不住「上游就是慢到超时」：首次尝试就拿满全部预算，超时后没有剩余可重试。
	response, err := s.callUpstreamWithRetry(ctx, runID, input, question.Prompt, input.renderTimeout())
	item.DurationMs = int(time.Since(started).Milliseconds())

	if err != nil {
		item.Verdict = ModelDegradationItemUnknown
		item.FailureCategory = classifyModelDegradationRunError(err)
		item.Detail = modelDegradationFailureDetail(err)
		// 撞上本地上限时保留已生成的那半截：整题仍判未响应（作品确实不完整），
		// 但横评时能看出模型画到哪一步，也便于判断是上限太小还是模型跑偏。
		// 明细里补上本次实际上限，用户才知道该往哪里调。
		if partial := modelDegradationPartialOutput(err); partial != "" {
			item.Response = partial
			item.FailureCategory = ModelDegradationFailureOutputLimit
			item.Detail = fmt.Sprintf("%s（本次上限 %d tokens）", item.Detail, input.maxOutputTokens())
		}
		return item
	}

	// 作品有效性校验：返回内容里必须包含完整的 <svg>...</svg>，否则不能算产出作品。
	// 缺少本轮校验码属于软警告：作品照常展示并可通过，但明细里提示审核人核对是否回放。
	item.Response = response
	item.Verdict = ModelDegradationItemGenerated
	item.Passed = false
	artworkNonce := modelDegradationRenderPromptNonce(question.Prompt)
	valid, nonceFound := validateModelDegradationRenderArtwork(response, artworkNonce)
	if !valid {
		item.Verdict = ModelDegradationItemUnknown
		item.FailureCategory = ModelDegradationFailureInvalidArt
		item.Detail = "模型返回内容不是完整 SVG，未产出作品"
		return item
	}
	if artworkNonce != "" && !nonceFound {
		item.Detail = "作品已生成，但未找到本轮校验码：" + artworkNonce
	}
	return item
}

// modelDegradationUpstreamRequest 一次上游调用的完整描述。
type modelDegradationUpstreamRequest struct {
	// Paths 候选端点，按可能性从高到低；调用方在 404/405 时换下一个。
	Paths   []string
	Headers map[string]string
	Body    []byte
	// Stream 本次是否走流式（SSE）。影响响应体的读取上限：流式事件带有信封开销，
	// 按非流式的 256KB 截断会把正常的长输出判成「响应不完整」。
	Stream bool
	// Extract 从 2xx 响应体里取出回答正文。
	//
	// 它同时充当「这个端点确实在按本协议服务」的判据：部分网关（实测有）对未知
	// 路由也回 HTTP 200，只在 body 里写 {"code":404,...}。只看状态码会把这种
	// 错误响应当成成功，所以取不出正文时要当作该候选不可用，继续试下一个。
	Extract func(raw []byte) (string, error)
}

// buildModelDegradationUpstreamRequest 按协议构造一次上游调用。
//
// 端点、认证头、请求体、响应体形状在三种协议之间都不一样，差异全部收敛在这里，
// callUpstream 只负责发请求与读响应：
//   - chat_completions：POST {base}/v1/chat/completions，Authorization: Bearer，取 choices[0].message.content
//   - responses：       POST {base}/v1/responses，Authorization: Bearer，取 output[].content[].text
//   - messages：        POST {base}/v1/messages，x-api-key + anthropic-version，取 content[].text
//
// {base} 由 modelDegradationEndpointPaths 归一化：用户只填域名时自动补 /v1。
func buildModelDegradationUpstreamRequest(input ModelDegradationInput, prompt string) (modelDegradationUpstreamRequest, error) {
	headers := map[string]string{"Content-Type": "application/json"}

	// 输出上限：用户显式指定优先，否则按协议与模型取默认档（见常量处的说明）。
	// 三种协议用三种字段名，但语义相同，所以只算一次。
	maxOutputTokens := input.maxOutputTokens()

	var (
		terminalPath string
		payload      map[string]any
		extract      func(raw []byte) (string, error)
	)

	switch input.Protocol {
	case ModelDegradationProtocolMessages:
		terminalPath = modelDegradationMessagesPath
		headers["x-api-key"] = input.APIKey
		headers["anthropic-version"] = modelDegradationAnthropicVersion
		// messages 同样走流式，理由与 responses 一致：生成题要等几分钟才吐完整源码，
		// 非流式期间连接零流量，链路上任何一层的「等待响应头」超时都会把它掐断。
		// 生产实测（2026-10-29）：messages 的生成题 5/5 全部失败在 ~378s，
		// 报「上游网关等待模型响应超时」，且源站没跑完、连用量都记不上；
		// 同一道题在 responses（流式）上能跑到 600s 以上并成功。
		headers["Accept"] = "text/event-stream"
		payload = map[string]any{
			"model":      input.ModelID,
			"max_tokens": maxOutputTokens,
			"stream":     true,
			"messages": []map[string]string{
				{"role": "user", "content": prompt},
			},
		}
		// Anthropic 没有 reasoning_effort：它用 thinking.budget_tokens 表达推理深度，
		// 档位语义与 OpenAI 的 low/medium/high 不可换算；而且多传一个它不认识的字段
		// 会直接 400（extra inputs are not permitted）。因此这里刻意不发该字段。
		extract = extractModelDegradationMessagesStream

	case ModelDegradationProtocolResponses:
		terminalPath = modelDegradationResponsesPath
		headers["Authorization"] = "Bearer " + input.APIKey
		// responses 走流式，而不是等上游一次性吐完：
		// 生成题最多要等 modelDegradationRenderTaskTimeout（默认 15 分钟，可调到 60 分钟），非流式期间连接
		// 没有任何数据流动，中间任何反代 / CDN / 网关的 idle timeout 都会把它掐断，
		// 表现为 HTTP/2 stream 被重置。流式边生成边吐帧，连接始终有流量。
		headers["Accept"] = "text/event-stream"
		payload = map[string]any{
			"model":  input.ModelID,
			"input":  prompt,
			"stream": true,
			// 对齐 manxue-ai：给输出封顶（含推理 token），并声明不留存会话。
			"max_output_tokens": maxOutputTokens,
			"store":             false,
		}
		if input.ReasoningEffort != "" {
			payload["reasoning"] = map[string]string{"effort": input.ReasoningEffort}
		}
		extract = extractModelDegradationResponsesStream

	default: // ModelDegradationProtocolChatCompletions
		terminalPath = modelDegradationChatCompletionsPath
		headers["Authorization"] = "Bearer " + input.APIKey
		payload = map[string]any{
			"model": input.ModelID,
			"messages": []map[string]string{
				{"role": "user", "content": prompt},
			},
			"stream": false,
			// 对齐 manxue-ai：max_completion_tokens 给输出封顶（含推理 token）。
			"max_completion_tokens": maxOutputTokens,
		}
		// 未指定推理程度时不带该字段：上游未必接受这个参数，
		// 无谓地传一个值只会把「上游不支持」变成一次莫名其妙的 400。
		if input.ReasoningEffort != "" {
			payload["reasoning_effort"] = input.ReasoningEffort
		}
		extract = extractModelDegradationChatContent
	}

	encoded, err := json.Marshal(payload)
	if err != nil {
		return modelDegradationUpstreamRequest{}, fmt.Errorf("构造请求体失败")
	}

	return modelDegradationUpstreamRequest{
		Paths:   modelDegradationEndpointPaths(input.BaseURL, terminalPath),
		Headers: headers,
		Body:    encoded,
		// 只有 chat_completions 还是非流式：它是短回答的兼容路径，也是唯一一个
		// 上游普遍不保证流式格式可解析的协议。
		Stream:  input.Protocol != ModelDegradationProtocolChatCompletions,
		Extract: extract,
	}, nil
}

// requestModelDegradationUpstream 依次尝试候选端点，返回第一个「路径存在且内容可用」的响应体。
//
// 判定「这个候选不行」分两种：
//   - 状态码 404/405：路径不存在，换下一个；
//   - 2xx 但 accept 解析失败：路径存在、内容却不是本协议该有的东西
//     （有些网关对未知路由也回 200），同样换下一个。
//
// 其余状态码（401/400/429/5xx）说明路径是通的且上游真的在拒绝我们，
// 换下一个候选只会掩盖真正的原因，因此立刻返回。
// 全部候选都不可用时，返回**第一个**候选的错误 —— 那是我们最相信的路径。
func (s *ModelDegradationService) requestModelDegradationUpstream(
	ctx context.Context,
	method string,
	paths []string,
	headers map[string]string,
	body []byte,
	accept func(raw []byte) error,
	timeout time.Duration,
	limit int64,
) ([]byte, error) {
	if limit <= 0 {
		limit = modelDegradationMaxResponseBytes
	}
	reqCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	// ValidateResolvedIP 打开 DNS 解析后的地址校验，堵住 DNS rebinding：
	// 只校验 URL 字面量的话，攻击者可以用一个解析到内网的域名绕过。
	client, err := httpclient.GetClient(httpclient.Options{
		Timeout:            timeout,
		ValidateResolvedIP: true,
	})
	if err != nil {
		return nil, fmt.Errorf("创建 HTTP 客户端失败")
	}

	var firstErr error
	for _, endpoint := range paths {
		// 每次都要新建 reader：上一次尝试已经把 body 读掉了。
		var reader io.Reader
		if len(body) > 0 {
			reader = bytes.NewReader(body)
		}

		req, err := http.NewRequestWithContext(reqCtx, method, endpoint, reader)
		if err != nil {
			return nil, fmt.Errorf("构造请求失败")
		}
		for name, value := range headers {
			req.Header.Set(name, value)
		}

		resp, err := client.Do(req)
		if err != nil {
			// 网络层失败换路径没意义，直接返回。
			// 分类而不是回显：err.Error() 里可能有完整 URL（带路径与查询串）。
			return nil, diagnoseModelDegradationTransport(err)
		}

		raw, readErr := io.ReadAll(io.LimitReader(resp.Body, limit))
		_ = resp.Body.Close()
		if readErr != nil {
			// 读到一半断开：HTTP/2 流被重置、连接被掐断都落在这里。
			return nil, diagnoseModelDegradationTransport(readErr)
		}

		if resp.StatusCode >= http.StatusOK && resp.StatusCode < http.StatusMultipleChoices {
			if accept == nil {
				return raw, nil
			}
			acceptErr := accept(raw)
			if acceptErr == nil {
				return raw, nil
			}
			if firstErr == nil {
				firstErr = acceptErr
			}
			// 已经分类过的上游失败说明端点是对的、只是这一轮没跑成
			// （2xx 里带着 error 对象、SSE 里的 response.failed）；
			// 此时换候选端点只会掩盖真因，直接返回。
			var classified *modelDegradationUpstreamError
			if errors.As(acceptErr, &classified) {
				return nil, acceptErr
			}
			// 取不出正文才有可能是「这个候选根本不按本协议服务」，换下一个。
			continue
		}

		// 非 2xx：按状态码与上游错误码分类，绝不回显响应体。
		callErr := diagnoseModelDegradationStatus(resp.StatusCode, raw)
		if firstErr == nil {
			firstErr = callErr
		}
		if !modelDegradationPathMissing(resp.StatusCode) {
			return nil, callErr
		}
	}

	if firstErr == nil {
		return nil, fmt.Errorf("上游没有可用的端点")
	}
	if len(paths) > 1 {
		return nil, fmt.Errorf("%w（已尝试 %s）", firstErr, strings.Join(paths, "、"))
	}
	return nil, firstErr
}

// callUpstream 按所选协议向用户提交的上游发起一次调用。
// timeout 是这道题的单题上限：生成题要吐整份作品源码，比逻辑题慢得多。
func (s *ModelDegradationService) callUpstream(ctx context.Context, input ModelDegradationInput, prompt string, timeout time.Duration) (string, error) {
	call, err := buildModelDegradationUpstreamRequest(input, prompt)
	if err != nil {
		return "", err
	}

	// 用 Extract 兼作候选可用性判据：取不出正文说明这个端点并不是在按本协议服务。
	raw, err := s.requestModelDegradationUpstream(
		ctx,
		http.MethodPost,
		call.Paths,
		call.Headers,
		call.Body,
		func(raw []byte) error {
			_, extractErr := call.Extract(raw)
			return extractErr
		},
		timeout,
		modelDegradationResponseLimit(call.Stream),
	)
	if err != nil {
		return "", err
	}
	return call.Extract(raw)
}

// modelDegradationResponseLimit 本次调用的响应体读取上限。
// 流式放宽到 16MB：SSE 每个事件都带信封开销，且生成题要吐整份作品源码。
func modelDegradationResponseLimit(stream bool) int64 {
	if stream {
		return modelDegradationMaxStreamResponseBytes
	}
	return modelDegradationMaxResponseBytes
}

// ListUpstreamModels 用用户提交的凭据读取上游的模型列表，供前端下拉候选。
//
// 候选必须来自被检测的那个上游：本功能的 Base URL 是用户任意填的，
// 跟本站模型广场里的模型往往对不上，拿广场列表去填只会选到上游没有的模型。
// 请求由服务端发起（浏览器直连第三方上游会被 CORS 挡掉），因此沿用与检测
// 相同的地址校验与 DNS 解析后校验，避免变成内网探测入口。
// 端点同样交给 modelDegradationEndpointPaths 归一化，用户只填域名也能取到列表。
func (s *ModelDegradationService) ListUpstreamModels(ctx context.Context, input ModelDegradationInput) ([]string, error) {
	baseURL, apiKey, err := validateModelDegradationCredentials(input.BaseURL, input.APIKey)
	if err != nil {
		return nil, err
	}

	protocol, err := normalizeModelDegradationProtocol(input.Protocol)
	if err != nil {
		return nil, err
	}

	headers := map[string]string{}
	// Anthropic 的 /models 用 x-api-key 认证且必须带 anthropic-version；
	// 两家的响应都是 {data:[{id}]}，所以解析逻辑可以共用。
	if protocol == ModelDegradationProtocolMessages {
		headers["x-api-key"] = apiKey
		headers["anthropic-version"] = modelDegradationAnthropicVersion
	} else {
		headers["Authorization"] = "Bearer " + apiKey
	}

	// 与检测题共用端点归一化与候选重试：用户只填域名（不带 /v1）时也能读到模型列表。
	// 「取不到模型列表」也算该候选不可用 —— 有些网关对未知路由回 200 + 一个错误 JSON。
	raw, err := s.requestModelDegradationUpstream(
		ctx,
		http.MethodGet,
		modelDegradationEndpointPaths(baseURL, modelDegradationModelsPath),
		headers,
		nil,
		func(raw []byte) error {
			models, extractErr := extractModelDegradationModelIDs(raw)
			if extractErr != nil {
				return extractErr
			}
			if len(models) == 0 {
				return fmt.Errorf("上游没有返回任何模型")
			}
			return nil
		},
		modelDegradationModelsTimeout,
		modelDegradationMaxResponseBytes,
	)
	if err != nil {
		return nil, err
	}

	models, err := extractModelDegradationModelIDs(raw)
	if err != nil {
		return nil, err
	}
	if len(models) == 0 {
		return nil, fmt.Errorf("上游没有返回任何模型")
	}
	return models, nil
}

// extractModelDegradationModelIDs 从上游 /models 响应里取出模型 ID。
//
// 兼容三种常见形状：{data:[{id}]}（OpenAI 标准）、{models:[{id}]}、裸数组 [{id}] 或 ["id"]。
func extractModelDegradationModelIDs(raw []byte) ([]string, error) {
	var probe any
	if err := json.Unmarshal(raw, &probe); err != nil {
		return nil, fmt.Errorf("上游响应不是合法 JSON")
	}

	switch value := probe.(type) {
	case []any:
		return collectModelDegradationModelIDs(value), nil
	case map[string]any:
		if errObj, ok := value["error"].(map[string]any); ok {
			if msg, ok := errObj["message"].(string); ok && strings.TrimSpace(msg) != "" {
				return nil, fmt.Errorf("上游返回错误：%s", truncateString(msg, modelDegradationErrorSnippetLimit))
			}
		}
		for _, key := range []string{"data", "models"} {
			if list, ok := value[key].([]any); ok {
				return collectModelDegradationModelIDs(list), nil
			}
		}
		// 既没有列表也没有标准 error 对象时，把上游自己的 message 透出来。
		// 有些网关对未知路由回 200 + {"code":404,"message":"未找到路由: /v1/models"}，
		// 只报「没有模型列表」会把真正的原因（路径不对）藏起来。
		for _, key := range []string{"message", "msg"} {
			if msg, ok := value[key].(string); ok && strings.TrimSpace(msg) != "" {
				return nil, fmt.Errorf("上游返回错误：%s", truncateString(msg, modelDegradationErrorSnippetLimit))
			}
		}
	}
	return nil, fmt.Errorf("上游响应里没有模型列表")
}

// collectModelDegradationModelIDs 从条目里挑出模型 ID，去重且保持原顺序。
func collectModelDegradationModelIDs(list []any) []string {
	ids := make([]string, 0, len(list))
	seen := make(map[string]struct{}, len(list))
	for _, entry := range list {
		var id string
		switch item := entry.(type) {
		case string:
			id = item
		case map[string]any:
			if s, ok := item["id"].(string); ok {
				id = s
			} else if s, ok := item["name"].(string); ok {
				id = s
			}
		}

		id = strings.TrimSpace(id)
		if id == "" {
			continue
		}
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}
	return ids
}

// extractModelDegradationChatContent 从 OpenAI 兼容（/chat/completions）响应中取出回答正文。
func extractModelDegradationChatContent(raw []byte) (string, error) {
	var parsed struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return "", fmt.Errorf("上游响应不是合法 JSON")
	}
	// 2xx 里带着 error 对象：按上游声明的错误码分类，不回显它的 message。
	if parsed.Error != nil && strings.TrimSpace(parsed.Error.Message) != "" {
		return "", diagnoseModelDegradationBodyError(raw)
	}
	if len(parsed.Choices) == 0 {
		return "", fmt.Errorf("上游响应中没有 choices")
	}
	return parsed.Choices[0].Message.Content, nil
}

// extractModelDegradationResponsesContent 从 OpenAI Responses（/responses）响应中取出回答正文。
//
// 正文藏在 output[].content[] 的 output_text 片段里，一条回答可能被切成多段；
// 同一层里还会有 reasoning 之类非正文的片段，只认 output_text。
func extractModelDegradationResponsesContent(raw []byte) (string, error) {
	var parsed struct {
		Output []struct {
			Content []struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"content"`
		} `json:"output"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return "", fmt.Errorf("上游响应不是合法 JSON")
	}
	// 2xx 里带着 error 对象：按上游声明的错误码分类，不回显它的 message。
	if parsed.Error != nil && strings.TrimSpace(parsed.Error.Message) != "" {
		return "", diagnoseModelDegradationBodyError(raw)
	}

	parts := make([]string, 0, len(parsed.Output))
	for _, entry := range parsed.Output {
		for _, part := range entry.Content {
			if part.Type == "output_text" && part.Text != "" {
				parts = append(parts, part.Text)
			}
		}
	}
	if len(parts) == 0 {
		return "", fmt.Errorf("上游响应中没有 output_text")
	}
	return strings.Join(parts, "\n"), nil
}

// extractModelDegradationMessagesContent 从 Anthropic Messages（/messages）响应中取出回答正文。
//
// 正文是 content[] 里 type=text 的片段；开了 extended thinking 时同一层还会有
// thinking 片段，只认 text。
func extractModelDegradationMessagesContent(raw []byte) (string, error) {
	var parsed struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return "", fmt.Errorf("上游响应不是合法 JSON")
	}
	// 2xx 里带着 error 对象：按上游声明的错误码分类，不回显它的 message。
	if parsed.Error != nil && strings.TrimSpace(parsed.Error.Message) != "" {
		return "", diagnoseModelDegradationBodyError(raw)
	}

	parts := make([]string, 0, len(parsed.Content))
	for _, part := range parsed.Content {
		if part.Type == "text" && part.Text != "" {
			parts = append(parts, part.Text)
		}
	}
	if len(parts) == 0 {
		return "", fmt.Errorf("上游响应中没有 text 内容")
	}
	return strings.Join(parts, "\n"), nil
}

// normalizeModelDegradationTasks 解析要执行的检测项，为空表示全部执行。
func normalizeModelDegradationTasks(tasks []string) map[string]bool {
	selected := make(map[string]bool, 2)
	for _, task := range tasks {
		switch strings.TrimSpace(task) {
		case ModelDegradationTaskLogic:
			selected[ModelDegradationTaskLogic] = true
		case ModelDegradationTaskRender:
			selected[ModelDegradationTaskRender] = true
		}
	}
	if len(selected) == 0 {
		selected[ModelDegradationTaskLogic] = true
		selected[ModelDegradationTaskRender] = true
	}
	return selected
}

// summarizeModelDegradationItems 汇总逻辑题通过数与生成题判定。
func summarizeModelDegradationItems(items []ModelDegradationItem) (logicPassed, logicTotal int, renderVerdict string) {
	for i := range items {
		switch items[i].TaskType {
		case ModelDegradationTaskLogic:
			logicTotal++
			if items[i].Passed {
				logicPassed++
			}
		case ModelDegradationTaskRender:
			renderVerdict = items[i].Verdict
		}
	}
	return logicPassed, logicTotal, renderVerdict
}

// summarizeModelDegradationVerdict 汇总单次检测的整体判定。
//
// 逻辑题仍按「答对 / 答错」判定是否降智；生成题不再判定（只展示作品），
// 因此不构成 degraded 也不计入通过率。只有当逻辑题可判定时整体才有 normal / degraded，
// 仅跑了生成题（未做智商判定）时整体无从判定，记 unknown。
func summarizeModelDegradationVerdict(logicPassed, logicTotal int, renderVerdict string, items []ModelDegradationItem) string {
	responded := 0
	for i := range items {
		if items[i].Verdict != ModelDegradationItemUnknown {
			responded++
		}
	}
	if responded == 0 {
		return ModelDegradationVerdictUnknown
	}
	if logicTotal > 0 && logicPassed < logicTotal {
		return ModelDegradationVerdictDegraded
	}
	// 生成题不再判定，renderVerdict 恒为 generated，不参与整体判定。
	if logicTotal == 0 {
		return ModelDegradationVerdictUnknown
	}
	return ModelDegradationVerdictNormal
}

// classifyModelDegradationRunError 把运行期上游错误归到结构化失败分类。
func classifyModelDegradationRunError(err error) string {
	if err == nil {
		return ""
	}
	if modelDegradationPartialOutput(err) != "" {
		return ModelDegradationFailureOutputLimit
	}
	var upstreamErr *modelDegradationUpstreamError
	if errors.As(err, &upstreamErr) {
		switch {
		case upstreamErr.Status == 401 || upstreamErr.Status == 402 || upstreamErr.Status == 403:
			return ModelDegradationFailureAuth
		case upstreamErr.Status == 404 || upstreamErr.Status == 422:
			return ModelDegradationFailureModel
		case upstreamErr.Status == 408 || upstreamErr.Status == 504 || upstreamErr.Status == 524:
			return ModelDegradationFailureTimeout
		}
		if strings.Contains(upstreamErr.Message, "超时") {
			return ModelDegradationFailureTimeout
		}
		return ModelDegradationFailureUpstream
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return ModelDegradationFailureTimeout
	}
	return ModelDegradationFailureUpstream
}

// classifyModelDegradationScheduledFailureMessage 在未显式传分类时按启动失败文案兜底归类。
func classifyModelDegradationScheduledFailureMessage(message string) string {
	lower := strings.ToLower(strings.TrimSpace(message))
	switch {
	case strings.Contains(message, "密钥") || strings.Contains(lower, "api key"):
		return ModelDegradationFailureConfigKey
	case strings.Contains(message, "API Base URL") || strings.Contains(message, "网关地址"):
		return ModelDegradationFailureConfigGateway
	case strings.Contains(message, "协议") || strings.Contains(message, "模型") || strings.Contains(message, "思考等级") || strings.Contains(message, "超时"):
		return ModelDegradationFailureConfigOther
	default:
		return ModelDegradationFailureOther
	}
}

var modelDegradationRenderNoncePattern = regexp.MustCompile(`校验码[：:]\s*([0-9A-Fa-f]{8})`)

// modelDegradationRenderPromptNonce 从生成题题面里取回本轮校验码；取不到返回空串。
func modelDegradationRenderPromptNonce(prompt string) string {
	match := modelDegradationRenderNoncePattern.FindStringSubmatch(prompt)
	if len(match) < 2 {
		return ""
	}
	return strings.ToUpper(strings.TrimSpace(match[1]))
}

// validateModelDegradationRenderArtwork 校验模型回复里是否包含完整的 SVG。
// 第二个返回值表示是否存在本轮校验码（未提供校验码时视为存在）。
func validateModelDegradationRenderArtwork(response, nonce string) (bool, bool) {
	trimmed := strings.TrimSpace(response)
	if trimmed == "" {
		return false, false
	}
	artwork := modelDegradationRenderArtworkPattern.FindString(trimmed)
	if artwork == "" {
		return false, false
	}
	if nonce == "" {
		return true, true
	}
	return true, strings.Contains(strings.ToUpper(artwork), strings.ToUpper(nonce))
}

var modelDegradationRenderArtworkPattern = regexp.MustCompile(`(?is)<svg(?:\s[^>]*)?>.*?</svg\s*>`)
