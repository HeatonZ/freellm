package config

import "strings"

// HasChannel reports whether channels contains the given channel name.
func HasChannel(channels []string, target string) bool {
	for _, channel := range channels {
		if strings.EqualFold(strings.TrimSpace(channel), target) {
			return true
		}
	}
	return false
}
