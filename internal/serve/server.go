package serve

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"fmt"
	"log/slog"
	"math/big"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/bethropolis/sift/internal/app"
	"github.com/bethropolis/sift/internal/config"
	"github.com/bethropolis/sift/internal/highlight"
	"github.com/bethropolis/sift/internal/history"
	"github.com/bethropolis/sift/internal/scan"
	"github.com/bethropolis/sift/internal/serve/auth"
	"github.com/bethropolis/sift/internal/serve/jail"
	"github.com/bethropolis/sift/web"
	"github.com/fatih/color"
)

// Serve banner colors via fatih/color: auto-disabled under NO_COLOR,
// TERM=dumb, or piped output, so no manual checks are needed here.
var (
	serveBold = color.New(color.Bold)
	serveDim  = color.New(color.Faint)
	serveURL  = color.New(color.FgCyan)
	serveWarn = color.New(color.FgYellow)
)

// Server is a configured `sift serve` instance. It holds no per-project
// state: the browser sends the selection with each request, and only the
// auth key plus small state-dir files live server-side.
type Server struct {
	cfg       *Config
	engineCfg *config.Config
	auth      *auth.Auth
	jail      *jail.Jail
	log       *slog.Logger
	hosts     map[string]bool
	remote    bool
	tls       bool

	// clones owns this process's temporary checkouts; cloneOK is the
	// startup decision (git present, loopback or --allow-clone).
	clones  *cloneState
	cloneOK bool

	// historyLoc/historyErr are the resolved dump-history directories
	// (recordServeHistory); webDumps tracks temp dump dirs written by
	// persistPack for the per-process cap.
	historyLoc history.Locations
	historyErr error
	webDumps   *webDumpState

	mux       *http.ServeMux
	routeList []route
	packSem   chan struct{}

	// Shared theme-independent syntax documents for preview spans.
	syntaxCache *highlight.SyntaxCache
	// contentCache is shared across requests so repeated previews and packs
	// skip tokenizer and signature work. Keyed by content, safe across roots.
	contentCache *scan.ContentCache

	httpSrv *http.Server

	idleMu    sync.Mutex
	idleTimer *time.Timer

	// Pair mode. pairTokens holds the single live QR credential; pairBase is
	// the external base URL printed in the QR (set after binding). Pair mode
	// has no launch tokens or app controller.
	pairTokens *pairTokens
	pairBase   string

	// App mode. launchTokens backs auto-login for the launched window; appCtl
	// owns the window-liveness shutdown. done is closed at the start of every
	// shutdown so long-lived handlers (the heartbeat stream) unwind before
	// Shutdown waits on them.
	launchTokens *launchTokens
	appCtl       *appController
	done         chan struct{}
	shutdownOnce sync.Once
	// appLaunched records that a chromeless window actually started, so the
	// liveness shutdown only arms after a real launch.
	appLaunched bool
}

// routeAccess classifies a registered route for the read-only pairing guard.
// Paired sessions may call public routes (which do not need a session) and
// read routes; every write route is default-denied.
type routeAccess int

const (
	accessUnclassified routeAccess = iota
	accessPublic
	accessRead
	accessWrite
)

func (a routeAccess) String() string {
	switch a {
	case accessPublic:
		return "public"
	case accessRead:
		return "read"
	case accessWrite:
		return "write"
	default:
		return "unclassified"
	}
}

// route describes one registered route for the enumeration test.
type route struct {
	method string
	path   string
	access routeAccess
}

