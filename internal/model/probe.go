package model

import (
	"context"
	"net/http"
)

// ProbeTarget 是一个节点要被判定为「对某个已启用渠道健康」必须能连到的上游端点。
type ProbeTarget struct {
	Addr       string // host:port
	ServerName string // TLS SNI
	Insecure   bool

	// Active 不为 nil 时，会在 TLS 可达性检查通过后经该节点发一次真实推理请求；
	// 只有上游对该请求返回 2xx 才算健康：隧道能通但上游不肯服务（限流、封禁、
	// 上游故障）的节点会被判成不健康。为 nil 时只做 TLS 探测。
	Active ActiveProbe
}

// ActiveProbe 为节点健康探测的主动部分生成一个新的 HTTP 请求。每个被探测的
// 节点都会调用一次，所以每次都要现做请求头和请求体。
type ActiveProbe func(ctx context.Context) (*http.Request, error)
