package tun

import (
	"testing"

	"golang.org/x/net/dns/dnsmessage"
)

// FuzzFakeDNSAnswer feeds Answer arbitrary bytes, as a hostile or broken
// resolver client could: it must answer or fail, never panic. The seeds
// run as ordinary test cases on every go test; a deeper search is
// go test -fuzz=FuzzFakeDNSAnswer -fuzztime=60s, whose findings and
// corpus are worth committing once it has some.
func FuzzFakeDNSAnswer(f *testing.F) {
	msg := dnsmessage.Message{
		Header: dnsmessage.Header{ID: 7, RecursionDesired: true},
		Questions: []dnsmessage.Question{{
			Name: dnsmessage.MustNewName("example.com."), Type: dnsmessage.TypeA, Class: dnsmessage.ClassINET,
		}},
	}
	seed, err := msg.Pack()
	if err != nil {
		f.Fatal(err)
	}
	f.Add(seed)
	f.Add([]byte{})
	f.Add([]byte{0x00, 0x01}) // a truncated header
	f.Fuzz(func(t *testing.T, data []byte) {
		fake := wholeRange()
		_, _ = fake.Answer(data) // it must return, not panic; the error is its own
	})
}