// New validates the config (refusing bad remote setups before binding),
// builds the jail, and registers every route from one table.
func New(cfg *Config, engineCfg *config.Config, log *slog.Logger) (*Server, error) {
	a, err := cfg.Validate()
	if err != nil {
		return nil, err
	}
	j, err := buildJail(cfg)
	if err != nil {
		return nil, err
	}
	if log == nil {
		log = slog.New(slog.NewTextHandler(os.Stderr, nil))
	}
	s := &Server{
		cfg:          cfg,
		engineCfg:    engineCfg,
		auth:         a,
		jail:         j,
		log:          log,
		packSem:      make(chan struct{}, 2),
		syntaxCache:  highlight.NewSyntaxCache(),
		contentCache: app.NewContentCache(engineCfg),
		launchTokens: newLaunchTokens(),
		pairTokens:   newPairTokens(),
		done:         make(chan struct{}),
		clones:       newCloneState(),
		webDumps:     newWebDumpState(),
	}
	// History resolves once at startup; a failure disables recording (packs
	// still render and write their temp dump).
	s.historyLoc, s.historyErr = history.ResolveLocations()
	if s.historyErr != nil {
		s.log.Warn("history locations unavailable", "err", s.historyErr)
	}
	s.appCtl = newAppController(func(reason string) {
		s.log.Info(reason)
		s.shutdown()
	}, nil)
	s.remote = s.isRemoteBind() || cfg.Pair
	s.cloneOK = s.cloneAllowed()
	s.tls = cfg.TLSCert != "" || cfg.TLSSelfSigned
	s.hosts = s.buildHostSet()
	s.registerRoutes()
	return s, nil
}

// routes enumerates every registered route; the security test asserts the
// public set and the read-only classification.
func (s *Server) routes() []route {
	return append([]route(nil), s.routeList...)
}

// addRoute records a route and registers its handler from the same fact, so
// the enumeration test cannot drift from the mux.
func (s *Server) addRoute(method, path string, access routeAccess, h http.Handler) {
	s.routeList = append(s.routeList, route{method: method, path: path, access: access})
	s.mux.Handle(method+" "+path, h)
}

func (s *Server) registerRoutes() {
	s.mux = http.NewServeMux()

	// Static UI. GET / owns both the shell and /assets/*; the route list
	// records /assets/ because it is the only public prefix worth probing.
	static := s.securityHeaders(s.hostAllowlist(http.HandlerFunc(s.handleStatic)))
	s.addRoute("GET", "/", accessPublic, static)
	s.routeList = append(s.routeList, route{"GET", "/assets/", accessPublic})

	// Public API.
	s.addRoute("GET", "/api/meta", accessPublic, s.apiChain(http.HandlerFunc(s.handleMeta), accessPublic))
	s.addRoute("POST", "/api/login", accessPublic, s.apiChain(http.HandlerFunc(s.handleLogin), accessPublic))
	if s.cfg.Pair {
		// The one-time pairing token is the credential, so this is public in
		// the middleware sense; the handler applies the shared login throttle.
		s.addRoute("POST", "/api/session/pair", accessPublic, s.apiChain(http.HandlerFunc(s.handleSessionPair), accessPublic))
	} else {
		// Without --pair the path is 404, not the 405 a bare mux gives a
		// method-mismatched match under GET /. It is deliberately absent from
		// the route list so enumeration sees no pairing surface.
		s.mux.Handle("POST /api/session/pair", s.securityHeaders(s.hostAllowlist(http.NotFoundHandler())))
	}

	// Session API. Shared server state (recents, settings, presets, clones)
	// is classified write so a paired phone cannot read or mutate it.
	s.addRoute("POST", "/api/logout", accessWrite, s.apiChain(http.HandlerFunc(s.handleLogout), accessWrite))
	s.addRoute("GET", "/api/recents", accessWrite, s.apiChain(http.HandlerFunc(s.handleRecentsGet), accessWrite))
	s.addRoute("POST", "/api/recents", accessWrite, s.apiChain(http.HandlerFunc(s.handleRecentsPost), accessWrite))
	s.addRoute("DELETE", "/api/recents", accessWrite, s.apiChain(http.HandlerFunc(s.handleRecentsDelete), accessWrite))
	s.addRoute("GET", "/api/browse", accessRead, s.apiChain(http.HandlerFunc(s.handleBrowse), accessRead))
	s.addRoute("GET", "/api/tree", accessRead, s.apiChain(http.HandlerFunc(s.handleTree), accessRead))
	s.addRoute("GET", "/api/file", accessRead, s.apiChain(http.HandlerFunc(s.handleFile), accessRead))
	s.addRoute("POST", "/api/smart-select", accessRead, s.apiChain(http.HandlerFunc(s.handleSmartSelect), accessRead))
	s.addRoute("POST", "/api/pack", accessRead, s.apiChain(http.HandlerFunc(s.handlePack), accessRead))
	s.addRoute("POST", "/api/diff", accessRead, s.apiChain(http.HandlerFunc(s.handleDiff), accessRead))
	s.addRoute("POST", "/api/modes", accessWrite, s.apiChain(http.HandlerFunc(s.handleModes), accessWrite))
	s.addRoute("GET", "/api/presets", accessWrite, s.apiChain(http.HandlerFunc(s.handlePresetsGet), accessWrite))
	s.addRoute("POST", "/api/presets", accessWrite, s.apiChain(http.HandlerFunc(s.handlePresetsPost), accessWrite))
	s.addRoute("DELETE", "/api/presets", accessWrite, s.apiChain(http.HandlerFunc(s.handlePresetsDelete), accessWrite))
	s.addRoute("POST", "/api/follow", accessRead, s.apiChain(http.HandlerFunc(s.handleFollow), accessRead))
	s.addRoute("GET", "/api/settings", accessWrite, s.apiChain(http.HandlerFunc(s.handleSettingsGet), accessWrite))
	s.addRoute("PUT", "/api/settings", accessWrite, s.apiChain(http.HandlerFunc(s.handleSettingsPut), accessWrite))
	s.addRoute("POST", "/api/clone", accessWrite, s.apiChain(http.HandlerFunc(s.handleClone), accessWrite))
	s.addRoute("GET", "/api/clones", accessWrite, s.apiChain(http.HandlerFunc(s.handleClonesGet), accessWrite))
	s.addRoute("DELETE", "/api/clone", accessWrite, s.apiChain(http.HandlerFunc(s.handleCloneDelete), accessWrite))

	// App-mode endpoints.
	s.addRoute("POST", "/api/session/launch", accessPublic, s.apiChain(http.HandlerFunc(s.handleSessionLaunch), accessPublic))
	s.addRoute("GET", "/api/app/heartbeat", accessWrite, s.apiChain(http.HandlerFunc(s.handleAppHeartbeat), accessWrite))
}

