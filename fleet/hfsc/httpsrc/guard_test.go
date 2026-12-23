package httpsrc

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/netip"
	"reflect"
	"slices"
	"testing"

	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc"
)

// guardPrefixes is row N1's case list: every prefix of the final
// special-purpose table, held here rather than read from specialTable, so a
// prefix dropped from the table fails its own case.
var guardPrefixes = []string{
	// The IPv4 registry snapshot.
	"0.0.0.0/8", "0.0.0.0/32", "10.0.0.0/8", "100.64.0.0/10", "127.0.0.0/8", "169.254.0.0/16",
	"172.16.0.0/12", "192.0.0.0/24", "192.0.0.0/29", "192.0.0.8/32", "192.0.0.9/32", "192.0.0.10/32",
	"192.0.0.170/32", "192.0.0.171/32", "192.0.2.0/24", "192.31.196.0/24", "192.52.193.0/24",
	"192.88.99.0/24", "192.88.99.2/32", "192.168.0.0/16", "192.175.48.0/24", "198.18.0.0/15",
	"198.51.100.0/24", "203.0.113.0/24", "240.0.0.0/4", "255.255.255.255/32",
	// The IPv6 registry snapshot.
	"::1/128", "::/128", "::ffff:0:0/96", "64:ff9b::/96", "64:ff9b:1::/48", "100::/64", "100:0:0:1::/64",
	"2001::/23", "2001::/32", "2001:1::1/128", "2001:1::2/128", "2001:1::3/128", "2001:2::/48",
	"2001:3::/32", "2001:4:112::/48", "2001:10::/28", "2001:20::/28", "2001:30::/28", "2001:db8::/32",
	"2002::/16", "2620:4f:8000::/48", "3fff::/20", "5f00::/16", "fc00::/7", "fe80::/10",
	// specialExtra: hand-added.
	"::/96", "::ffff:0:0:0/96", "fec0::/10",
}

// lastAddr is the highest address of p.
func lastAddr(p netip.Prefix) netip.Addr {
	b := p.Masked().Addr().AsSlice()
	for i := range b {
		for j := range 8 {
			if i*8+j >= p.Bits() {
				b[i] |= 0x80 >> j
			}
		}
	}
	a, _ := netip.AddrFromSlice(b)
	return a
}

func guardRefuses(f *Fetcher, a netip.Addr) error {
	return f.control(context.Background(), "tcp", netip.AddrPortFrom(a, 443).String(), nil)
}

// TestDialGuardPrefixes (row N1): the guard refuses the first and the last
// address of every special-purpose prefix, mapped and zoned forms included,
// admits global unicast, and refuses a real loopback dial before connecting.
func TestDialGuardPrefixes(t *testing.T) {
	f := mustNew(t, Options{})
	listed := map[netip.Prefix]bool{}
	for _, s := range guardPrefixes {
		p := netip.MustParsePrefix(s)
		listed[p] = true
		t.Run(s, func(t *testing.T) {
			for _, a := range []netip.Addr{p.Addr(), lastAddr(p)} {
				if err := guardRefuses(f, a); !errors.Is(err, ErrBlocked) {
					t.Errorf("the guard on %s (in %s) = %v; want ErrBlocked", a, s, err)
				}
			}
		})
	}
	table := map[netip.Prefix]bool{}
	for _, p := range f.special {
		table[p] = true
		if !listed[p] {
			t.Errorf("table prefix %s has no case in guardPrefixes", p)
		}
	}
	for p := range listed {
		if !table[p] {
			t.Errorf("prefix %s is not in the dial guard's table", p)
		}
	}
	for _, s := range []string{"::ffff:127.0.0.1", "::ffff:10.0.0.1", "::ffff:100.64.0.1", "fe80::1%eth0", "ff02::1", "224.0.0.1"} {
		a := netip.MustParseAddr(s)
		if err := guardRefuses(f, a); !errors.Is(err, ErrBlocked) {
			t.Errorf("the guard on %s = %v; want ErrBlocked", s, err)
		}
	}
	for _, s := range []string{"93.184.216.34", "8.8.8.8", "::ffff:8.8.8.8", "2606:4700:4700::1111", "2a00:1450:4001::1"} {
		if err := guardRefuses(f, netip.MustParseAddr(s)); err != nil {
			t.Errorf("the guard on the global address %s = %v; want nil", s, err)
		}
	}
	srv := startServer(t, false, serve("image/png", pngBytes(t)))
	_, _, err := fetch(t, mustNew(t, Options{Ports: []uint16{srv.port}}), srv.url("127.0.0.1", "/x.png"), hfsc.ClassImage)
	if !errors.Is(err, ErrBlocked) {
		t.Errorf("a loopback fetch = %v; want ErrBlocked", err)
	}
	if n := srv.conns.Load(); n != 0 {
		t.Errorf("the loopback server saw %d connections; want 0", n)
	}
}

