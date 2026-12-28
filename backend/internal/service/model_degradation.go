package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

// 检测轮次的来源：手动发起或定时任务触发。
const (
	ModelDegradationTriggerManual    = "manual"
	ModelDegradationTriggerScheduled = "scheduled"
)

// 检测结果的审核状态。手动检测默认 approved（直接进历史墙）；
// 定时检测先落 pending，管理端审核通过后才进历史墙，驳回则只留在定时结果页。
const (
	ModelDegradationReviewApproved = "approved"
	ModelDegradationReviewPending  = "pending"
	ModelDegradationReviewRejected = "rejected"
)

// 定时配置最近一次触发结果的状态。
const (
	ModelDegradationScheduleStatusRunning   = "running"
	ModelDegradationScheduleStatusTriggered = "triggered"
	ModelDegradationScheduleStatusSkipped   = "skipped"
	ModelDegradationScheduleStatusFailed    = "failed"
)

// 定时批次的状态：执行中、全部成功、部分失败、全部失败（含配置未就绪）。
const (
	ModelDegradationRoundStatusRunning       = "running"
	ModelDegradationRoundStatusSuccess       = "success"
	ModelDegradationRoundStatusPartialFailed = "partial_failed"
	ModelDegradationRoundStatusFailed        = "failed"
)

// 定时批次的触发方式：定时触发、配置页立即执行、失败重跑。
const (
	ModelDegradationRoundTriggerCron   = "cron"
	ModelDegradationRoundTriggerManual = "manual"
	ModelDegradationRoundTriggerRetry  = "retry"
)

// 结构化的失败分类：前端据此展示分类标签与可操作入口（创建密钥、去系统设置、重跑等）。
const (
	ModelDegradationFailureConfigKey     = "config_key"
	ModelDegradationFailureConfigGateway = "config_gateway"
	ModelDegradationFailureConfigOther   = "config_other"
	ModelDegradationFailureAuth          = "auth"
	ModelDegradationFailureModel         = "model"
	ModelDegradationFailureTimeout       = "timeout"
	ModelDegradationFailureUpstream      = "upstream"
	ModelDegradationFailureOutputLimit   = "output_limit"
	ModelDegradationFailureInvalidArt    = "invalid_artwork"
	ModelDegradationFailureInterrupted   = "interrupted"
	ModelDegradationFailureOther         = "other"
)

// 检测任务的运行状态。
const (
	ModelDegradationStatusRunning   = "running"
	ModelDegradationStatusCompleted = "completed"
	ModelDegradationStatusFailed    = "failed"
	// ModelDegradationStatusCancelled 用户手动中止。与 failed 分开是为了让前端
	// 能区分「你自己按了停止」和「上游出错了」，二者的提示完全不同。
	ModelDegradationStatusCancelled = "cancelled"
)

// ErrModelDegradationRunInProgress 该用户已有一轮检测在执行。
//
// 执行名额是进程级共享的（modelDegradationMaxConcurrent），而单轮最长能占用它
// 约 62 分钟（生成题超时上限 60 分钟 + 逻辑题 60s + 收尾余量）；不拦并发提交的话，
// 多出来的请求不会失败，而是变成无上限的 goroutine 排队 —— 每个排队协程还攥着用户提交的 API Key。
var ErrModelDegradationRunInProgress = errors.New("已有一轮检测正在进行，请等它结束后再发起")

// ErrModelDegradationRunNotCancellable 要中止的检测已经不在运行中。
//
// 由 MarkRunCancelled 的条件更新保证：WHERE 里带 status = running，
// 已完结或已被中止过一次的行不会被二次更新。
var ErrModelDegradationRunNotCancellable = errors.New("该检测已结束，无需中止")

// ErrModelDegradationHistoryHostInvalid 要隐藏 / 恢复的上游主机名格式不合法。
var ErrModelDegradationHistoryHostInvalid = errors.New("上游主机名格式无效")

// ErrModelDegradationHistoryGroupInvalid 要隐藏 / 恢复的分组 ID 不合法。
var ErrModelDegradationHistoryGroupInvalid = errors.New("分组 ID 无效")

// ErrModelDegradationRunNotFound 要删除 / 恢复的检测结果不存在，或已处于目标状态。
var ErrModelDegradationRunNotFound = errors.New("检测记录不存在")

// ErrModelDegradationTaskPresetNotFound 要编辑 / 删除的预制题不存在。
var ErrModelDegradationTaskPresetNotFound = errors.New("预制题不存在")

// ErrModelDegradationTaskPresetKeyExists 同类型下已有相同 key 的预制题。
var ErrModelDegradationTaskPresetKeyExists = errors.New("同类型下已存在相同 key 的预制题")

