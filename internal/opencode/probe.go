package opencode

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"

	"github.com/zhuweiyou/freellm/internal/model"
	"github.com/zhuweiyou/freellm/internal/randid"
)

const (
	// ProbeModel 是 opencode 节点健康主动探测请求的免费模型。
	ProbeModel = "big-pickle"
	// probeAnonymousKey 是匿名免费层共用的无密钥凭据（字面量 "public"）。
	probeAnonymousKey = "public"
	// probeUserAgent 照抄内嵌 opencode2api 网关在 /inference 线路上发出的
	// OpenCode 2.x CLI User-Agent；子模块的 httpx.V2UserAgent 变动时要跟着改
	// （thirdparty/opencode2api）。
	probeUserAgent = "opencode/latest/2.1.1/cli"
	// probePrompt / probeMaxTokens 让这次推理探测尽量小：一条很短的 user 消息，
	// 配一个很小的补全上限。
	probePrompt    = "Reply with OK."
	probeMaxTokens = 64
)

// NewActiveProbe 返回 opencode 渠道的节点主动健康探测：经被探测节点向匿名上游
// 发一次 ProbeModel 的最小 chat completion。上游回 2xx 才证明这个节点真的能服务
// opencode 流量；只做 TLS 可达性检查时不会发这个请求。
func NewActiveProbe(upstream string) model.ActiveProbe {
	base := strings.TrimRight(strings.TrimSpace(upstream), "/")
	endpoint := base + probePath(base)
	return func(ctx context.Context) (*http.Request, error) {
		payload, err := json.Marshal(map[string]any{
			"model":          ProbeModel,
			"messages":       []map[string]string{{"role": "user", "content": probePrompt}},
			"stream":         true,
			"stream_options": map[string]bool{"include_usage": true},
			"max_tokens":     probeMaxTokens,
		})
		if err != nil {
			return nil, err
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
		if err != nil {
			return nil, err
		}
		session := randid.UUIDv4()
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+probeAnonymousKey)
		req.Header.Set("User-Agent", probeUserAgent)
		req.Header.Set("x-opencode-client", "cli")
		req.Header.Set("x-session-affinity", session)
		req.Header.Set("X-Session-Id", session)
		req.Header.Set("x-opencode-session", session)
		req.Header.Set("x-opencode-session-id", session)
		// 裸的 40 位十六进制 project id：v2 网关会拒绝规范的 prj_* 前缀 id。
		req.Header.Set("x-opencode-project", randid.RandomHex(20))
		return req, nil
	}
}

// probePath 照抄 v2 线路的路由：base 的 path 以 /inference 结尾时按 provider
// 家族分组（/openai/v1/...），其他 base（镜像、测试）走扁平的协议路径。
func probePath(base string) string {
	parsed, err := url.Parse(base)
	if err == nil && strings.HasSuffix(strings.TrimRight(parsed.Path, "/"), "/inference") {
		return "/openai/v1/chat/completions"
	}
	return "/v1/chat/completions"
}
