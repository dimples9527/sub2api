//go:build unit

package service

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

// Anthropic 各代模型的 max_tokens 上限不一致，默认档必须按模型区分：
// 老 haiku / claude-2 / claude-3 保守用 8192，新一代 opus / sonnet 放开到 32000。
func TestModelDegradationDefaultMaxOutputTokensForMessages(t *testing.T) {
	cases := []struct {
		model string
		want  int
	}{
		{"claude-opus-5-5", 32000},
		{"claude-sonnet-4-5", 32000},
		{"claude-3-5-sonnet-20241022", modelDegradationAnthropicMaxTokensLegacy},
		{"claude-3-opus-20240229", modelDegradationAnthropicMaxTokensLegacy},
		{"claude-2.1", modelDegradationAnthropicMaxTokensLegacy},
		{"claude-instant-1.2", modelDegradationAnthropicMaxTokensLegacy},
		{"claude-haiku-4-5", modelDegradationAnthropicMaxTokensLegacy},
		// 中转自己起的别名：认不出就按新一代处理，真撞上老模型时上游会明确回 400。
		{"cc-max", modelDegradationAnthropicMaxTokensModern},
	}

	for _, tc := range cases {
		require.Equal(t, tc.want, modelDegradationDefaultMaxOutputTokens(ModelDegradationProtocolMessages, tc.model), tc.model)
	}
}

// chat / responses 不按模型分档，沿用统一默认值。
func TestModelDegradationDefaultMaxOutputTokensForOpenAIProtocols(t *testing.T) {
	for _, protocol := range []string{
		ModelDegradationProtocolChatCompletions,
		ModelDegradationProtocolResponses,
	} {
		require.Equal(t, modelDegradationMaxOutputTokens, modelDegradationDefaultMaxOutputTokens(protocol, "gpt-5"), protocol)
	}
}

// 0 表示不指定；其余取值必须落在可调范围内，越界要在建 run 之前就被拒绝。
func TestNormalizeModelDegradationMaxOutputTokens(t *testing.T) {
	got, err := normalizeModelDegradationMaxOutputTokens(0)
	require.NoError(t, err)
	require.Zero(t, got)

	for _, value := range []int{modelDegradationMaxOutputTokensMin, 32000, modelDegradationMaxOutputTokensMax} {
		got, err := normalizeModelDegradationMaxOutputTokens(value)
		require.NoError(t, err, value)
		require.Equal(t, value, got)
	}

	for _, value := range []int{modelDegradationMaxOutputTokensMin - 1, modelDegradationMaxOutputTokensMax + 1} {
		_, err := normalizeModelDegradationMaxOutputTokens(value)
		require.Error(t, err, value)
	}
}

// 构建请求时三种协议各用自己的字段名，但都要带上解析后的上限。
func TestBuildModelDegradationUpstreamRequestUsesOutputCap(t *testing.T) {
	t.Run("messages 未指定时按模型取默认档", func(t *testing.T) {
		req, err := buildModelDegradationUpstreamRequest(ModelDegradationInput{
			Protocol: ModelDegradationProtocolMessages,
			ModelID:  "claude-opus-5-5",
			APIKey:   "k",
		}, "hi")
		require.NoError(t, err)
		require.EqualValues(t, modelDegradationAnthropicMaxTokensModern, payloadInt(t, req.Body, "max_tokens"))
	})

	t.Run("messages 显式指定时以入参为准", func(t *testing.T) {
		req, err := buildModelDegradationUpstreamRequest(ModelDegradationInput{
			Protocol:        ModelDegradationProtocolMessages,
			ModelID:         "claude-haiku-4-5",
			APIKey:          "k",
			MaxOutputTokens: 64000,
		}, "hi")
		require.NoError(t, err)
		require.EqualValues(t, 64000, payloadInt(t, req.Body, "max_tokens"))
	})

	t.Run("responses 用 max_output_tokens", func(t *testing.T) {
		req, err := buildModelDegradationUpstreamRequest(ModelDegradationInput{
			Protocol:        ModelDegradationProtocolResponses,
			ModelID:         "gpt-5",
			APIKey:          "k",
			MaxOutputTokens: 40000,
		}, "hi")
		require.NoError(t, err)
		require.EqualValues(t, 40000, payloadInt(t, req.Body, "max_output_tokens"))
	})

	t.Run("chat_completions 用 max_completion_tokens", func(t *testing.T) {
		req, err := buildModelDegradationUpstreamRequest(ModelDegradationInput{
			Protocol:        ModelDegradationProtocolChatCompletions,
			ModelID:         "gpt-5",
			APIKey:          "k",
			MaxOutputTokens: 40000,
		}, "hi")
		require.NoError(t, err)
		require.EqualValues(t, 40000, payloadInt(t, req.Body, "max_completion_tokens"))
	})
}

func payloadInt(t *testing.T, body []byte, key string) int {
	t.Helper()
	var decoded map[string]any
	require.NoError(t, json.Unmarshal(body, &decoded))
	value, ok := decoded[key].(float64)
	require.True(t, ok, "payload 缺少 %s：%s", key, string(body))
	return int(value)
}
