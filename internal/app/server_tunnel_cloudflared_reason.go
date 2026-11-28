package app

import (
	"regexp"
	"strings"
)

// Why cloudflared stopped, for the tunnel's "자세히" (server_tunnel_failure.go):
// the last line of its output that says what went wrong. cloudflared logs
// "<time> <LEVEL> <message> key=value…", and a command that ends before it
// connects writes its reason as one plain line of its own — "failed to
// request quick Tunnel: … no such host" when the quick tunnel's request
// can't go out, "Provided Tunnel token is not valid." for a token that isn't
// one, then a pointer to its help. So the reason is the last line logged as
// an error (ERR, FTL) or carrying error=, or the last plain line, leaving
// out what only goes with one: an error's indented hints (the steps it logs
// under a failed lookup), a framed notice, indented help text, and the
// pointer to --help; information and warnings are not reasons. What
// it holds of the token, of key=value secrets, and of paths on this computer
// is taken out, and it is kept to one short line. A tunnel that didn't start
// because the server's outside connections are off says so apart, with its
// own kind (tunnelFailureOutwardOff), and never reaches cloudflared.

const cloudflaredReasonMostRunes = 300

var (
	cloudflaredLogLine    = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T\S+\s+(DBG|INF|WRN|ERR|FTL) (\s*)(.*)$`)
	cloudflaredSecretPair = regexp.MustCompile(`(?i)\b(token|secret|password|credentials?|key)=("[^"]*"|\S+)`)
	cloudflaredUnixPath   = regexp.MustCompile(`(^|[\s"'=(\[])/[^\s"')\]]+`)
	cloudflaredWindowPath = regexp.MustCompile(`(^|[\s"'=(\[])[A-Za-z]:\\[^\s"')\]]*`)
)

// cloudflaredStopReason is the reason a line of cloudflared's output gives,
// cleaned, or "" for a line that gives none. secrets are values the server
// handed cloudflared (its token), never to be shown.
func cloudflaredStopReason(line string, secrets ...string) string {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" {
		return ""
	}
	message := trimmed
	if match := cloudflaredLogLine.FindStringSubmatch(trimmed); match != nil {
		message = strings.TrimSpace(match[3])
		if match[2] != "" || match[1] != "ERR" && match[1] != "FTL" && !strings.Contains(message, "error=") {
			return ""
		}
	} else if line[0] == ' ' || line[0] == '\t' || strings.HasPrefix(trimmed, "+") || strings.HasPrefix(trimmed, "|") ||
		strings.Contains(trimmed, "--help") {
		return ""
	}
	for _, secret := range secrets {
		if secret = strings.TrimSpace(secret); len(secret) >= 8 {
			message = strings.ReplaceAll(message, secret, "…")
		}
	}
	message = cloudflaredSecretPair.ReplaceAllString(message, "$1=…")
	message = cloudflaredUnixPath.ReplaceAllString(message, "$1…")
	message = cloudflaredWindowPath.ReplaceAllString(message, "$1…")
	if runes := []rune(message); len(runes) > cloudflaredReasonMostRunes {
		message = string(runes[:cloudflaredReasonMostRunes-1]) + "…"
	}
	return message
}
