package kilo

import (
	"encoding/json"
	"strconv"
	"strings"
)

// upstreamErrorBody translates an upstream non-2xx body into an OpenAI-style error.
func upstreamErrorBody(status int, body string) map[string]any {
	message, code := parseUpstream(body)
	if message == "" {
		message = "Upstream returned " + httpStatusText(status)
	}
	return map[string]any{
		"error": map[string]any{
			"message": message,
			"type":    errorType(status),
			"code":    normalizeCode(status, code),
		},
	}
}

func parseUpstream(body string) (string, string) {
	var value map[string]any
	if err := json.Unmarshal([]byte(body), &value); err != nil {
		return strings.TrimSpace(body), ""
	}
	var message, code string
	if errObj, ok := value["error"].(map[string]any); ok {
		if m, ok := errObj["message"].(string); ok {
			message = m
		}
		switch c := errObj["code"].(type) {
		case string:
			code = c
		case float64:
			code = strconv.FormatInt(int64(c), 10)
		}
		if code == "" {
			if t, ok := errObj["type"].(string); ok {
				code = t
			}
		}
	}
	if message == "" {
		if m, ok := value["message"].(string); ok {
			message = m
		}
	}
	if code == "" {
		if t, ok := value["error_type"].(string); ok {
			code = t
		}
	}
	return message, code
}

func errorType(status int) string {
	switch {
	case status == 429:
		return "rate_limit_error"
	case status >= 401 && status <= 403:
		return "authentication_error"
	case status >= 400 && status <= 499:
		return "invalid_request_error"
	default:
		return "upstream_error"
	}
}

func normalizeCode(status int, upstream string) string {
	switch strings.ToLower(upstream) {
	case "paid_model_auth_required", "authentication_required", "invalid_token":
		return "upstream_auth_error"
	case "":
		switch {
		case status == 429:
			return "rate_limit_exceeded"
		case status >= 401 && status <= 403:
			return "upstream_auth_error"
		case status == 404:
			return "model_not_found"
		case status >= 400 && status <= 499:
			return "upstream_invalid_request"
		default:
			return "upstream_error"
		}
	default:
		return upstream
	}
}

func httpStatusText(status int) string {
	switch status {
	case 400:
		return "400 Bad Request"
	case 401:
		return "401 Unauthorized"
	case 402:
		return "402 Payment Required"
	case 403:
		return "403 Forbidden"
	case 404:
		return "404 Not Found"
	case 408:
		return "408 Request Timeout"
	case 429:
		return "429 Too Many Requests"
	case 500:
		return "500 Internal Server Error"
	case 502:
		return "502 Bad Gateway"
	case 503:
		return "503 Service Unavailable"
	case 504:
		return "504 Gateway Timeout"
	default:
		return "Upstream error"
	}
}

func fallback(value, def string) string {
	if value == "" {
		return def
	}
	return value
}