// ErrModelDegradationTaskPresetLastOfType 每种检测项至少要保留一道预制题，
// 否则用户端会没有题可跑，删除最后一道时直接拒绝。
var ErrModelDegradationTaskPresetLastOfType = errors.New("该类型至少保留一道预制题")

// ModelDegradationCancelledMessage 中止原因。仓储的条件更新与 execute 收尾都写
// 这一句，两处指向同一个常量，避免前端看到两种说法。
const ModelDegradationCancelledMessage = "已手动中止"

// 思考等级（reasoning_effort）的可选档位，从浅到深。
//
// 取值与源站 manxue.ai 的下拉一致，也落在本仓既有的 REASONING_EFFORT_LEVELS
// （frontend/src/constants/channel.ts）子集内。空串表示不指定。
var modelDegradationReasoningEfforts = []string{"low", "medium", "high", "xhigh", "max"}

// normalizeModelDegradationReasoningEffort 归一化思考等级。
//
// 空串合法（表示请求里不带该字段）；其余取值必须是已知档位，
// 否则直接拒绝 —— 把任意字符串透传给上游只会换回一个难懂的上游报错。
func normalizeModelDegradationReasoningEffort(raw string) (string, error) {
	effort := strings.ToLower(strings.TrimSpace(raw))
	if effort == "" {
		return "", nil
	}
	for _, allowed := range modelDegradationReasoningEfforts {
		if effort == allowed {
			return effort, nil
		}
	}
	return "", fmt.Errorf("思考等级无效：%s（可选 %s）", raw, strings.Join(modelDegradationReasoningEfforts, " / "))
}

// 上游协议。三种协议的端点、认证头、请求体与响应体形状都不一样，
// 因此必须随检测记录一起存下来，否则无法解释「同一个模型换了协议之后判定变了」。
const (
	// ModelDegradationProtocolChatCompletions OpenAI 兼容的 /chat/completions。
	// 也是本功能在支持多协议之前的唯一协议，因此是默认值。
	ModelDegradationProtocolChatCompletions = "chat_completions"
	// ModelDegradationProtocolResponses OpenAI Responses API（/responses），源站 manxue.ai 的默认协议。
	ModelDegradationProtocolResponses = "responses"
	// ModelDegradationProtocolMessages Anthropic Messages API（/messages），Claude 官方端点用这个。
	ModelDegradationProtocolMessages = "messages"
)

// modelDegradationProtocols 协议可选值，顺序即前端下拉顺序。
var modelDegradationProtocols = []string{
	ModelDegradationProtocolChatCompletions,
	ModelDegradationProtocolResponses,
	ModelDegradationProtocolMessages,
}

// normalizeModelDegradationProtocol 归一化协议。
//
// 空串落到 chat_completions：这是本功能此前的唯一行为，老请求与老记录都按它解释。
// 其余取值必须是已知协议，否则直接拒绝 —— 把未知协议透传下去只会拼出一个
// 不存在的端点，报错信息还看不出是协议写错了。
func normalizeModelDegradationProtocol(raw string) (string, error) {
	protocol := strings.ToLower(strings.TrimSpace(raw))
	if protocol == "" {
		return ModelDegradationProtocolChatCompletions, nil
	}
	for _, allowed := range modelDegradationProtocols {
		if protocol == allowed {
			return protocol, nil
		}
	}
	return "", fmt.Errorf("协议无效：%s（可选 %s）", raw, strings.Join(modelDegradationProtocols, " / "))
}

