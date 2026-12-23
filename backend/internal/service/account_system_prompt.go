package service

import (
	"encoding/json"
	"strconv"
	"strings"

	"github.com/tidwall/gjson"
)

const (
	AccountExtraBuiltInSystemPromptEnabled = "built_in_system_prompt_enabled"
	AccountExtraBuiltInSystemPrompt        = "built_in_system_prompt"
)

type SystemPromptProtocol uint8

const (
	SystemPromptAnthropic SystemPromptProtocol = iota
	SystemPromptChatCompletions
	SystemPromptResponses
	SystemPromptGemini
	SystemPromptGeminiInteractions
)

// ApplyBuiltInSystemPrompt derives an outbound request from the original request
// for the selected account. It never mutates the input or the stored account.
func (a *Account) ApplyBuiltInSystemPrompt(body []byte, protocol SystemPromptProtocol) []byte {
	prompt := a.builtInSystemPrompt()
	if prompt == "" {
		return body
	}

	switch protocol {
	case SystemPromptAnthropic:
		return prependSystemPromptContent(body, "system", "text", prompt)
	case SystemPromptChatCompletions:
		if !gjson.GetBytes(body, "messages").Exists() && gjson.GetBytes(body, "input").Exists() {
			return prependResponsesSystemPrompt(body, prompt)
		}
		if first := gjson.GetBytes(body, "messages.0"); isSystemPromptMessage(first) {
			return prependSystemPromptContent(body, "messages.0.content", "text", prompt)
		}
		message := map[string]any{"role": "system", "content": prompt}
		return prependSystemPromptItem(body, "messages", message)
	case SystemPromptResponses:
		return prependResponsesSystemPrompt(body, prompt)
	case SystemPromptGemini:
		// Gemini stores systemInstruction in explicit cached content. It rejects a
		// second systemInstruction on a request bound to that content.
		if gjson.GetBytes(body, "cachedContent").String() != "" || gjson.GetBytes(body, "cached_content").String() != "" {
			return body
		}
		path := "systemInstruction.parts"
		if !gjson.GetBytes(body, "systemInstruction").Exists() && gjson.GetBytes(body, "system_instruction").Exists() {
			path = "system_instruction.parts"
		}
		return prependSystemPromptContent(body, path, "", prompt)
	case SystemPromptGeminiInteractions:
		return prependSystemPromptContent(body, "system_instruction", "", prompt)
	default:
		return body
	}
}

func (a *Account) builtInSystemPrompt() string {
	if a == nil || a.Extra[AccountExtraBuiltInSystemPromptEnabled] != true {
		return ""
	}
	prompt, _ := a.Extra[AccountExtraBuiltInSystemPrompt].(string)
	if strings.TrimSpace(prompt) == "" {
		return ""
	}
	return prompt
}

func prependResponsesSystemPrompt(body []byte, prompt string) []byte {
	instructions := gjson.GetBytes(body, "instructions")
	if instructions.IsArray() {
		if isSystemPromptMessage(instructions.Get("0")) {
			return prependSystemPromptContent(body, "instructions.0.content", "input_text", prompt)
		}
		if instructions.Get("0").Exists() {
			return prependSystemPromptItem(body, "instructions", map[string]any{
				"type": "message", "role": "developer", "content": prompt,
			})
		}
		return setSystemPromptText(body, "instructions", prompt, "")
	}
	if strings.TrimSpace(instructions.String()) == "" {
		var contentPath string
		gjson.GetBytes(body, "input").ForEach(func(index, item gjson.Result) bool {
			switch item.Get("type").String() {
			case "additional_tools", responsesConfigurationUpdate:
				return true
			}
			if isSystemPromptMessage(item) {
				contentPath = "input." + strconv.FormatInt(index.Int(), 10) + ".content"
			}
			return false
		})
		if contentPath != "" {
			return prependSystemPromptContent(body, contentPath, "input_text", prompt)
		}
	}
	return prependSystemPromptContent(body, "instructions", "", prompt)
}

func isSystemPromptMessage(item gjson.Result) bool {
	role := item.Get("role").String()
	return role == "system" || role == "developer"
}

func prependSystemPromptContent(body []byte, path, blockType, prompt string) []byte {
	original := gjson.GetBytes(body, path)
	if original.IsArray() {
		if text := original.Get("0.text"); text.Type == gjson.String {
			return setSystemPromptText(body, path+".0.text", prompt, text.Str)
		}
		block := map[string]any{"text": prompt}
		if blockType != "" {
			block["type"] = blockType
		}
		if original.Get("0").Exists() {
			block["text"] = prompt + "\n\n"
		}
		return prependSystemPromptItem(body, path, block)
	}
	if original.Type == gjson.String {
		return setSystemPromptText(body, path, prompt, original.Str)
	}
	if original.Type != gjson.Null {
		return body
	}
	// Gemini generateContent takes a list of parts even when none was supplied.
	if path == "systemInstruction.parts" || path == "system_instruction.parts" {
		return prependSystemPromptItem(body, path, map[string]any{"text": prompt})
	}
	return setSystemPromptText(body, path, prompt, "")
}

func setSystemPromptText(body []byte, path, prompt, original string) []byte {
	if strings.TrimSpace(original) != "" {
		// The separator is additional formatting; both prompt strings keep
		// their own line breaks, indentation, and paragraph spacing.
		prompt += "\n\n" + original
	}
	next, _ := setJSONValueBytes(body, path, prompt)
	return next
}

func prependSystemPromptItem(body []byte, path string, item map[string]any) []byte {
	array := gjson.GetBytes(body, path)
	if !array.IsArray() && array.Type != gjson.Null {
		return body
	}
	rawItem, err := json.Marshal(item)
	if err != nil {
		return body
	}
	items := [][]byte{rawItem}
	if array.IsArray() {
		array.ForEach(func(_, value gjson.Result) bool {
			items = append(items, []byte(value.Raw))
			return true
		})
	}
	next, _ := setJSONRawBytes(body, path, buildJSONArrayRaw(items))
	return next
}

// Responses events can echo the system instructions even when the client left
// the field empty. Remove the account prefix from that protocol metadata.
func (a *Account) restoreBuiltInSystemPromptWSEcho(body []byte) []byte {
	prompt := a.builtInSystemPrompt()
	if prompt == "" {
		return body
	}
	const path = "response.instructions"
	echo := gjson.GetBytes(body, path).String()
	if echo == prompt {
		return restoreOpenAIResponsesInstructionsAtPath(body, path, "null")
	}
	if original, ok := strings.CutPrefix(echo, prompt+"\n\n"); ok {
		next, _ := setJSONValueBytes(body, path, original)
		return next
	}
	return body
}
