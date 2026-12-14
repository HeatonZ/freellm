// Package model is the shared domain vocabulary of freellm: the channel-neutral
// model catalog DTO (ModelInfo), the node/proxy contracts (Dialer, NodeInfo),
// channel name constants, probe targets and the selection strategy. It holds
// plain data and tiny helpers only and imports no other internal package, so
// every layer may depend on it.
package model