// ModelDegradationRun 一次降智检测。
//
// 注意：这里不保存用户提交的 API Key。凭据只活在当次检测的调用栈里，
// 落库或回传给前端都没有必要，见 migrations/249_model_audit.sql 的说明。
type ModelDegradationRun struct {
	ID     int64
	UserID int64
	// OwnerEmail 发起者邮箱，由仓储层 LEFT JOIN users 带出，只为共享历史里展示用
	// （对外一律脱敏后再出网）。它不落库，CreateRun 不会写这个字段。
	OwnerEmail string
	// GroupID / GroupName 本次检测填的 Key 若命中发起者本人名下的平台 Key，
	// 就记下它绑定的分组。命中不了（填的是第三方上游 Key）时 GroupID 为 nil、GroupName 为空。
	// GroupName 是发起时的名字快照 —— 分组会被改名或删除，历史记录要保留当时的语义。
	GroupID   *int64
	GroupName string
	// GroupRateMultiplier 是这次检测命中分组的当前倍率，由仓储 LEFT JOIN groups 带出。
	// 不落库：分组会改倍率 / 改名甚至删除，历史墙展示的是分组现在的倍率；
	// 未命中分组（第三方上游 Key）时为 0，和「免费分组」同值 —— 展示侧靠 GroupName 是否为空区分。
	GroupRateMultiplier float64
	// GroupPlatform 是命中分组所属平台，由仓储 LEFT JOIN groups 带出，未命中分组时为空。
	// 历史墙据此做平台级联筛选；与倍率一样取实时值，不存快照。
	GroupPlatform string
	BaseURL       string
	ModelID       string
	// Protocol 本次检测使用的上游协议；取值见 ModelDegradationProtocol*，空串按 chat_completions 处理。
	Protocol string
	// ReasoningEffort 本次检测使用的思考等级；空串表示未指定。
	// 取值见 modelDegradationReasoningEfforts。
	ReasoningEffort string
	// RenderTimeoutSeconds 本次检测生成题的单题超时（秒）。0 表示调用方没指定、按默认值处理。
	// 取值范围见 modelDegradationRenderTaskTimeoutMin/Max。
	RenderTimeoutSeconds int
	// MaxOutputTokens 本次检测实际使用的输出上限（token，含推理 token）。
	// 落库的是解析后的确定值：没指定时也按协议与模型填上默认档 ——
	// 历史记录里必须看得出「这一轮的上限是多少」，否则输出被截断时无法归因。
	MaxOutputTokens int
	Status          string
	Verdict         string
	LogicPassed     int
	LogicTotal      int
	RenderVerdict   string
	ErrorMessage    string
	DurationMs      int
	CreatedAt       time.Time
	CompletedAt     *time.Time
	// Retrying 这轮检测当前是否正有一次自动重试在进行（含退避等待期）。
	// 只活在内存里：读取详情时由服务层补齐，不落库；重试结束即恢复 false。
	Retrying bool
	Items    []ModelDegradationItem
	// TriggerSource 本轮来源：manual（默认）或 scheduled。
	TriggerSource string
	// ScheduleID 定时轮次所属的定时配置 ID；手动轮次为 nil。
	ScheduleID *int64
	// ReviewStatus 审核状态：approved / pending / rejected。
	ReviewStatus string
	// ReviewNote 审核备注（驳回原因等）。
	ReviewNote string
	// ReviewedBy / ReviewedAt 审核人与审核时间；未审核为空。
	ReviewedBy *int64
	ReviewedAt *time.Time
	// RoundID 所属定时批次；手动轮次为空。
	RoundID *int64
	// FailureCategory 结构化失败分类；成功为空。取值见 ModelDegradationFailure*。
	FailureCategory string
	// DeletedAt / DeletedBy 管理员对单条检测结果的软删除标记：
	// 非空表示这条结果已从普通用户的历史列表与详情中隐藏，管理员仍可见并可恢复。
	DeletedAt *time.Time
	DeletedBy *int64
}

// ModelDegradationSchedule 一条「分组定时鹈鹕测试」配置。
//
// 每个分组最多一条（group_id 唯一）。配置不保存密钥：运行时按创建人名下、
// 绑定该分组、名称等于分组名的 active 密钥动态解析。
type ModelDegradationSchedule struct {
	ID                   int64
	GroupID              int64
	GroupName            string
	Enabled              bool
	CronExpr             string
	ModelIDs             []string
	Protocol             string
	ReasoningEffort      string
	RenderTimeoutSeconds int
	MaxOutputTokens      int
	// TaskType / TaskKey 对应默认题库中的一道预制题；均为空时沿用题库首道生成题。
	TaskType             string
	TaskKey              string
	Scene                string
	LastStatus           string
	LastMessage          string
	LastRunAt            *time.Time
	NextRunAt            *time.Time
	CreatedBy            int64
	CreatedAt            time.Time
	UpdatedAt            time.Time
	// KeyReady 运行时计算：创建人名下是否存在同名可用的 active 密钥（不落库）。
	KeyReady bool
	// LatestRound 运行时计算：最近一次定时批次（不落库）。
	LatestRound *ModelDegradationRound
}

// ModelDegradationRound 定时鹈鹕测试的一轮批次（一次触发对应一轮）。
//
// 配置类失败（密钥缺失、网关未配置等）不逐模型写检测记录，只在本批次上记一条
// error_category / error_message，并复用最近一条同配置失败批次做降噪。
type ModelDegradationRound struct {
	ID            int64
	ScheduleID    int64
	GroupID       int64
	GroupName     string
	TriggerType   string
	Status        string
	TotalModels   int
	SuccessModels int
	FailedModels  int
	ErrorCategory string
	ErrorMessage  string
	RepeatCount   int
	NotifiedAt    *time.Time
	AlertedAt     *time.Time
	LastAttemptAt time.Time
	CreatedAt     time.Time
	CompletedAt   *time.Time
	// Runs 批次内的检测结果（仅列表 / 详情读取时填充，不单独落库）。
	Runs []ModelDegradationRun
}

