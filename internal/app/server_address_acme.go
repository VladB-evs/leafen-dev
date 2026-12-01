package app

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"github.com/caddyserver/certmagic"
	"go.uber.org/zap"

	"leafen.org/leafen/internal/netproxy"
)

// Leafen gets and renews the certificate of the administrator's own address
// itself, when they choose that: only the address is given, and the server
// asks an ACME certificate authority — Let's Encrypt — for its certificate,
// renews it before it ends and serves HTTPS on the address's port with it
// (server_address_tls.go). The authority checks the name with the TLS-ALPN-01
// challenge on that same port, so outside port 443 reaching it is all that is
// needed — never port 80. The name's DNS record and the router's forwarding
// stay the person's, or their agent's: Leafen changes neither and opens no
// router port. The certificates and the account key are kept in the data
// folder (a container's volume), so an update or a new image keeps them, and
// a server started after its certificate's renewal time renews it at once.
// The work is certmagic's, Caddy's own.
//
// LEAFEN_ACME_DIRECTORY names another authority's directory — a company's
// own ACME CA, or a test one — and LEAFEN_ACME_ROOTS a PEM file of the roots
// that authority's own HTTPS is trusted by.

const (
	// addressAutomaticFile in an address's folder (addressTLSDir) says the
	// server gets its certificate itself, and on which port it serves it.
	addressAutomaticFile = "automatic.json"
	// addressACMEFolder keeps what certmagic keeps: the account and the
	// certificates it got.
	addressACMEFolder = "address-acme"
	acmeDirectoryEnv  = "LEAFEN_ACME_DIRECTORY"
	acmeRootsEnv      = "LEAFEN_ACME_ROOTS"
	// acmeIssuerName names the authority in what the screen and agents are told.
	acmeIssuerName = "Let's Encrypt"
)

// addressAutomatic is what an address got its certificate by, kept beside it.
type addressAutomatic struct {
	// Port is the port the server takes HTTPS on; 0 is the server's own
	// port (server_shared_port.go).
	Port int `json:"port"`
}

// serverOwnPortNumber is the port the server itself listens on, once it serves.
var serverOwnPortNumber atomic.Int64

// serverOwnPort is the server's own port; before it serves (a command of
// the command line, which leaves serving to the running server), the port
// a container's server is started on.
func serverOwnPort() int {
	if port := serverOwnPortNumber.Load(); port > 0 {
		return int(port)
	}
	return 8090
}

// addressAutomaticPort is the port an address whose certificate the server
// gets itself is served on, and whether it is one.
func addressAutomaticPort(app core.App, address string) (int, bool) {
	data, err := os.ReadFile(filepath.Join(addressTLSDir(app, address), addressAutomaticFile))
	if err != nil {
		return 0, false
	}
	kept := addressAutomatic{}
	if json.Unmarshal(data, &kept) != nil || kept.Port < 0 || kept.Port > 65535 {
		return 0, false
	}
	if kept.Port == 0 {
		return serverOwnPort(), true
	}
	return kept.Port, true
}

// defaultAutomaticPort is the port an address whose certificate the server
// gets itself is served on unless another is given: in a container the
// server's own port, the one its host publishes (0); elsewhere 443.
func defaultAutomaticPort() int {
	if runningInContainer() {
		return 0
	}
	return 443
}

// addressForwardPort is the port of this computer outside port 443 is sent
// to for an address served here on a port — in a container, the port its
// host publishes the server's own port on.
func addressForwardPort(port int) int {
	if runningInContainer() && (port == 0 || port == serverOwnPort()) {
		if published := publishedPort(); published > 0 {
			return published
		}
		return serverOwnPort()
	}
	if port == 0 {
		return serverOwnPort()
	}
	return port
}

// publishedPort is the host's port a container's own port is published on
// (LEAFEN_PUBLISHED_PORT, which compose.yaml passes in), 0 when not given.
func publishedPort() int {
	published := strings.TrimSpace(os.Getenv(publishedPortEnvironment))
	if _, port, err := net.SplitHostPort(published); err == nil {
		published = port
	}
	port, _ := strconv.Atoi(published)
	return port
}

// acmeManager gets and renews the certificates of the addresses one
// listener serves, telling how it goes.
type acmeManager struct {
	cache  *certmagic.Cache
	config *certmagic.Config
	names  []string
	live   atomic.Bool
}

