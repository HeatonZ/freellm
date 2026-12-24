package opencode

import (
	"context"
	"net/http"
	"strings"

	"github.com/zhuweiyou/freellm/internal/model"
	api "opencode2api/pkg/ocproxy"
)

// ProbeModel 是 opencode 节点健康主动探测请求的免费模型。
const ProbeModel = "big-pickle"

// NewActiveProbe 返回 opencode 渠道的节点主动健康探测：经被探测节点向匿名上游
// 发一次 ProbeModel 的最小匿名 chat completion。请求直接复用内嵌 opencode2api
// 网关导出的 AnonymousProbeRequest（官方 prompt/tools、匿名层规范的
// session/project 身份、线路路径与请求头），与真实匿名流量同形，不在本仓库
// 手拼。上游回 2xx 才证明这个节点真的能服务 opencode 流量。
func NewActiveProbe(upstream string) model.ActiveProbe {
	base := strings.TrimRight(strings.TrimSpace(upstream), "/")
	return func(ctx context.Context) (*http.Request, error) {
		return api.AnonymousProbeRequest(ctx, base, ProbeModel)
	}
}
