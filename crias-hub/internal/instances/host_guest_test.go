package instances

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Opt-in in the disposable Arch VM only. Never start a game or contact Mojang.
func TestArchHostDeployment(t *testing.T) {
	if os.Getenv("CRIAS_DEPLOY_GUEST") != "1" {
		t.Skip("requires disposable Arch guest")
	}
	name, err := os.Hostname()
	if err != nil || name != "crias-ci" || os.Getuid() == 0 {
		t.Fatal("unexpected guest")
	}
	virt, err := exec.Command("systemd-detect-virt", "--vm").Output()
	if err != nil || (strings.TrimSpace(string(virt)) != "kvm" && strings.TrimSpace(string(virt)) != "qemu") {
		t.Fatal("expected QEMU")
	}
	const ctl = "/usr/local/bin/crias-hubctl"
	const jdk = "/usr/lib/jvm/java-17-openjdk/bin/"
	root := t.TempDir()
	run := func(input []byte, args ...string) []byte {
		t.Helper()
		cmd := exec.CommandContext(t.Context(), args[0], args[1:]...)
		cmd.Dir = root
		cmd.Stdin = bytes.NewReader(input)
		cmd.Stderr = os.Stderr
		out, e := cmd.Output()
		if e != nil {
			t.Fatalf("%v: %v %s", args, e, out)
		}
		return out
	}
	store, err := Open(filepath.Join(root, "catalog"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	s, err := store.Profile("deploy-lab")
	if err != nil {
		t.Fatal(err)
	}
	s.JavaMajor = 17
	s.Heap = 512
	s.Limit = 1024
	src := filepath.Join(root, "source")
	vault := filepath.Join(root, "vault")
	for _, d := range []string{src, vault} {
		if err = os.Mkdir(d, 0700); err != nil {
			t.Fatal(err)
		}
	}
	for n, b := range map[string]string{
		"Probe.java":               guestJava,
		"source/eula.txt":          "eula=true\n",
		"source/server.properties": "server-ip=127.0.0.1\nserver-port=25565\nenable-rcon=false\nenable-query=false\n",
	} {
		if err = os.WriteFile(filepath.Join(root, n), []byte(b), 0600); err != nil {
			t.Fatal(err)
		}
	}
	run(nil, jdk+"javac", "Probe.java")
	run(nil, jdk+"jar", "--create", "--file", "source/server.jar", "--main-class", "Probe", "Probe.class")
	if _, err = store.Snapshot("import", s.ID, src, "", &Entry{Server: s}); err != nil {
		t.Fatal(err)
	}
	a, err := store.Archive(t.Context(), s.ID, vault, "")
	if err != nil {
		t.Fatal(err)
	}
	zipData, err := os.ReadFile(filepath.Join(vault, a.Name))
	if err != nil {
		t.Fatal(err)
	}
	profile, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	var p struct{ Confirm string }
	if json.Unmarshal(run(profile, ctl, "host-unit"), &p) != nil || len(p.Confirm) != 64 {
		t.Fatal("invalid preview")
	}
	run(profile, "sudo", "-n", ctl, "host-unit", "-confirm", p.Confirm)
	run(zipData, "sudo", "-n", ctl, "host-deploy", "-confirm", p.Confirm, "-sha256", a.SHA256)
	if got := run(nil, "sudo", "-n", "stat", "-c", "%U:%G:%a", s.Root()+"/server.jar"); strings.TrimSpace(string(got)) != s.User()+":"+s.User()+":600" {
		t.Fatalf("ownership: %s", got)
	}
	defer func() {
		if e := exec.Command("sudo", "-n", "systemctl", "stop", s.Unit()).Run(); e != nil {
			t.Error(e)
		}
	}()
	run(profile, "sudo", "-n", ctl, "host-start", "-confirm", p.Confirm)
	run(nil, "systemctl", "is-active", "--quiet", s.Unit())
	// Only interrupt the synthetic Java service in this disposable guest.
	run(nil, "sudo", "-n", "systemctl", "kill", "--signal=SIGKILL", s.Unit())
	for i := 0; i < 50; i++ {
		if strings.TrimSpace(string(run(nil, "systemctl", "show", "-p", "ActiveState", "--value", s.Unit()))) == "failed" {
			break
		}
		time.Sleep(200 * time.Millisecond)
	}
	run(nil, "systemctl", "is-failed", "--quiet", s.Unit())
	run(nil, "sudo", "-n", "systemctl", "reset-failed", s.Unit())
	run(profile, "sudo", "-n", ctl, "host-start", "-confirm", p.Confirm)
	t.Log("PASS: recovered Java probe through host-start")
}

const guestJava = `import java.net.*;
import java.nio.charset.StandardCharsets;
public class Probe {
 public static void main(String[] args) throws Exception {
  byte[] json="{\"version\":{\"name\":\"lab\",\"protocol\":767}}".getBytes(StandardCharsets.UTF_8);
  try(ServerSocket listener=new ServerSocket(25565,10,InetAddress.getByName("127.0.0.1"))){
   while(true)try(Socket s=listener.accept()){
    s.setSoTimeout(3000);
    if(s.getInputStream().readNBytes(22).length!=22)continue;
    var out=s.getOutputStream();
    out.write(new byte[]{(byte)(json.length+2),0,(byte)json.length});
    out.write(json);
   }
  }
 }
}`

func TestArchTuning(t *testing.T) {
	ctl := os.Getenv("CRIAS_GUEST_CTL")
	if ctl == "" {
		t.Skip("requires a systemd quota in the Arch guest")
	}
	raw, err := exec.CommandContext(t.Context(), ctl, "hardware-report").Output()
	if err != nil {
		t.Fatal(err)
	}
	var r ResourceReport
	if err = json.Unmarshal(raw, &r); err != nil {
		t.Fatal(err)
	}
	t.Logf("installed controller: %s", raw)
	m, c := 1536, 75
	switch os.Getenv("CRIAS_GUEST_SIZE") {
	case "1536":
	case "2048":
		m, c = 2048, 150
	default:
		t.Fatal("unexpected quota")
	}
	real, err := Resources()
	if err != nil || real.Hardware != r.Hardware || !r.CgroupV2 || r.MemoryMiB != m || r.CPUPercent != c || r.AvailableMiB <= 0 || r.AvailableMiB > m {
		t.Fatal(real, err)
	}
	raw, err = exec.CommandContext(t.Context(), ctl, "hub", "profile", "quota-probe").Output()
	if err != nil {
		t.Fatal(err)
	}
	var proposed Server
	if err = json.Unmarshal(raw, &proposed); err != nil || proposed.Limit != r.GameBudgetMiB || proposed.CPU != c || proposed.Heap+512 > proposed.Limit {
		t.Fatalf("perfil fora da cota: %s (%v)", raw, err)
	}
	snapshot, err := exec.CommandContext(t.Context(), ctl, "host-tuning").Output()
	if err != nil {
		t.Fatal(err)
	}
	var status struct {
		ResourceReport
		HostStatus
		ReserveMiB, StartBudgetMiB int
		ServiceMemoryMiB           map[string]float64
		GlobalChanges              bool
	}
	if err = json.Unmarshal(snapshot, &status); err != nil {
		t.Fatal(err)
	}
	if status.GlobalChanges || status.ReserveMiB != 512 || status.MemoryMiB != m || status.StartBudgetMiB != status.StartBudget() || status.HubRSSMiB == nil || *status.HubRSSMiB <= 0 {
		t.Fatal(string(snapshot))
	}
	t.Logf("Arch guest %d MiB, Hub RSS %.1f MiB, host reserve %d MiB, available %d MiB, start budget %d MiB, visible service charges %v", m, *status.HubRSSMiB, status.ReserveMiB, status.AvailableMiB, status.StartBudgetMiB, status.ServiceMemoryMiB)
	if m == 1536 {
		raw, err := exec.CommandContext(t.Context(), ctl, "host-audit", "-json").Output()
		if err != nil {
			t.Fatal(err)
		}
		var report struct {
			PackagesRead, StartupRead, RuntimeRead bool
			Groups, Storage, Timers                []json.RawMessage
			Notes                                  []string
		}
		if err = json.Unmarshal(raw, &report); err != nil {
			t.Fatal(err)
		}
		if !report.PackagesRead || !report.StartupRead || !report.RuntimeRead || len(report.Groups) < 6 || len(report.Storage) < 3 {
			t.Fatal(string(raw))
		}
		t.Logf("Read-only Arch audit: %d categories, %d timers, %d storage paths, notes %v", len(report.Groups), len(report.Timers), len(report.Storage), report.Notes)
	}
	checkGuestPlan(t, r, m, c)
}

func TestGuestPlans(t *testing.T) {
	for _, v := range [][2]int{{1536, 75}, {2048, 150}} {
		m, c := v[0], v[1]
		checkGuestPlan(t, ResourceReport{Hardware: Hardware{MemoryMiB: m, CPUPercent: c}, AvailableMiB: m - 64, GameBudgetMiB: m - 512}, m, c)
	}
}

func checkGuestPlan(t *testing.T, r ResourceReport, m, c int) {
	t.Helper()
	if r.GameBudgetMiB != m-512 || r.CheckStart(m-511, c) == nil || r.CheckStart(512, c+1) == nil || r.CheckStart(1024, c) != nil {
		t.Fatal(r)
	}
	s := fixtureStore(t)
	beta := s.Entries["beta"].Server
	if _, err := s.TuneSession("alpha", r.Hardware, Parallel, r.GameBudgetMiB, ""); err == nil {
		t.Fatal("parallel overcommit")
	}
	p, err := s.TuneSession("alpha", r.Hardware, Exclusive, r.GameBudgetMiB, "")
	if err != nil || p.Confirm == "" || p.After.Limit != m-512 || p.After.Heap != m-1024 || p.After.CPU != c {
		t.Fatal(p, err)
	}
	a, err := s.TuneSession("alpha", r.Hardware, Exclusive, r.GameBudgetMiB, p.Confirm)
	if err != nil || !a.Applied || s.Entries["alpha"].Server != p.After || s.Entries["beta"].Server != beta {
		t.Fatal(a, err)
	}
	t.Logf("applied heap=%d limit=%d cpu=%d", a.After.Heap, a.After.Limit, a.After.CPU)
}