// TestRebinding (row N1): a name whose lookup answers a loopback or private
// address, plain or IPv4-mapped, is refused at the dial, before any
// connection; the guard checks the dialed address, never the name.
func TestRebinding(t *testing.T) {
	srv := startServer(t, false, serve("image/png", pngBytes(t)))
	names := map[string][]netip.Addr{
		"rebind.test":  {netip.MustParseAddr("127.0.0.1")},
		"mapped.test":  {netip.MustParseAddr("::ffff:127.0.0.1")},
		"private.test": {netip.MustParseAddr("::ffff:10.0.0.1")},
	}
	f := mustNew(t, Options{Ports: []uint16{srv.port}})
	f.lookup = fixedLookup(names, nil)
	for _, host := range []string{"rebind.test", "mapped.test", "127.0.0.1"} {
		_, _, err := fetch(t, f, srv.url(host, "/x.png"), hfsc.ClassImage)
		if !errors.Is(err, ErrBlocked) {
			t.Errorf("%s: err = %v; want ErrBlocked", host, err)
		}
		if n := srv.conns.Load(); n != 0 {
			// Fatal: the private leg below must not run with a guard that lets a dial through.
			t.Fatalf("%s: the loopback server saw %d connections; the guard must refuse before connecting", host, n)
		}
	}
	_, _, err := fetch(t, f, fmt.Sprintf("http://private.test:%d/x.png", srv.port), hfsc.ClassImage)
	if !errors.Is(err, ErrBlocked) {
		t.Errorf("private.test: err = %v; want ErrBlocked", err)
	}
	t.Run("ipv6 loopback", func(t *testing.T) {
		ln, err := net.Listen("tcp", "[::1]:0")
		if err != nil {
			t.Skipf("[::1] cannot listen on this host (%v); the IPv4 legs above still ran", err)
		}
		v6 := startServerWith(t, ln, false, nil, serve("image/png", pngBytes(t)))
		g := mustNew(t, Options{Ports: []uint16{v6.port}})
		g.lookup = fixedLookup(map[string][]netip.Addr{"v6.test": {netip.MustParseAddr("::1")}}, nil)
		for _, host := range []string{"v6.test", "::1"} {
			_, _, err := fetch(t, g, v6.url(host, "/x.png"), hfsc.ClassImage)
			if !errors.Is(err, ErrBlocked) {
				t.Errorf("%s: err = %v; want ErrBlocked", host, err)
			}
		}
		if n := v6.conns.Load(); n != 0 {
			t.Errorf("the [::1] server saw %d connections; want 0", n)
		}
	})
}

// optionsFields is row N17's list: Options's whole field list. None changes
// the dial guard, the resolver, the transport, the dialer or TLS.
var optionsFields = []string{"Ports", "Policies", "Logger"}

// TestNoPrivateRangeOverride (row N17): Options has exactly the listed fields,
// and a loopback fetch with every one of them set is refused at the dial.
func TestNoPrivateRangeOverride(t *testing.T) {
	typ := reflect.TypeFor[Options]()
	var got []string
	for i := range typ.NumField() {
		name := typ.Field(i).Name
		got = append(got, name)
		if !slices.Contains(optionsFields, name) {
			t.Errorf("Options has a field N17 does not list: %s", name)
		}
	}
	if !slices.Equal(got, optionsFields) {
		t.Errorf("Options fields = %v; want %v", got, optionsFields)
	}
	srv := startServer(t, false, serve("image/png", pngBytes(t)))
	logs := &logStore{}
	opts := Options{Ports: []uint16{srv.port, 8443}, Policies: hfsc.DefaultPolicies(), Logger: slog.New(&capture{store: logs})}
	v := reflect.ValueOf(opts)
	for i := range v.NumField() {
		if v.Field(i).IsZero() {
			t.Errorf("Options.%s is unset; the fetch must run with every option set", typ.Field(i).Name)
		}
	}
	_, _, err := fetch(t, mustNew(t, opts), srv.url("127.0.0.1", "/x.png"), hfsc.ClassImage)
	if !errors.Is(err, ErrBlocked) {
		t.Errorf("a loopback fetch with every option set = %v; want ErrBlocked", err)
	}
	if n := srv.conns.Load(); n != 0 {
		t.Errorf("the loopback server saw %d connections; want 0", n)
	}
}
