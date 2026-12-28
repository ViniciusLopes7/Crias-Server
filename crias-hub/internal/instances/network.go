package instances

import (
	"errors"
	"fmt"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
)

const Loopback = "127.0.0.1"

type Endpoint struct{ Mode, Device, IP string }

func networkKind(ip string) string {
	a, err := netip.ParseAddr(ip)
	if err != nil || !a.Is4() {
		return ""
	}
	switch {
	case ip == Loopback:
		return "Local"
	case a.IsPrivate():
		return "LAN"
	case netip.MustParsePrefix("100.64.0.0/10").Contains(a):
		return "Tailscale"
	}
	return ""
}

func Endpoints() ([]Endpoint, error) {
	out := []Endpoint{{"Local", "lo", Loopback}}
	devices, err := net.Interfaces()
	if errors.Is(err, syscall.EPERM) || errors.Is(err, syscall.EACCES) {
		return out, nil
	}
	if err != nil {
		return nil, err
	}
	for _, d := range devices {
		if d.Flags&net.FlagUp == 0 || d.Flags&net.FlagLoopback != 0 {
			continue
		}
		addresses, err := d.Addrs()
		if err != nil {
			continue
		}
		for _, addr := range addresses {
			ip, _, err := net.ParseCIDR(addr.String())
			if err != nil {
				continue
			}
			mode := networkKind(ip.String())
			if mode == "LAN" || mode == "Tailscale" && d.Name == "tailscale0" {
				out = append(out, Endpoint{mode, d.Name, ip.String()})
			}
		}
	}
	sort.Slice(out[1:], func(i, j int) bool { return out[i+1].IP < out[j+1].IP })
	return out, nil
}

func (s Server) IP() string {
	if s.Bind == "" {
		return Loopback
	}
	return s.Bind
}
func (s Server) Endpoint() string { return fmt.Sprintf("%s:%d", s.IP(), s.Game) }
func (s Server) CheckAddress() error {
	if s.IP() == Loopback {
		return nil
	}
	list, err := Endpoints()
	if err != nil {
		return err
	}
	for _, a := range list {
		if a.IP == s.IP() {
			return nil
		}
	}
	return fmt.Errorf("endereço %s indisponível. Confira a interface e a conexão", s.IP())
}
func (s Server) Probe() error {
	if err := s.CheckAddress(); err != nil {
		return err
	}
	l, err := net.Listen("tcp4", s.Endpoint())
	if err != nil {
		return err
	}
	return l.Close()
}

// Only change the game socket. Never enable RCON or Query on a shared network.
func WriteNetwork(dir string, s Server) error {
	if err := s.CheckAddress(); err != nil {
		return err
	}
	lines, err := props(dir)
	if err != nil {
		return err
	}
	seen := map[string]bool{}
	var out []string
	for _, line := range lines {
		k := propKey(line)
		if strings.Contains(k, "\\") || strings.HasSuffix(line, "\\") || strings.Contains(line, "\r") {
			return errors.New("propriedade ambígua")
		}
		switch k {
		case "server-ip", "enable-rcon", "enable-query":
			if seen[k] || !strings.HasPrefix(line, k+"=") {
				return fmt.Errorf("confira %s", k)
			}
			seen[k] = true
		default:
			out = append(out, line)
		}
	}
	out = append(out, "server-ip="+s.IP(), "enable-rcon=false", "enable-query=false")
	tmp, err := os.CreateTemp(dir, ".network-")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.WriteString(strings.Join(out, "\n") + "\n")
	if err = errors.Join(err, tmp.Sync(), tmp.Close()); err != nil {
		return err
	}
	if err = os.Rename(tmp.Name(), filepath.Join(dir, "server.properties")); err != nil {
		return err
	}
	return syncDir(dir)
}

func (st *Store) Network(id, ip string) error {
	e := st.Entries[id]
	if e == nil {
		return errors.New("instância ausente")
	}
	next := e.Server
	if ip == Loopback {
		ip = ""
	}
	next.Bind = ip
	if err := (Fleet{Servers: []Server{next}}).Validate(); err != nil {
		return err
	}
	if err := next.CheckAddress(); err != nil {
		return err
	}
	_, err := st.Snapshot("network", id, "", "", &Entry{Server: next})
	return err
}

func changedBind(dir string, s Server) bool {
	lines, _ := props(dir)
	for _, line := range lines {
		if ip, ok := strings.CutPrefix(line, "server-ip="); ok {
			return ip != s.IP() && (s.Bind != "" || networkKind(ip) != "")
		}
	}
	return s.Bind != ""
}

// The service account inspects its own private files. Return only a validated address.
func ServiceAddress(s Server) (string, error) {
	lines, err := props(s.Root())
	if err != nil {
		return "", err
	}
	for _, line := range lines {
		if ip, ok := strings.CutPrefix(line, "server-ip="); ok {
			s.Bind = ip
		}
	}
	if err := s.CheckAddress(); err != nil {
		return "", err
	}
	if err := properties(s.Root(), s, true); err != nil {
		return "", err
	}
	if err := s.CheckUnitFiles(s.Root()); err != nil {
		return "", err
	}
	if err := checkEULA(s.Root()); err != nil {
		return "", err
	}
	return s.IP(), nil
}
