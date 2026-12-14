package model

// Channel names identify the upstream APIs a subscription can be proxied to.
// They live in the shared model package so channel implementations and the
// gateway agree on the same constants without importing the config package.
const (
	// ChannelOpencode proxies the opencode.ai gateway through opencode2api.
	ChannelOpencode = "opencode"
	// ChannelKilo proxies the Kilo AI Gateway (OpenAI-compatible, anonymous tier).
	ChannelKilo = "kilo"
)
