package main

import (
	"testing"

	"github.com/zhuweiyou/freellm/internal/config"
)

func TestProbeTargetsByChannel(t *testing.T) {
	cfg := config.Default()
	both := probeTargets(cfg, []string{config.ChannelOpencode, config.ChannelKilo})
	if len(both) != 2 {
		t.Fatalf("both channels: want 2 targets, got %d (%+v)", len(both), both)
	}
	if both[0].ServerName != "opencode.ai" || both[0].Addr != "opencode.ai:443" {
		t.Errorf("opencode target wrong: %+v", both[0])
	}
	if both[1].ServerName != "ai-gateway.kilo.ai" {
		t.Errorf("kilo target wrong: %+v", both[1])
	}
	kiloOnly := probeTargets(cfg, []string{config.ChannelKilo})
	if len(kiloOnly) != 1 || kiloOnly[0].ServerName != "ai-gateway.kilo.ai" {
		t.Errorf("kilo-only targets wrong: %+v", kiloOnly)
	}
}
