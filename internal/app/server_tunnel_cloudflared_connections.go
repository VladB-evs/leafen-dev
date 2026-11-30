package app

import (
	"regexp"
	"strings"
)

// cloudflared holds several connections to Cloudflare's edge and gets each
// one back by itself when it drops; the address answers while one of them
// is registered. Its output says each connection's turns by its connIndex:
// "Registered tunnel connection" when one is up, and "Unregistered tunnel
// connection", "Serve tunnel error", "Connection terminated" or "Retrying
// connection in …" when one went down (server_tunnel_cloudflared.go says
// the way open, or dropped, as they go).

var (
	cloudflaredConnectionIndex = regexp.MustCompile(`\bconnIndex=(\d+)`)
	cloudflaredConnectionDown  = []string{"Unregistered tunnel connection", "Serve tunnel error", "Connection terminated", "Retrying connection in"}
)

const cloudflaredConnectionUp = "Registered tunnel connection"

// cloudflaredConnections are the connections cloudflared said up, by index.
type cloudflaredConnections map[string]bool

// read takes a line of cloudflared's output and says whether the address
// answering changed with it.
func (connections cloudflaredConnections) read(line string) bool {
	index := ""
	if match := cloudflaredConnectionIndex.FindStringSubmatch(line); match != nil {
		index = match[1]
	}
	before := connections.open()
	switch {
	case containsAnyOf(line, cloudflaredConnectionDown):
		delete(connections, index)
	case strings.Contains(line, cloudflaredConnectionUp):
		connections[index] = true
	default:
		return false
	}
	return before != connections.open()
}

// open says whether one connection is up, so the address answers.
func (connections cloudflaredConnections) open() bool {
	return len(connections) > 0
}

func containsAnyOf(line string, words []string) bool {
	for _, word := range words {
		if strings.Contains(line, word) {
			return true
		}
	}
	return false
}
