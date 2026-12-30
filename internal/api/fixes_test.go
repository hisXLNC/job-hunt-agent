package api

import (
	"fmt"
	"net"
	"sync"
	"testing"
	"time"

	"jobhunt/internal/store"
)

// The code a phone scans holds the address of the network the phone is on,
// not one that exists only inside this computer (Hyper-V, WSL, VirtualBox),
// nor a VPN's.
func TestThePhonesCodeHoldsAReachableAddress(t *testing.T) {
	ip := net.ParseIP
	pc := []netAddr{
		{"Loopback Pseudo-Interface 1", ip("127.0.0.1")},
		{"vEthernet (Default Switch)", ip("172.28.144.1")},
		{"VirtualBox Host-Only Network", ip("192.168.56.1")},
		{"Ethernet 2", ip("169.254.10.4")},
		{"ProtonVPN TUN", ip("10.2.0.2")},
		{"Bluetooth Network Connection", ip("192.168.44.1")},
		{"Wi-Fi", ip("192.168.1.23")},
		{"Tailscale", ip("100.101.102.103")},
		{"Wi-Fi", ip("fe80::1")},
	}
	first := func(out net.IP, kind string) string {
		for _, a := range orderAddresses(pc, out) {
			if a["kind"] == kind {
				return a["ip"]
			}
		}
		return ""
	}
	if got := first(ip("192.168.1.23"), "home"); got != "192.168.1.23" {
		t.Errorf("home: %s", got)
	}
	if got := first(ip("192.168.1.23"), "anywhere"); got != "100.101.102.103" {
		t.Errorf("anywhere: %s", got)
	}
	// On a VPN the way out is the VPN's; a phone at home is not on it.
	if got := first(ip("10.2.0.2"), "home"); got == "10.2.0.2" || got == "172.28.144.1" || got == "192.168.56.1" {
		t.Errorf("home, with a VPN on: %s", got)
	}
	if n := len(orderAddresses(pc, nil)); n != 6 {
		t.Errorf("%d addresses, want the six a phone could try", n)
	}
	// An adapter with an unknown name is still offered when it is all there is.
	if got := orderAddresses([]netAddr{{"vEthernet (External)", ip("192.168.1.9")}}, nil); len(got) != 1 {
		t.Errorf("an only address is kept: %v", got)
	}
}

// Changes to the paired phones made at the same moment all stand.
func TestPhoneChangesDoNotUndoEachOther(t *testing.T) {
	s, _ := newServer(t)
	s.changePhone(func(p *PhoneAccess) {
		p.On = true
		for i := range 20 {
			p.Devices = append(p.Devices, PhoneDevice{ID: fmt.Sprint(i)})
		}
	})
	var wg sync.WaitGroup
	for i := range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			s.changePhone(func(p *PhoneAccess) {
				for j := range p.Devices {
					if p.Devices[j].ID == fmt.Sprint(i) {
						p.Devices[j].Seen = int64(i + 1)
					}
				}
			})
		}()
	}
	wg.Wait()
	for i, d := range s.phoneAccess().Devices {
		if d.Seen != int64(i+1) {
			t.Fatalf("phone %d: a change was lost", i)
		}
	}
}

// Every employer a posting named is on the list: thousands after a while.
func TestThousandsOfEmployersSortQuickly(t *testing.T) {
	var list []store.Company
	for i := range 20000 {
		list = append(list, store.Company{ID: int64(i), Name: fmt.Sprintf("Employer %05d", (i*7919)%20000), OpenRoles: i % 3})
	}
	began := time.Now()
	sortCompanies(list, "")
	if d := time.Since(began); d > 3*time.Second {
		t.Errorf("took %s", d)
	}
	for i := 1; i < len(list); i++ {
		a, b := list[i-1], list[i]
		if a.OpenRoles < b.OpenRoles || a.OpenRoles == b.OpenRoles && a.Name > b.Name {
			t.Fatalf("out of order at %d: %s (%d), %s (%d)", i, a.Name, a.OpenRoles, b.Name, b.OpenRoles)
		}
	}
	sortCompanies(list, "-name")
	if list[0].Name != "Employer 19999" {
		t.Errorf("reversed: %s first", list[0].Name)
	}
}