// ModelDegradationRoundFilter 批次列表筛选条件。
type ModelDegradationRoundFilter struct {
	ReviewStatus string
	GroupID      *int64
	ModelID      string
	Status       string
	Limit        int
}

// ModelDegradationScheduleGroup 可作为定时测试目标的分组（附带密钥就绪状态）。
type ModelDegradationScheduleGroup struct {
	GroupID   int64
	GroupName string
	Platform  string
	Status    string
	KeyReady  bool
}

// ModelDegradationScheduleKey 定时测试用到的同名平台 API Key。
type ModelDegradationScheduleKey struct {
	ID      int64
	Name    string
	GroupID int64
	Key     string
}

// ModelDegradationScheduleInput 新建 / 编辑定时配置的入参。
type ModelDegradationScheduleInput struct {
	GroupID              int64    `json:"group_id"`
	Enabled              bool     `json:"enabled"`
	CronExpr             string   `json:"cron_expr"`
	ModelIDs             []string `json:"model_ids"`
	Protocol             string   `json:"protocol"`
	ReasoningEffort      string   `json:"reasoning_effort"`
	RenderTimeoutSeconds int      `json:"render_timeout_seconds"`
	MaxOutputTokens      int      `json:"max_output_tokens"`
	TaskType             string   `json:"task_type"`
	TaskKey              string   `json:"task_key"`
	Scene                string   `json:"scene"`
}

// ModelDegradationScheduledResultFilter 定时结果列表的筛选条件。
type ModelDegradationScheduledResultFilter struct {
	ReviewStatus string
	GroupID      *int64
	ModelID      string
	Status       string
	Limit        int
}

// 定时配置与审核相关的哨兵错误，供 handler 映射成对应的 HTTP 状态码。
var (
	ErrModelDegradationScheduleNotFound         = errors.New("定时配置不存在")
	ErrModelDegradationScheduleGroupNotFound    = errors.New("分组不存在")
	ErrModelDegradationScheduleGroupExists      = errors.New("该分组已存在定时配置")
	ErrModelDegradationScheduleKeyMissing       = errors.New("该分组尚未创建同名可用密钥，请先创建")
	ErrModelDegradationScheduleKeyAlreadyExists = errors.New("同名密钥已存在，无需重复创建")
	ErrModelDegradationScheduledRunInProgress   = errors.New("该分组上一轮定时检测仍在执行，请稍后再试")
	ErrModelDegradationReviewInvalidAction      = errors.New("审核操作无效")
	ErrModelDegradationReviewNoRunnable         = errors.New("没有可审核的定时结果（记录可能已审核或状态不可通过）")
	ErrModelDegradationRoundNotFound            = errors.New("定时批次不存在")
	ErrModelDegradationRoundNoFailedModels      = errors.New("本轮没有可重跑的失败模型")
	ErrModelDegradationRoundScheduleMissing     = errors.New("定时配置已删除，无法重跑本轮")
)

// ModelDegradationItem 单道题的检测明细。
type ModelDegradationItem struct {
	ID       int64
	RunID    int64
	TaskType string
	TaskKey  string
	Prompt   string
	Expected string
	Response string
	Passed   bool
	Verdict  string
	Detail   string
	// FailureCategory 运行期失败分类（仅内存传递，不落库）。
	FailureCategory string
	SourceHash      string
	DurationMs      int
	CreatedAt       time.Time
}

// ModelDegradationQuestion 一道实际要跑的题。
//
// 预制题与自定义题共用这个结构：预制题的 Prompt / Expected 由服务端按 Key 填，
// 自定义题则由调用方直接给。Key 为 modelDegradationCustomKey 表示这是自定义题。
type ModelDegradationQuestion struct {
	TaskType string
	Key      string
	Prompt   string
	// Expected 逻辑题的期望答案（数字）。生成题不用。
	Expected string
	// Scene 预制生成题的场景；留空表示不限定场景（默认），题面里不会出现场景句。
	// 只对 key = modelDegradationRenderKey 的预制生成题生效：自定义题的正文由调用方
	// 自己写，题面里没有场景占位符，传了也不会被用上。
	Scene string
}

// ModelDegradationTaskOption 题库里的一道预制题，供前端铺下拉与「查看题目」。
type ModelDegradationTaskOption struct {
	TaskType string
	Key      string
	// Title 短标题，给下拉选项用。
	Title string
	// Prompt 题目全文。
	Prompt string
	// Expected 逻辑题的期望答案；生成题为空。
	Expected string
	// Scenes 生成题可选的场景池；逻辑题为空。
	Scenes []string
}

