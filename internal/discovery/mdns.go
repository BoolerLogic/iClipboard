package discovery

import (
	"fmt"
	"net"
	"sort"
	"strings"

	"github.com/grandcat/zeroconf"
	"iclipboard/internal/config"
)

// Advertise publishes both DNS-SD records and a resolvable .local hostname.
// Scope is restricted to interfaces on which the HTTP listener is reachable.
func Advertise(c config.Config) (*zeroconf.Server, error) {
	ifaces, ips, err := networkAddresses(c)
	if err != nil {
		return nil, err
	}
	return zeroconf.RegisterProxy(c.MDNSName, "_iclipboard._tcp", "local.", c.Port, c.MDNSName+".local.", ips, []string{"api=1", "scheme=http"}, ifaces)
}

func NetworkSignature(c config.Config) (string, error) {
	ifaces, ips, err := networkAddresses(c)
	if err != nil {
		return "", err
	}
	for _, iface := range ifaces {
		ips = append(ips, iface.Name)
	}
	sort.Strings(ips)
	return strings.Join(ips, "|"), nil
}

func networkAddresses(c config.Config) ([]net.Interface, []string, error) {
	ip := net.ParseIP(c.ListenHost)
	if ip.IsLoopback() {
		return nil, nil, fmt.Errorf("mDNS desactivado: la escucha está limitada a localhost")
	}
	all, err := net.Interfaces()
	if err != nil {
		return nil, nil, err
	}
	var ifaces []net.Interface
	var ips []string
	for _, iface := range all {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagMulticast == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, _ := iface.Addrs()
		var matches []string
		for _, addr := range addrs {
			candidate, _, err := net.ParseCIDR(addr.String())
			if err != nil || candidate.IsLoopback() || candidate.IsLinkLocalUnicast() {
				continue
			}
			// An IPv4 wildcard must not advertise IPv6 addresses it cannot serve.
			if ip.To4() != nil && candidate.To4() == nil {
				continue
			}
			if ip.IsUnspecified() || ip.Equal(candidate) {
				matches = append(matches, candidate.String())
			}
		}
		if len(matches) > 0 {
			ifaces = append(ifaces, iface)
			ips = append(ips, matches...)
		}
	}
	if len(ips) == 0 {
		return nil, nil, fmt.Errorf("no hay interfaces compatibles con mDNS para esta escucha")
	}
	return ifaces, ips, nil
}
