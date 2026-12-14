package kilo

import "encoding/json"

// buildPayload shapes an incoming OpenAI request into the form the Kilo gateway
// accepts: override model, drop local-only fields, add stream_options, and clean
// each message (reasoning_content -> reasoning, tool-call args to strings).
func buildPayload(payload map[string]any, model string) map[string]any {
	root := payload
	root["model"] = model
	delete(root, "api_key")
	delete(root, "apiKey")
	delete(root, "metadata")

	if stream, _ := root["stream"].(bool); stream {
		if _, ok := root["stream_options"]; !ok {
			root["stream_options"] = map[string]any{"include_usage": true}
		}
	}
	if messages, ok := root["messages"].([]any); ok {
		cleanMessages(messages)
	}
	return root
}

func cleanMessages(messages []any) {
	for _, raw := range messages {
		message, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		if reasoningContent, ok := message["reasoning_content"].(string); ok {
			if _, has := message["reasoning"]; !has && reasoningContent != "" {
				message["reasoning"] = reasoningContent
			}
		}
		delete(message, "reasoning_content")

		if content, has := message["content"]; !has || content == nil {
			if _, hasCalls := message["tool_calls"]; !hasCalls {
				message["content"] = ""
			}
		}

		if calls, ok := message["tool_calls"].([]any); ok {
			for _, rawCall := range calls {
				call, ok := rawCall.(map[string]any)
				if !ok {
					continue
				}
				fn, ok := call["function"].(map[string]any)
				if !ok {
					continue
				}
				if args, ok := fn["arguments"].(map[string]any); ok {
					if encoded, err := json.Marshal(args); err == nil {
						fn["arguments"] = string(encoded)
					}
				}
			}
		}
	}
}
