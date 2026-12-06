package service

import (
	"crypto/rand"
	"encoding/base64"

	"github.com/salvia-vpn/salvia-vpn-client/core/internal/config"
)

// The phone's VPN reaches the core through a listener of its own (tun.go),
// with a login made for the process. The proxy's port (proxy.listen) is for
// apps the user sets up to use the proxy by hand, which only proxy mode has.
// In VPN mode that port would still be open on loopback, and every app on the
// phone could connect to it: to learn that this VPN is installed (a port
// scan of 127.0.0.1 is enough), or to send its own traffic through the
// user's Mozilla account. While the VPN is the only client (SetVPNOnly), the
// proxy listens on a port the system picks, behind a login nobody is given.

// vpnOnlyListen is where the proxy listens then: loopback, any free port.
const vpnOnlyListen = "127.0.0.1:0"

// SetVPNOnly says whether the phone's VPN is the only client of the proxy
// (true), or apps may be set up to use it (proxy mode, false). It reports
// whether that changed. An engine takes it when it starts, so a change only
// applies after a restart (RequestRestart).
func (d *Daemon) SetVPNOnly(on bool) (changed bool) {
	return d.vpnOnly.Swap(on) != on
}

// proxyEndpointFor is the address and login the proxy engine listens with.
// They are the configured ones, except while the VPN is the only client and
// the user chose neither a login nor an address beyond loopback: then a
// port the system picks and a login made now, which only this process knows.
// A user who set a login, or listens for other devices, meant to be reached.
func proxyEndpointFor(p config.Proxy, vpnOnly bool) (listen, user, password string) {
	if !vpnOnly || p.Username != "" || !hostIsLoopbackListen(p.Listen) {
		return p.Listen, p.Username, p.Password
	}
	secret := make([]byte, 24)
	_, _ = rand.Read(secret)
	return vpnOnlyListen, "vpn", base64.RawURLEncoding.EncodeToString(secret)
}