// acmeEvents is what a manager tells as it goes: a certificate kept from
// before taken up (loading runs in the background too), and one being got,
// got, or not got, for a name.
type acmeEvents struct {
	cached    func(names []string)
	obtaining func(name string)
	obtained  func(name string)
	failed    func(name string, renewal bool, err error)
}

func newACMEManager(app core.App, names []string, port int, events acmeEvents) (*acmeManager, error) {
	issuer := certmagic.ACMEIssuer{CA: certmagic.LetsEncryptProductionCA, Agreed: true, DisableHTTPChallenge: true,
		// The challenge comes to the port the server already serves HTTPS
		// on, which certmagic then never listens on itself.
		AltTLSALPNPort: port,
		// Every request to the authority passes the server's outside connections switch (outward_connections.go).
		HTTPProxy: netproxy.ForRequest,
		Logger:    acmeLogger(app),
	}
	if directory := strings.TrimSpace(os.Getenv(acmeDirectoryEnv)); directory != "" {
		issuer.CA, issuer.TestCA = directory, directory
	}
	if path := strings.TrimSpace(os.Getenv(acmeRootsEnv)); path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("the ACME authority's roots (%s) couldn't be read: %w", acmeRootsEnv, err)
		}
		roots := x509.NewCertPool()
		if !roots.AppendCertsFromPEM(data) {
			return nil, fmt.Errorf("the ACME authority's roots (%s) hold no certificate", acmeRootsEnv)
		}
		issuer.TrustedRoots = roots
	}
	manager := &acmeManager{names: names}
	manager.live.Store(true)
	var config *certmagic.Config
	manager.cache = certmagic.NewCache(certmagic.CacheOptions{
		GetConfigForCert: func(certmagic.Certificate) (*certmagic.Config, error) { return config, nil },
		Logger:           acmeLogger(app),
	})
	config = certmagic.New(manager.cache, certmagic.Config{
		Storage:           &certmagic.FileStorage{Path: filepath.Join(app.DataDir(), addressACMEFolder)},
		DefaultServerName: names[0],
		OCSP:              certmagic.OCSPConfig{HTTPProxy: netproxy.ForRequest},
		Logger:            acmeLogger(app),
		OnEvent: func(_ context.Context, event string, data map[string]any) error {
			if !manager.live.Load() {
				return nil
			}
			name, _ := data["identifier"].(string)
			switch event {
			case "cached_managed_cert":
				names, _ := data["sans"].([]string)
				if events.cached != nil {
					events.cached(names)
				}
			case "cert_obtaining":
				if events.obtaining != nil {
					events.obtaining(name)
				}
			case "cert_obtained":
				if events.obtained != nil {
					events.obtained(name)
				}
			case "cert_failed":
				renewal, _ := data["renewal"].(bool)
				err, _ := data["error"].(error)
				if err == nil {
					err = errors.New("the certificate couldn't be got")
				}
				if events.failed != nil {
					events.failed(name, renewal, err)
				}
			}
			return nil
		},
	})
	acmeIssuer := certmagic.NewACMEIssuer(config, issuer)
	config.Issuers = []certmagic.Issuer{acmeIssuer}
	manager.config = config
	return manager, nil
}

// ready says whether a certificate still valid is there for the name.
func (manager *acmeManager) ready(name string) bool {
	for _, certificate := range manager.cache.AllMatchingCertificates(strings.ToLower(name)) {
		if !certificate.Expired() {
			return true
		}
	}
	return false
}

func (manager *acmeManager) getCertificate(hello *tls.ClientHelloInfo) (*tls.Certificate, error) {
	return manager.config.GetCertificate(hello)
}

func (manager *acmeManager) stop() {
	manager.live.Store(false)
	manager.cache.Stop()
}

// acmeChallengeHello is the authority checking the name (RFC 8737).
func acmeChallengeHello(hello *tls.ClientHelloInfo) bool {
	return len(hello.SupportedProtos) == 1 && hello.SupportedProtos[0] == "acme-tls/1"
}

