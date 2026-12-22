package service

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func TestAccountBuiltInSystemPrompt(t *testing.T) {
	account := &Account{Extra: map[string]any{
		AccountExtraBuiltInSystemPromptEnabled: true,
		AccountExtraBuiltInSystemPrompt:        "111",
	}}
	for _, tc := range []struct {
		name     string
		protocol SystemPromptProtocol
		body     string
		want     string
	}{
		{"anthropic string", SystemPromptAnthropic,
			`{"system":"222","messages":[{"role":"user","content":"hello"}]}`,
			`{"system":"111\n\n222","messages":[{"role":"user","content":"hello"}]}`},
		{"anthropic blocks and cache metadata", SystemPromptAnthropic,
			`{"system":[{"type":"text","text":"222","cache_control":{"type":"ephemeral"}},{"type":"text","text":"333"}]}`,
			`{"system":[{"type":"text","text":"111\n\n222","cache_control":{"type":"ephemeral"}},{"type":"text","text":"333"}]}`},
		{"anthropic empty", SystemPromptAnthropic, `{"system":" \n "}`, `{"system":"111"}`},
		{"chat developer", SystemPromptChatCompletions,
			`{"messages":[{"role":"developer","content":[{"type":"text","text":"222"}]},{"role":"user","content":"hello"}]}`,
			`{"messages":[{"role":"developer","content":[{"type":"text","text":"111\n\n222"}]},{"role":"user","content":"hello"}]}`},
		{"chat keeps user message", SystemPromptChatCompletions,
			`{"messages":[{"role":"user","content":"hello"}]}`,
			`{"messages":[{"role":"system","content":"111"},{"role":"user","content":"hello"}]}`},
		{"chat null messages", SystemPromptChatCompletions,
			`{"messages":null}`, `{"messages":[{"role":"system","content":"111"}]}`},
		{"responses instructions", SystemPromptResponses,
			`{"instructions":"222","input":"hello"}`, `{"instructions":"111\n\n222","input":"hello"}`},
		{"responses structured instructions", SystemPromptResponses,
			`{"instructions":[{"role":"developer","content":"222"}],"input":"hello"}`,
			`{"instructions":[{"role":"developer","content":"111\n\n222"}],"input":"hello"}`},
		{"responses input developer", SystemPromptResponses,
			`{"input":[{"type":"additional_tools","tools":[]},{"role":"developer","content":"222"},{"role":"user","content":"hello"}]}`,
			`{"input":[{"type":"additional_tools","tools":[]},{"role":"developer","content":"111\n\n222"},{"role":"user","content":"hello"}]}`},
		{"responses with no client instructions", SystemPromptResponses,
			`{"input":"hello"}`, `{"instructions":"111","input":"hello"}`},
		{"responses on chat route", SystemPromptChatCompletions,
			`{"input":"hello","instructions":"222"}`, `{"input":"hello","instructions":"111\n\n222"}`},
		{"gemini uses existing spelling", SystemPromptGemini,
			`{"system_instruction":{"parts":[{"text":"222"}]}}`,
			`{"system_instruction":{"parts":[{"text":"111\n\n222"}]}}`},
		{"gemini creates native parts", SystemPromptGemini, `{"contents":[]}`,
			`{"contents":[],"systemInstruction":{"parts":[{"text":"111"}]}}`},
		{"gemini keeps explicit cache request valid", SystemPromptGemini,
			`{"cachedContent":"cachedContents/session","contents":[]}`,
			`{"cachedContent":"cachedContents/session","contents":[]}`},
		{"gemini interactions", SystemPromptGeminiInteractions,
			`{"system_instruction":"222","input":"hello"}`,
			`{"system_instruction":"111\n\n222","input":"hello"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := []byte(tc.body)
			require.JSONEq(t, tc.want, string(account.ApplyBuiltInSystemPrompt(body, tc.protocol)))
			require.Equal(t, tc.body, string(body))
		})
	}
}

func TestAccountBuiltInSystemPromptFailover(t *testing.T) {
	body := []byte(`{"instructions":"client","input":"hello"}`)
	account := func(enabled bool, prompt string) *Account {
		return &Account{Extra: map[string]any{
			AccountExtraBuiltInSystemPromptEnabled: enabled,
			AccountExtraBuiltInSystemPrompt:        prompt,
		}}
	}
	for _, inactive := range []*Account{{}, account(false, "disabled"), account(true, " \n ")} {
		require.Equal(t, body, inactive.ApplyBuiltInSystemPrompt(body, SystemPromptResponses))
	}
	first := account(true, "first").ApplyBuiltInSystemPrompt(body, SystemPromptResponses)
	second := account(true, "second").ApplyBuiltInSystemPrompt(body, SystemPromptResponses)
	require.Equal(t, "first\n\nclient", gjson.GetBytes(first, "instructions").Str)
	require.Equal(t, "second\n\nclient", gjson.GetBytes(second, "instructions").Str)
	require.Equal(t, "client", gjson.GetBytes(body, "instructions").Str)
}

func TestAccountBuiltInSystemPromptOpenAIForward(t *testing.T) {
	for _, passthrough := range []bool{false, true} {
		account := instructionsEchoOAuthAccount(passthrough)
		if account.Extra == nil {
			account.Extra = make(map[string]any)
		}
		account.Extra[AccountExtraBuiltInSystemPromptEnabled] = true
		account.Extra[AccountExtraBuiltInSystemPrompt] = "111"
		upstream := instructionsEchoUpstream(`"111\n\n222"`)
		result, response, err := instructionsEchoForward(t, account, upstream,
			`{"model":"gpt-5.3-codex","stream":true,"instructions":"222","input":"hello"}`)
		require.NoError(t, err)
		require.NotNil(t, result)
		require.Equal(t, "111\n\n222", gjson.GetBytes(upstream.lastBody, "instructions").Str)
		require.Equal(t, "222", sseResponseInstructions(t, response.Body.String(), "response.completed").Str)
	}
}

func TestAccountBuiltInSystemPromptWSEcho(t *testing.T) {
	account := &Account{Extra: map[string]any{
		AccountExtraBuiltInSystemPromptEnabled: true,
		AccountExtraBuiltInSystemPrompt:        "111",
	}}
	event := []byte(`{"response":{"instructions":"111\n\n222"},"type":"response.completed"}`)
	require.JSONEq(t, `{"response":{"instructions":"222"},"type":"response.completed"}`,
		string(account.restoreBuiltInSystemPromptWSEcho(event)))
}