// apiChain wraps API handlers: host check, headers, idle reset, origin
// check, then the session gate for non-public routes and the read-only
// default-deny guard for paired sessions.
func (s *Server) apiChain(next http.Handler, access routeAccess) http.Handler {
	h := next
	if access != accessPublic {
		h = s.requireSession(h, access)
	}
	h = originCheck(h)
	h = s.idleReset(h)
	h = s.securityHeaders(h)
	h = s.hostAllowlist(h)
	h = s.gzipAPI(h)
	return h
}

// isRemoteBind reports whether the listen address is non-loopback.
func (s *Server) isRemoteBind() bool {
	host, _, err := net.SplitHostPort(s.cfg.Listen)
	if err != nil {
		return true
	}
	return !isLoopbackHost(host)
}

// buildHostSet computes the Host allowlist: the bound address, loopback
// names on the bound port (and bare, for odd clients), plus --allowed-host.
func (s *Server) buildHostSet() map[string]bool {
	set := map[string]bool{}
	host, port, err := net.SplitHostPort(s.cfg.Listen)
	if err != nil {
		return set
	}
	withPort := func(h string) string {
		if strings.Contains(h, ":") && !strings.HasPrefix(h, "[") {
			h = "[" + h + "]"
		}
		return h + ":" + port
	}
	set[s.cfg.Listen] = true
	for _, loop := range []string{"127.0.0.1", "localhost", "::1"} {
		set[withPort(loop)] = true
		set[loop] = true
	}
	if host != "" {
		set[host] = true
		set[withPort(host)] = true
	}
	for _, h := range s.cfg.AllowedHosts {
		set[h] = true
	}
	if s.cfg.Pair && s.cfg.PublicURL != "" {
		if u, err := url.Parse(s.cfg.PublicURL); err == nil && u.Host != "" {
			set[u.Host] = true
			set[u.Hostname()] = true
		}
	}
	if s.cfg.Pair && s.cfg.PublicURL == "" && port != "" {
		// --insecure-http without --public-url: the QR names a LAN address,
		// so accept that Host too.
		if addrs, err := net.InterfaceAddrs(); err == nil {
			for _, ip := range lanIPv4s(addrs) {
				set[net.JoinHostPort(ip, port)] = true
			}
		}
	}
	return set
}

