package model

// ProbeTarget is one upstream endpoint a node must reach to be considered
// healthy for an enabled channel.
type ProbeTarget struct {
	Addr       string // host:port
	ServerName string // TLS SNI
	Insecure   bool
}
