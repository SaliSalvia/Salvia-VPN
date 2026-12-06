package service

import (
	"testing"

	"github.com/salvia-vpn/salvia-vpn-client/core/internal/config"
)

func TestProxyEndpointForHidesTheProxyInVPNMode(t *testing.T) {
	loopback := config.Proxy{Listen: "127.0.0.1:10810"}

	// Proxy mode keeps what the user set.
	if l, u, p := proxyEndpointFor(loopback, false); l != "127.0.0.1:10810" || u != "" || p != "" {
		t.Fatalf("proxy mode changed the endpoint: %q %q %q", l, u, p)
	}

	// VPN mode: a port the system picks and a login nobody knows.
	l, u, p := proxyEndpointFor(loopback, true)
	if l != vpnOnlyListen || u == "" || p == "" {
		t.Fatalf("VPN mode left the proxy in sight: %q %q %q", l, u, p)
	}
	if _, _, again := proxyEndpointFor(loopback, true); again == p {
		t.Error("two starts got the same login")
	}

	// A login the user set, or an address meant for other devices, stays.
	own := config.Proxy{Listen: "127.0.0.1:10810", Username: "me", Password: "pw"}
	if l, u, p := proxyEndpointFor(own, true); l != own.Listen || u != "me" || p != "pw" {
		t.Errorf("the user's login was replaced: %q %q %q", l, u, p)
	}
	shared := config.Proxy{Listen: "0.0.0.0:10810"}
	if l, u, _ := proxyEndpointFor(shared, true); l != shared.Listen || u != "" {
		t.Errorf("a proxy listening for other devices was hidden: %q %q", l, u)
	}
}

func TestSetVPNOnlyReportsChanges(t *testing.T) {
	var d Daemon
	if d.SetVPNOnly(false) {
		t.Error("the default is proxy mode: false changed nothing")
	}
	if !d.SetVPNOnly(true) {
		t.Error("switching to VPN mode was not reported")
	}
	if d.SetVPNOnly(true) {
		t.Error("the same mode was reported as a change")
	}
}
