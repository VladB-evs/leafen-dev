package app

import (
	"net"
	"net/url"
	"strings"
)

// The one rule an earlier address is told from the current one by, wherever
// a forward is made, found or ended (server_address_forwarding.go): its name
// and its port, the scheme's default port counted — https://x and
// https://x:443 are one address, https://x:8443 another. An address kept by
// name and changed only in its port forwarded the new one to itself.

// addressKey is an origin as the rule compares it: scheme, name and port, in
// lower case; "" for none.
func addressKey(origin string) string {
	origin = strings.TrimRight(strings.TrimSpace(origin), "/")
	parsed, err := url.Parse(origin)
	if err != nil || parsed.Hostname() == "" {
		return strings.ToLower(origin)
	}
	port := parsed.Port()
	if port == "" {
		port = defaultPortOf(parsed.Scheme)
	}
	return strings.ToLower(parsed.Scheme + "://" + net.JoinHostPort(parsed.Hostname(), port))
}

// sameAddress says whether two origins are one address by the rule.
func sameAddress(one, other string) bool {
	return addressKey(one) == addressKey(other)
}

// addressAtHost says whether a request whose Host is host was made at the
// address: the same name and the same port, a Host with no port being at
// the address scheme's default one, as a client writes it.
func addressAtHost(address, host string) bool {
	parsed, err := url.Parse(strings.TrimRight(strings.TrimSpace(address), "/"))
	if err != nil || parsed.Hostname() == "" {
		return false
	}
	name, port := host, ""
	if splitName, splitPort, err := net.SplitHostPort(host); err == nil {
		name, port = splitName, splitPort
	}
	if port == "" {
		port = defaultPortOf(parsed.Scheme)
	}
	addressPort := parsed.Port()
	if addressPort == "" {
		addressPort = defaultPortOf(parsed.Scheme)
	}
	return strings.EqualFold(strings.Trim(name, "[]"), parsed.Hostname()) && port == addressPort
}

// defaultPortOf is the port an address of the scheme is at when it names none.
func defaultPortOf(scheme string) string {
	if strings.EqualFold(scheme, "http") {
		return "80"
	}
	return "443"
}
