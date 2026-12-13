package netsearch

import (
	"net"
	"testing"
)

func TestLooksVirtualMatchesKnownVPNAndBridgeNames(t *testing.T) {
	names := []string{"tailscale0", "wg0", "tun0", "tap0", "docker0", "veth1234", "br-abcdef", "virbr0", "zt0", "ppp0"}
	for _, name := range names {
		if !looksVirtual(name) {
			t.Errorf("looksVirtual(%q) = false, want true", name)
		}
	}
}

func TestLooksVirtualLeavesRealInterfacesAlone(t *testing.T) {
	names := []string{"wlan0", "eth0", "enp0s31f6", "en0", "wlp2s0"}
	for _, name := range names {
		if looksVirtual(name) {
			t.Errorf("looksVirtual(%q) = true, want false", name)
		}
	}
}

func TestIsPrivateIPv4AcceptsRFC1918Ranges(t *testing.T) {
	ips := []string{"10.0.0.1", "10.255.255.255", "172.16.0.1", "172.31.255.254", "192.168.1.1", "192.168.4.77"}
	for _, s := range ips {
		ip := net.ParseIP(s).To4()
		if ip == nil {
			t.Fatalf("test bug: %q didn't parse as IPv4", s)
		}
		if !isPrivateIPv4(ip) {
			t.Errorf("isPrivateIPv4(%q) = false, want true", s)
		}
	}
}

// TestIsPrivateIPv4RejectsTailscaleCGNATRange guards the exact failure
// mode this whole file exists to fix: Tailscale assigns addresses from
// 100.64.0.0/10 (carrier-grade NAT space), which isn't a private LAN range
// at all -- a Tailscale interface's address must not be mistaken for the
// real local network.
func TestIsPrivateIPv4RejectsTailscaleCGNATRange(t *testing.T) {
	ip := net.ParseIP("100.92.48.49").To4()
	if isPrivateIPv4(ip) {
		t.Error("isPrivateIPv4(Tailscale CGNAT address) = true, want false")
	}
}

func TestIsPrivateIPv4RejectsPublicAddresses(t *testing.T) {
	ips := []string{"8.8.8.8", "1.1.1.1", "172.32.0.1", "172.15.255.255", "11.0.0.1"}
	for _, s := range ips {
		ip := net.ParseIP(s).To4()
		if isPrivateIPv4(ip) {
			t.Errorf("isPrivateIPv4(%q) = true, want false", s)
		}
	}
}
