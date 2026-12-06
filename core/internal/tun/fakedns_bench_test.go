package tun

import (
	"net/netip"
	"testing"

	"golang.org/x/net/dns/dnsmessage"
)

// benchQuery is fakedns_test.go's query helper for a benchmark: the same
// wire format the DNS servers hand FakeDNS.Answer.
func benchQuery(name string) []byte {
	msg := dnsmessage.Message{
		Header: dnsmessage.Header{ID: 7, RecursionDesired: true},
		Questions: []dnsmessage.Question{{
			Name: dnsmessage.MustNewName(name), Type: dnsmessage.TypeA, Class: dnsmessage.ClassINET,
		}},
	}
	b, err := msg.Pack()
	if err != nil {
		panic(err)
	}
	return b
}

// BenchmarkFakeDNSAnswer is the hot path: an A query for a name already
// handed an address, as every connection to a site seen before makes.
func BenchmarkFakeDNSAnswer(b *testing.B) {
	f := wholeRange()
	query := benchQuery("example.com.")
	b.SetBytes(int64(len(query)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := f.Answer(query); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkFakeDNSTarget is the per-connection path: the fake address the
// app connected to, back to the name the tunnel is opened to.
func BenchmarkFakeDNSTarget(b *testing.B) {
	f := wholeRange()
	reply, err := f.Answer(benchQuery("example.com."))
	if err != nil {
		b.Fatal(err)
	}
	var m dnsmessage.Message
	if err := m.Unpack(reply); err != nil {
		b.Fatal(err)
	}
	r, ok := m.Answers[0].Body.(*dnsmessage.AResource)
	if !ok {
		b.Fatalf("expected an A record, got %T", m.Answers[0].Body)
	}
	addr := netip.AddrPortFrom(netip.AddrFrom4(r.A), 443)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, ok := f.Target(addr); !ok {
			b.Fatal("Target forgot the address it just answered with")
		}
	}
}
