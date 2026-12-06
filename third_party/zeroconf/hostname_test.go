package zeroconf

import (
	"github.com/miekg/dns"
	"net"
	"testing"
)

func TestHostnameDomainNormalizedOnce(t *testing.T) {
	for _, host := range []string{"iclipboard", "iclipboard.local", "iclipboard.local."} {
		for _, domain := range []string{"local", "local."} {
			if got := normalizeHostName(host, domain); got != "iclipboard.local." {
				t.Fatalf("%q + %q = %q", host, domain, got)
			}
		}
	}
	if got := normalizeHostName("notlocal", "local."); got != "notlocal.local." {
		t.Fatal(got)
	}
}

func TestDirectHostQuestionsReturnAddressRecords(t *testing.T) {
	entry := NewServiceEntry("iclipboard", "_iclipboard._tcp", "local.")
	entry.HostName = normalizeHostName("iclipboard.local.", "local.")
	entry.AddrIPv4 = []net.IP{net.ParseIP("192.168.0.8")}
	entry.AddrIPv6 = []net.IP{net.ParseIP("fd00::8")}
	server := &Server{service: entry, ttl: 120}
	for _, tc := range []struct {
		name  string
		kind  uint16
		count int
	}{{"iclipboard.local.", dns.TypeA, 1}, {"ICLIPBOARD.LOCAL.", dns.TypeAAAA, 1}, {"iclipboard.local.", dns.TypeANY, 2}, {"iclipboard.local.", dns.TypeTXT, 0}, {"other.local.", dns.TypeA, 0}} {
		response := new(dns.Msg)
		query := new(dns.Msg)
		query.SetQuestion(tc.name, tc.kind)
		if err := server.handleQuestion(query.Question[0], response, query, 0); err != nil {
			t.Fatal(err)
		}
		if len(response.Answer) != tc.count {
			t.Fatalf("%s %d: %s", tc.name, tc.kind, response)
		}
		for _, rr := range response.Answer {
			if rr.Header().Name != "iclipboard.local." {
				t.Fatal(rr)
			}
		}
	}
}

func TestAddressRecordsStayOnTheirInterface(t *testing.T) {
	ifaces, err := net.Interfaces()
	if err != nil {
		t.Fatal(err)
	}
	for _, iface := range ifaces {
		addresses, _ := iface.Addrs()
		for _, address := range addresses {
			local, _, err := net.ParseCIDR(address.String())
			if err != nil || local.To4() == nil {
				continue
			}
			entry := NewServiceEntry("test", "_iclipboard._tcp", "local.")
			entry.HostName = "test.local."
			entry.AddrIPv4 = []net.IP{local, net.ParseIP("203.0.113.254")}
			server := &Server{service: entry}
			records := server.appendAddrs(nil, 120, iface.Index, true)
			if len(records) != 1 || !records[0].(*dns.A).A.Equal(local) {
				t.Fatalf("unreachable interface address leaked: %v", records)
			}
			return
		}
	}
	t.Skip("no IPv4 interface")
}