// ModelDegradationTaskPreset 题库里可维护的一道预制题（持久化形态）。
//
// 逻辑题存题目全文与期望答案；生成题存题面模板（含 {sceneClause} / {nonce}
// 占位符）与场景池。数据库为空时由内置默认值兜底。
type ModelDegradationTaskPreset struct {
	ID       int64
	TaskType string
	Key      string
	Title    string
	Prompt   string
	Expected string
	Scenes   []string
	// SortOrder 越小越靠前；「默认选中」与老调用方兜底都取该类型的第一道。
	SortOrder int
	CreatedAt time.Time
	UpdatedAt time.Time
}

// ModelDegradationTaskPresetInput 管理端新建 / 更新预制题的入参。
type ModelDegradationTaskPresetInput struct {
	TaskType  string   `json:"task_type"`
	Key       string   `json:"key"`
	Title     string   `json:"title"`
	Prompt    string   `json:"prompt"`
	Expected  string   `json:"expected"`
	Scenes    []string `json:"scenes"`
	SortOrder int      `json:"sort_order"`
}

// ModelDegradationInput 发起一次检测的入参。
type ModelDegradationInput struct {
	BaseURL string
	APIKey  string
	ModelID string
	// Protocol 上游协议；留空按 chat_completions 处理。
	// 取值见 ModelDegradationProtocol*，非法值会被拒绝。
	Protocol string
	// ReasoningEffort 思考等级；留空表示请求里不带该字段。
	// 取值见 modelDegradationReasoningEfforts，非法值会被拒绝。
	ReasoningEffort string
	// RenderTimeoutSeconds 生成题的单题超时（秒）；0 或负数表示用默认值。
	// 超出 modelDegradationRenderTaskTimeoutMin/Max 会被拒绝。
	RenderTimeoutSeconds int
	// MaxOutputTokens 输出上限（token，含推理 token）；0 表示不指定，
	// 按协议与模型取默认档（messages: haiku 等老模型 8192，其余 32000；
	// chat / responses: 16000）。超出 modelDegradationMaxOutputTokensMin/Max 会被拒绝。
	MaxOutputTokens int
	// Tasks 指定要跑的检测项，为空表示全部。取值见 ModelDegradationTaskLogic / ModelDegradationTaskRender。
	// 仅在 Questions 为空时生效 —— 那时每个选中的类型跑它的第一道预制题（老调用方的行为）。
	Tasks []string
	// Questions 指定要跑的具体题目（预制题的 Key 或自定义题的正文）。
	// 非空时以它为准，Tasks 被忽略。数量上限见 modelDegradationMaxLogicQuestions /
	// modelDegradationMaxRenderQuestions。
	Questions []ModelDegradationQuestion
}

// ModelDegradationScheduledInput 定时任务发起单轮鹈鹕检测的入参。
//
// BaseURL 是系统设置中的平台网关地址（服务端可信配置，允许内网/本机地址），
// APIKey 由调度器在运行时按分组同名密钥规则动态解析，不落库到定时配置。
type ModelDegradationScheduledInput struct {
	UserID     int64
	ScheduleID int64
	// RoundID 所属定时批次；手动/定时启动均应带上，用于批次汇总。
	RoundID *int64
	// FailureCategory 启动失败时的结构化分类。
	FailureCategory      string
	GroupID              int64
	GroupName            string
	BaseURL              string
	APIKey               string
	ModelID              string
	Protocol             string
	ReasoningEffort      string
	RenderTimeoutSeconds int
	MaxOutputTokens      int
	TaskType             string
	TaskKey              string
	Scene                string
}

// renderTimeout 本次检测生成题的单题超时。未指定时落到默认值。
func (in ModelDegradationInput) renderTimeout() time.Duration {
	return modelDegradationRenderTimeout(in.RenderTimeoutSeconds)
}