// tidyAutomaticCertificates lets the certificates the server got go for the
// names it no longer serves or forwards.
func tidyAutomaticCertificates(app core.App, keep map[string]bool) {
	issuers, err := os.ReadDir(filepath.Join(app.DataDir(), addressACMEFolder, "certificates"))
	if err != nil {
		return
	}
	for _, issuer := range issuers {
		dir := filepath.Join(app.DataDir(), addressACMEFolder, "certificates", issuer.Name())
		names, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, name := range names {
			if name.IsDir() && !keep[strings.ToLower(name.Name())] {
				_ = os.RemoveAll(filepath.Join(dir, name.Name()))
			}
		}
	}
}

// acmeLogger writes certmagic's warnings and errors to the server's log.
func acmeLogger(app core.App) *zap.Logger {
	if app == nil {
		return zap.NewNop()
	}
	return zap.New(&acmeLogCore{app: app})
}

// acmeRetryNote is when the authority is asked again, as an agent is told.
const acmeRetryNote = "Leafen asks again by itself, a minute later at first and less often after; applying the address again asks at once."

// acmeFailureText is what a failure to get a certificate says.
func acmeFailureText(name string, err error, port int) string {
	return fmt.Sprintf("%s didn't give %s a certificate: %v. Check that the name's DNS record points at this server's public "+
		"address and that outside port 443 reaches port %d of this computer (the router's port forwarding). %s",
		acmeIssuerShown(), name, err, addressForwardPort(port), acmeRetryNote)
}

const errorCodeServerTunnelPortUnavailable = "LEAFEN_SERVER_TUNNEL_PORT_UNAVAILABLE"

// changeOwnAddressCertificate makes the address the server's own with the
// certificate chosen on the remote access screen: the one the server gets
// itself ("automatic") or none, for the administrator's own proxy ("none").
// A port another program holds is refused and kept for the screen to say.
func changeOwnAddressCertificate(event *core.RequestEvent, address, certificate string) error {
	https := ownAddressHTTPS{}
	switch certificate {
	case "automatic":
		https.Automatic = true
	case "none":
	default:
		return apiError(event, http.StatusBadRequest, errorCodeServerTunnelInvalid,
			"Choose the address's certificate as automatic (the server gets it) or none (your own proxy serves HTTPS).")
	}
	tunnel := serverTunnelOf(event.App)
	settings, err := setOwnAddress(event.App, address, https)
	if taken, ok := portTakenOf(err); ok {
		tunnel.notePortHeld(taken.Port, taken.Program)
		return apiError(event, http.StatusConflict, errorCodeServerTunnelPortUnavailable, sentenceOf(err))
	}
	if err != nil && strings.HasPrefix(err.Error(), "port ") {
		return apiError(event, http.StatusConflict, errorCodeServerTunnelPortUnavailable, sentenceOf(err))
	}
	if err != nil {
		return apiError(event, http.StatusBadRequest, errorCodeServerTunnelInvalid, sentenceOf(err))
	}
	_ = tunnel.apply(settings)
	return event.JSON(http.StatusOK, tunnel.status(settings))
}

// sentenceOf is an error said as a sentence.
func sentenceOf(err error) string {
	text := strings.TrimSpace(err.Error())
	if text == "" {
		return text
	}
	text = strings.ToUpper(text[:1]) + text[1:]
	if !strings.HasSuffix(text, ".") {
		text += "."
	}
	return text
}

// ownAddressCertificate is how the settings' own address gets its
// certificate (addressCertificateKind), "" in another mode.
func (tunnel *serverTunnel) ownAddressCertificate(settings serverTunnelSettings) string {
	if settings.Mode != serverTunnelOwnAddress || tunnel.app == nil {
		return ""
	}
	return addressCertificateKind(tunnel.app, settings.Address)
}

// ownAddressForwardPort is the port of this computer outside port 443 is
// sent to for the own address served here, or for the certificate the
// server would get itself where none is chosen yet.
func (tunnel *serverTunnel) ownAddressForwardPort(settings serverTunnelSettings) int {
	if port := tunnel.ownAddressTLSPort(settings); port > 0 {
		return addressForwardPort(port)
	}
	return addressForwardPort(defaultAutomaticPort())
}

// acmeIssuerShown names the authority the certificate comes from: Let's
// Encrypt, or the host of the one LEAFEN_ACME_DIRECTORY names.
func acmeIssuerShown() string {
	if directory := strings.TrimSpace(os.Getenv(acmeDirectoryEnv)); directory != "" {
		if host := hostOf(directory); host != "" {
			return host
		}
	}
	return acmeIssuerName
}