func (s *Server) tlsActive() bool { return s.tls }

// lanIPv4s extracts dialable LAN addresses from interface addresses:
// IPv4, non-loopback, non-link-local, deduplicated. Used for the startup
// URLs so a phone browser address is copy-pasteable.
func lanIPv4s(addrs []net.Addr) []string {
	var out []string
	seen := map[string]bool{}
	for _, a := range addrs {
		ipnet, ok := a.(*net.IPNet)
		if !ok {
			continue
		}
		ip := ipnet.IP.To4()
		if ip == nil || ip.IsLoopback() || ip.IsLinkLocalUnicast() {
			continue
		}
		if s := ip.String(); !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

// secureCookie applies the Secure flag when the session travels over TLS:
// direct TLS, or a trusted proxy reporting https.
func (s *Server) secureCookie(c *http.Cookie, r *http.Request) {
	if s.tls || s.secureProxyRequest(r) || (s.cfg.Pair && strings.HasPrefix(s.cfg.PublicURL, "https://")) {
		c.Secure = true
	}
}

// secureProxyRequest reports an https proto from the trusted proxy.
func (s *Server) secureProxyRequest(r *http.Request) bool {
	return s.cfg.BehindProxy && strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https")
}

// idleReset restarts the one-shot idle timer on every request. The timer is
// the only idle-state in the process; there are no tickers or pollers.
func (s *Server) idleReset(next http.Handler) http.Handler {
	if s.cfg.IdleTimeout <= 0 {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.resetIdle()
		next.ServeHTTP(w, r)
	})
}

// resetIdle restarts the one-shot idle timer (a no-op without --idle-timeout
// or before the server is running).
func (s *Server) resetIdle() {
	if s.cfg.IdleTimeout <= 0 {
		return
	}
	s.idleMu.Lock()
	defer s.idleMu.Unlock()
	if s.idleTimer != nil {
		s.idleTimer.Stop()
		s.idleTimer = time.AfterFunc(s.cfg.IdleTimeout, s.onIdle)
	}
}

// onIdle fires when the quiet period elapses. A clone in flight is activity
// (its request began long ago), so it postpones the exit instead of killing it.
func (s *Server) onIdle() {
	if s.clones.isRunning() {
		s.resetIdle()
		return
	}
	s.log.Info("idle timeout reached, exiting")
	s.shutdown()
}

// shutdown gracefully stops the server. It is safe to call from several
// places at once (signal, idle timeout, app window quit or window-closed):
// the first call wins and later ones are no-ops.
//
// Long-lived handlers are released before Shutdown runs. http.Server.Shutdown
// waits for active connections to go idle and does NOT cancel request
// contexts, so an open heartbeat stream would otherwise hold shutdown open
// for the full deadline. Closing done first makes those handlers return.
func (s *Server) shutdown() {
	s.shutdownOnce.Do(func() {
		close(s.done)
		if s.appCtl != nil {
			s.appCtl.close()
		}
		if s.httpSrv == nil {
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := s.httpSrv.Shutdown(ctx); err != nil {
			// Deadline hit (or already closed): force the listener down so the
			// process can exit instead of hanging on a stuck connection.
			_ = s.httpSrv.Close()
		}
	})
}

// Run binds (refusing to start on any misconfiguration), prints the startup
// banner with the login URL, and serves until SIGINT/SIGTERM or the idle
// timeout. Missing web assets are checked before binding or printing any
// token.
func (s *Server) Run() error {
	if err := checkWebUI(); err != nil {
		return err
	}
	// Temporary clones live exactly as long as this process: every exit path
	// (signal, idle timeout, window closed, serve error) returns through here.
	defer s.clones.removeAll()

	ln, err := net.Listen("tcp", s.cfg.Listen)
	if err != nil {
		// --open/--app against a live sift server re-attaches a window to
		// it instead of failing; anything else keeps the bind error (with a
		// pointer when the occupant proves to be sift).
		if s.maybeAttach(err) {
			return nil
		}
		return bindHint(s.cfg.Listen, err)
	}

	tlsConfig, fingerprint, err := s.tlsConfig()
	if err != nil {
		return err
	}

	s.httpSrv = &http.Server{
		Handler:           s.mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    16 << 10,
	}

	if s.cfg.IdleTimeout > 0 {
		s.idleMu.Lock()
		s.idleTimer = time.AfterFunc(s.cfg.IdleTimeout, s.onIdle)
		s.idleMu.Unlock()
	}

	addr := ln.Addr().String()
	scheme := "http"
	if tlsConfig != nil {
		scheme = "https"
		s.tls = true
	}
	mode := "local"
	if s.remote {
		mode = "remote"
	}
	fmt.Fprintf(os.Stderr, "%s %s · %s · %s://%s · %s auth\n",
		serveBold.Sprint("sift serve"),
		serveDim.Sprint(s.engineCfg.Version),
		mode,
		scheme, addr,
		s.auth.Kind(),
	)
	s.log.Info("sift serve starting",
		"mode", mode,
		"addr", addr,
		"tls", scheme == "https",
		"auth", s.auth.Kind(),
		"roots", s.jail.Roots(),
		"version", s.engineCfg.Version,
	)
	if fingerprint != "" {
		fmt.Fprintf(os.Stderr, "  %s %s\n",
			serveWarn.Sprint("tls fingerprint (SHA-256):"),
			fingerprint)
	}
	if !s.remote {
		// App mode prints its own (token-free) line; the startup token URL
		// would be noise there and is deliberately not shown.
		if !s.cfg.App {
			fmt.Fprintf(os.Stderr, "  %s %s\n",
				serveDim.Sprint("open →"),
				serveURL.Sprintf("%s://%s/#/login?token=%s", scheme, addr, s.auth.Token()))
		}
	} else if !s.cfg.Pair {
		// Remote logins are password-only, so print plain URLs: one per
		// usable LAN address, ready to type into a phone browser. Pair mode
		// prints its own public QR URL instead.
		if _, port, err := net.SplitHostPort(addr); err == nil {
			if addrs, err := net.InterfaceAddrs(); err == nil {
				for _, ip := range lanIPv4s(addrs) {
					fmt.Fprintf(os.Stderr, "  %s %s\n",
						serveDim.Sprint("lan →"),
						serveURL.Sprintf("%s://%s:%s", scheme, ip, port))
				}
			}
		}
	}

	if s.cfg.Pair {
		s.pairBase = s.pairBaseURL(scheme, addr)
		if s.pairBase == "" {
			return fmt.Errorf("cannot derive a pairing URL; pass --public-url")
		}
		s.mintAndPrintPairing()
		s.startPairInput()
	}

	if s.cfg.App {
		s.startAppWindow(scheme, addr)
	} else if s.cfg.Open && !s.cfg.Pair {
		openBrowser(scheme + "://" + addr + "/#/login?token=" + s.auth.Token())
	}

	if tlsConfig != nil {
		tlsLn := tls.NewListener(ln, tlsConfig)
		return s.serveWithSignals(tlsLn)
	}
	return s.serveWithSignals(ln)
}

// startAppWindow mints a one-time launch token and opens the UI in a chromeless
// window, degrading in steps: app window, then the default browser with
// auto-login, then the printed URL. Launch problems are warnings, never fatal.
func (s *Server) startAppWindow(scheme, addr string) {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		host = "127.0.0.1"
		port = "7777"
	}
	token, err := s.launchTokens.mint(true)
	if err != nil {
		fmt.Fprintf(os.Stderr, "  %s %s\n", serveWarn.Sprint("app mode:"), "cannot mint launch token; open the URL above")
		return
	}
	u := url.URL{Scheme: scheme, Host: net.JoinHostPort(host, port), Path: "/", Fragment: "launch=" + token}

	launched, reason := s.launchApp(u.String())
	if launched {
		s.appLaunched = !s.cfg.KeepAlive
		fmt.Fprintf(os.Stderr, "  %s %s\n", serveDim.Sprint("app →"), serveURL.Sprint(u.Scheme+"://"+u.Host+"/"))
		if s.appLaunched {
			fmt.Fprintf(os.Stderr, "  %s\n", serveDim.Sprint("closing the window stops the server"))
			s.appCtl.arm()
		}
		return
	}

	fmt.Fprintf(os.Stderr, "  %s %s\n", serveWarn.Sprint("app mode:"), reason)
	// Fallback: a normal browser tab, still auto-logged in, but without the
	// Quit button or the window-liveness shutdown.
	if fallback, ferr := s.launchTokens.mint(false); ferr == nil {
		fu := url.URL{Scheme: scheme, Host: u.Host, Path: "/", Fragment: "launch=" + fallback}
		openBrowser(fu.String())
		fmt.Fprintf(os.Stderr, "  %s %s\n", serveDim.Sprint("open →"), serveURL.Sprint(fu.Scheme+"://"+fu.Host+"/"))
		return
	}
	// Last resort: the token could not be minted, so the user logs in by hand.
	openBrowser(u.Scheme + "://" + u.Host + "/")
}

func (s *Server) serveWithSignals(ln net.Listener) error {
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(stop)

	if s.cfg.Pair {
		pairCh := make(chan os.Signal, 1)
		pairSignalNotify(pairCh)
		defer pairSignalStop(pairCh)
		go func() {
			for range pairCh {
				s.mintAndPrintPairing()
			}
		}()
	}

	errCh := make(chan error, 1)
	go func() {
		errCh <- s.httpSrv.Serve(ln)
	}()

	select {
	case sig := <-stop:
		s.log.Info("shutting down", "signal", sig)
		s.shutdown()
		<-errCh
		return nil
	case err := <-errCh:
		if err == http.ErrServerClosed {
			return nil
		}
		return err
	}
}

// tlsConfig returns a TLS config for --tls-cert/key or an ephemeral
// in-memory ECDSA P-256 self-signed certificate.
func (s *Server) tlsConfig() (*tls.Config, string, error) {
	if s.cfg.TLSCert != "" {
		cert, err := tls.LoadX509KeyPair(s.cfg.TLSCert, s.cfg.TLSKey)
		if err != nil {
			return nil, "", err
		}
		return &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS12}, "", nil
	}
	if !s.cfg.TLSSelfSigned {
		return nil, "", nil
	}
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, "", err
	}
	serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	if err != nil {
		return nil, "", err
	}
	tmpl := x509.Certificate{
		SerialNumber: serial,
		Subject:      pkix.Name{CommonName: "sift serve"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(24 * time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		DNSNames:     []string{"localhost"},
		IPAddresses:  []net.IP{net.ParseIP("127.0.0.1"), net.ParseIP("::1")},
	}
	der, err := x509.CreateCertificate(rand.Reader, &tmpl, &tmpl, &key.PublicKey, key)
	if err != nil {
		return nil, "", err
	}
	cert := tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}
	sum := sha256.Sum256(der)
	return &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS12},
		hex.EncodeToString(sum[:]), nil
}

// checkWebUI refuses to start when the embedded UI is absent (plain clones,
// @main installs): the failure names the fix.
func checkWebUI() error {
	if _, err := web.DistFS.Open("dist/index.html.gz"); err != nil {
		return fmt.Errorf("this build has no web UI. Install a release binary (see https://bethropolis.github.io/sift/install/) or build it with \"just web\"")
	}
	return nil
}