// ModelDegradationRepository 检测记录的持久化接口。
type ModelDegradationRepository interface {
	CreateRun(ctx context.Context, run *ModelDegradationRun) error
	CreateItems(ctx context.Context, items []ModelDegradationItem) error
	FinishRun(ctx context.Context, run *ModelDegradationRun) error
	// GetRun / ListRuns 是共享历史：不带 user_id 过滤，任何人都能读到全部检测记录。
	// 读取放开、写入不放开 —— 中止仍由 MarkRunCancelled 的 user_id 过滤拦着。
	//
	// ListRuns 的 includeHidden=false 表示「普通用户视图」：按管理端配置屏蔽
	// 隐藏的分组 / 第三方上游记录，且未命中分组的记录只保留 viewerUserID 自己的；
	// true 表示管理端视图，返回全量数据。
	GetRun(ctx context.Context, runID int64) (*ModelDegradationRun, error)
	ListRuns(ctx context.Context, limit int, includeHidden bool, viewerUserID int64) ([]ModelDegradationRun, error)
	// SoftDeleteRun / RestoreRun 管理员对单条检测结果做软删除与恢复。
	// 返回值表示目标行是否存在且状态发生了对应变化：
	//   - SoftDeleteRun 为 false：记录不存在或已被删除；
	//   - RestoreRun 为 false：记录不存在或未被删除。
	SoftDeleteRun(ctx context.Context, runID, deletedBy int64) (bool, error)
	RestoreRun(ctx context.Context, runID int64) (bool, error)
	// CountSourceHash 统计该源码指纹在历史记录中已出现的次数，用于识别
	// 「多次检测返回同一份源码」。返回 0 表示这是首次出现。
	CountSourceHash(ctx context.Context, hash string) (int, error)
	// MarkStaleRunsFailed 把超出各自有效期仍停留在 running 的任务标记为失败。
	// 进程重启会让内存中的执行协程消失，没有这一步这些记录会永远卡在 running。
	//
	// 有效期逐行算：该行的 render_timeout_seconds + baseSeconds。baseSeconds 是
	// 「与生成题超时无关的那部分预算」（逻辑题预算 + 收尾余量 + 宽限期，见
	// modelDegradationStaleBaseSeconds）—— 传一个统一的时间点做不到这一点，
	// 会让选了长超时的轮次被提前判失败。
	MarkStaleRunsFailed(ctx context.Context, baseSeconds int) error
	// HasActiveRun 判断该用户是否有仍在有效期内的执行中任务。
	// 超出各自有效期的 running 行视为进程重启的残留、不算占用名额，
	// 否则一次异常退出就会把该用户永久锁死。有效期口径同 MarkStaleRunsFailed。
	HasActiveRun(ctx context.Context, userID int64, baseSeconds int) (bool, error)
	// MarkRunCancelled 把指定检测标记为用户中止。
	// 第二个返回值表示这行是不是「属于自己的、仍在 running」——false 说明
	// 它已经完结或已被中止过，调用方应据此回绝，不要重复更新。
	MarkRunCancelled(ctx context.Context, userID, runID int64) (bool, error)
	// LookupAPIKeyGroup 用检测请求里填的明文 Key 反查平台 API Key 绑定的分组，
	// 只认该用户名下的 Key。命中返回 groupID（可为 nil，表示该 Key 未绑分组）与分组名；
	// 未命中返回 (nil, "", nil) —— 填的是第三方上游 Key 属于常态，不算错误。
	LookupAPIKeyGroup(ctx context.Context, userID int64, apiKey string) (*int64, string, error)
	// DeleteRunsOlderThan 物理删除 created_at 早于 cutoff 的历史记录，单次最多 batchSize 条。
	// 返回本次实际删掉的行数（0 表示已经清完）。仍在跑的那一条不删。
	DeleteRunsOlderThan(ctx context.Context, cutoff time.Time, batchSize int) (int64, error)
	// DeleteRunsBeyondKeep 只保留最新的 keep 条，超出的按时间倒序物理删除，
	// 单次最多 batchSize 条。天数闸之外的条数兜底。
	DeleteRunsBeyondKeep(ctx context.Context, keep, batchSize int) (int64, error)
	// ListHiddenHistoryTargets 读取检测历史的隐藏清单：分组 ID 与上游主机。
	ListHiddenHistoryTargets(ctx context.Context) ([]int64, []string, error)
	// SetHiddenHistoryGroup / SetHiddenHistoryHost 追加或移除一个隐藏目标，幂等；
	// host 由 service 归一化后传入。
	SetHiddenHistoryGroup(ctx context.Context, groupID int64, hidden bool) error
	SetHiddenHistoryHost(ctx context.Context, host string, hidden bool) error
	// ListHistoryHostStats 按主机统计没命中分组的记录数（历史墙的「上游主机」桶
	// 清单），供管理端挑选要隐藏的第三方上游。
	ListHistoryHostStats(ctx context.Context, limit int) ([]ModelDegradationHistoryHostStat, error)
	// ListHistoryGroupStats 按分组归集历史里出现过的名称快照与时间范围，
	// 供管理端可见性页补出已删除分组、展示名称变更时间线。
	ListHistoryGroupStats(ctx context.Context) ([]ModelDegradationHistoryGroupStat, error)

	// ---------- 预制题库 ----------
	// ListModelDegradationTaskPresets 按 sort_order、ID 升序列出全部预制题。
	ListModelDegradationTaskPresets(ctx context.Context) ([]ModelDegradationTaskPreset, error)
	// GetModelDegradationTaskPreset 读取单个预制题；不存在返回 (nil, nil)。
	GetModelDegradationTaskPreset(ctx context.Context, id int64) (*ModelDegradationTaskPreset, error)
	// CreateModelDegradationTaskPreset 新建预制题并回填 ID 与时间戳。
	CreateModelDegradationTaskPreset(ctx context.Context, preset *ModelDegradationTaskPreset) error
	// UpdateModelDegradationTaskPreset 更新预制题的字段并刷新 updated_at。
	UpdateModelDegradationTaskPreset(ctx context.Context, preset *ModelDegradationTaskPreset) error
	// DeleteModelDegradationTaskPreset 删除单个预制题。
	DeleteModelDegradationTaskPreset(ctx context.Context, id int64) error

	// ---------- 定时鹈鹕测试配置 ----------
	ListModelDegradationSchedules(ctx context.Context) ([]ModelDegradationSchedule, error)
	GetModelDegradationSchedule(ctx context.Context, id int64) (*ModelDegradationSchedule, error)
	GetModelDegradationScheduleByGroup(ctx context.Context, groupID int64) (*ModelDegradationSchedule, error)
	CreateModelDegradationSchedule(ctx context.Context, schedule *ModelDegradationSchedule) error
	UpdateModelDegradationSchedule(ctx context.Context, schedule *ModelDegradationSchedule) error
	DeleteModelDegradationSchedule(ctx context.Context, id int64) error
	// ListDueModelDegradationSchedules 读取启用且 next_run_at <= now 的配置。
	ListDueModelDegradationSchedules(ctx context.Context, now time.Time) ([]ModelDegradationSchedule, error)
	// ClaimModelDegradationScheduleRun 原子抢占本轮执行权并推进 next_run_at。
	// 条件更新 enabled 且 next_run_at <= now：多实例同时到点时只有一个返回 true。
	ClaimModelDegradationScheduleRun(ctx context.Context, id int64, now, nextRunAt time.Time) (bool, error)
	// UpdateModelDegradationScheduleRuntime 记录最近一次触发状态与时间。
	// lastRunAt 为 nil 时只更新状态与文案（不覆盖 last_run_at）。
	UpdateModelDegradationScheduleRuntime(ctx context.Context, id int64, status, message string, lastRunAt *time.Time) error
	// ResyncModelDegradationScheduleNextRun 修复启用配置缺失的 next_run_at。
	ResyncModelDegradationScheduleNextRun(ctx context.Context, id int64, nextRunAt time.Time) error

	// ListModelDegradationScheduleGroups 列出可选分组及当前用户名下同名密钥是否就绪。
	ListModelDegradationScheduleGroups(ctx context.Context, userID int64) ([]ModelDegradationScheduleGroup, error)
	// GetModelDegradationScheduleGroup 读取单个分组基础信息。
	GetModelDegradationScheduleGroup(ctx context.Context, groupID int64) (*ModelDegradationScheduleGroup, error)
	// FindModelDegradationScheduleKey 按「用户名下 + 绑定分组 + 名称等于分组名 + active」查找密钥，
	// 多条时取最新一条；未找到返回 (nil, nil)。
	FindModelDegradationScheduleKey(ctx context.Context, userID, groupID int64, keyName string) (*ModelDegradationScheduleKey, error)
	// CreateModelDegradationScheduleKey 直接创建一条同名绑定分组的平台 API Key。
	CreateModelDegradationScheduleKey(ctx context.Context, userID, groupID int64, name, key string) (*ModelDegradationScheduleKey, error)

	// HasActiveScheduledRun 判断该定时配置是否有仍在有效期内的执行中轮次。
	HasActiveScheduledRun(ctx context.Context, scheduleID int64, baseSeconds int) (bool, error)
	// ListScheduledModelDegradationRuns 定时结果页列表（含各种审核状态）。
	ListScheduledModelDegradationRuns(ctx context.Context, filter ModelDegradationScheduledResultFilter) ([]ModelDegradationRun, error)
	// CountScheduledModelDegradationRuns 按审核状态统计定时结果数量。
	CountScheduledModelDegradationRuns(ctx context.Context) (map[string]int, error)
	// ReviewScheduledModelDegradationRun 审核单条定时结果：
	// 仅定时轮次且仍为 pending 才能流转；approved 还要求 status = completed。
	ReviewScheduledModelDegradationRun(ctx context.Context, runID int64, reviewStatus string, reviewerID int64, note string) (bool, error)

	// ---------- 定时批次与失败分类 ----------
	// CreateModelDegradationRound 新建 running 批次并回填 ID 与时间戳。
	CreateModelDegradationRound(ctx context.Context, round *ModelDegradationRound) error
	// RecordModelDegradationConfigFailureRound 记录一次配置未就绪的失败批次；
	// 若该配置最近一轮仍是配置失败批次则复用并累加 repeat_count，避免逐次堆积。
	RecordModelDegradationConfigFailureRound(ctx context.Context, round *ModelDegradationRound) error
	// GetModelDegradationRound 读取单个批次；不存在返回 (nil, nil)。
	GetModelDegradationRound(ctx context.Context, id int64) (*ModelDegradationRound, error)
	// GetLatestModelDegradationRound 读取某定时配置的最近一轮批次；没有返回 (nil, nil)。
	GetLatestModelDegradationRound(ctx context.Context, scheduleID int64) (*ModelDegradationRound, error)
	// RecomputeModelDegradationRound 按批次内检测记录汇总成功 / 失败数与批次状态。
	RecomputeModelDegradationRound(ctx context.Context, roundID int64) error
	// ListScheduledModelDegradationRounds 定时批次列表（含筛选、limit），填充 Runs。
	ListScheduledModelDegradationRounds(ctx context.Context, filter ModelDegradationRoundFilter) ([]ModelDegradationRound, error)
	// ListModelDegradationRoundRuns 读取批次内检测记录（可按审核状态 / 模型过滤）。
	ListModelDegradationRoundRuns(ctx context.Context, roundID int64, reviewStatus, modelID string) ([]ModelDegradationRun, error)
	// ListUnnotifiedModelDegradationRounds 读取尚未处理通知的失败 / 部分失败批次。
	ListUnnotifiedModelDegradationRounds(ctx context.Context, limit int) ([]ModelDegradationRound, error)
	// MarkModelDegradationRoundNotified 标记批次已处理通知；alertSent=true 时同时记录实际告警时间。
	MarkModelDegradationRoundNotified(ctx context.Context, roundID int64, notifiedAt time.Time, alertSent bool) error
	// HasRecentModelDegradationRoundAlert 判断该配置在 since 之后是否已发过失败告警（冷却，按实际告警时间）。
	HasRecentModelDegradationRoundAlert(ctx context.Context, scheduleID int64, since time.Time) (bool, error)
	// PreviousRoundHadFailures 判断该批次之前最近一轮已完成批次是否存在失败模型。
	PreviousRoundHadFailures(ctx context.Context, round *ModelDegradationRound) (bool, error)
	// DeleteRoundsOlderThan 物理删除早于 cutoff 的已完结批次（清理任务同步清理批次表）。
	DeleteRoundsOlderThan(ctx context.Context, cutoff time.Time) error
}

// ModelDegradationScheduleKeyService 定时测试服务需要的平台 API Key 能力。
type ModelDegradationScheduleKeyService interface {
	GenerateKey() (string, error)
	InvalidateAuthCacheByKey(ctx context.Context, key string)
}

// ModelDegradationHistoryHostStat 是检测历史里按主机归桶的第三方上游记录数。
type ModelDegradationHistoryHostStat struct {
	Host     string
	RunCount int64
}

// ModelDegradationHistoryGroupNameSpan 是某个分组在历史记录里出现过的一段名称快照。
// 分组改名不会回写历史记录（group_name 是发起时快照），按快照区间能还原名称变更时间线。
type ModelDegradationHistoryGroupNameSpan struct {
	Name        string
	RunCount    int64
	FirstSeenAt time.Time
	LastSeenAt  time.Time
}

// ModelDegradationHistoryGroupStat 是历史里实际出现过的分组统计（含已删除分组）。
type ModelDegradationHistoryGroupStat struct {
	GroupID  int64
	RunCount int64
	// Platform / RateMultiplier 来自 groups 表（含已软删除的行），让历史里的分组也能
	// 展示平台与倍率；分组被物理清掉或从未存在时为空 / 0。
	Platform       string
	RateMultiplier float64
	// Names 按首次出现时间升序，同名快照合并成一段。
	Names []ModelDegradationHistoryGroupNameSpan
}

// ModelDegradationHistoryVisibility 是检测历史的可见性配置（管理端使用）。
//
// 只影响普通用户读取历史时的列表结果；管理员不受影响，仍能看到全量数据。
type ModelDegradationHistoryVisibility struct {
	// HiddenGroupIDs / HiddenHosts 当前被隐藏的分组与上游主机。
	HiddenGroupIDs []int64
	HiddenHosts    []string
	// Hosts 历史里实际出现过的、按主机归桶的上游（含记录数），供管理端挑选。
	Hosts []ModelDegradationHistoryHostStat
	// Groups 历史里实际出现过的分组（含已删除分组）及名称快照时间线。
	Groups []ModelDegradationHistoryGroupStat
}

// ModelDegradationHistoryMaintainer 是每日运维清理任务需要的检测历史清理能力。
// 检测历史是共享池子、且题目明细里存着整份模型输出（单条最多 256KB），
// 不清理会一直涨，所以挂进 OpsCleanupService 的 cron（与模型监控历史同一套路）。
type ModelDegradationHistoryMaintainer interface {
	PruneHistory(ctx context.Context) error
}
