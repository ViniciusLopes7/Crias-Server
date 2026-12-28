package main

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"
	"syscall"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/safefs"
)

const (
	tuningState = "/run/crias-hub-tuning.json"
	governorDir = "sys/devices/system/cpu/cpufreq/"
	swapKnob    = "proc/sys/vm/swappiness"
)

var physicalDisk = regexp.MustCompile(`^(sd[a-z]+|nvme[0-9]+n[0-9]+)$`)
var cpuKnob = regexp.MustCompile(`^sys/devices/system/cpu/cpufreq/policy[0-9]+/scaling_governor$`)
var diskKnob = regexp.MustCompile(`^sys/block/(sd[a-z]+|nvme[0-9]+n[0-9]+)/queue/scheduler$`)

type hostChange struct {
	File, Before, After, Device string
	PreviousEPP                 string `json:",omitempty"`
}
type runtimePlan struct {
	Boot     string
	Changes  []hostChange
	Rollback bool
	Confirm  string
	Applied  bool
}

func (p *runtimePlan) seal() {
	p.Confirm = ""
	b, _ := json.Marshal(p)
	p.Confirm = fmt.Sprintf("%x", sha256.Sum256(b))
}
func readSetting(root fs.FS, file string) string {
	b, err := fs.ReadFile(root, file)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}
func diskType(root fs.FS, name string) string {
	if !physicalDisk.MatchString(name) {
		return "unknown"
	}
	switch readSetting(root, "sys/block/"+name+"/queue/rotational") {
	case "1":
		return "HDD"
	case "0":
		if strings.HasPrefix(name, "nvme") {
			return "NVMe"
		}
		return "SSD"
	}
	return "unknown"
}
func currentValue(root fs.FS, file string) string {
	v := readSetting(root, file)
	if diskKnob.MatchString(file) {
		for _, s := range strings.Fields(v) {
			if strings.HasPrefix(s, "[") && strings.HasSuffix(s, "]") {
				return strings.Trim(s, "[]")
			}
		}
		return ""
	}
	return v
}

// Bind the plan to this boot and the selected hardware, including hotplug.
func deviceID(root fs.FS, file string) string {
	switch {
	case cpuKnob.MatchString(file):
		dir := path.Dir(file)
		driver, cores := readSetting(root, dir+"/scaling_driver"), readSetting(root, dir+"/related_cpus")
		if driver != "" && cores != "" {
			return driver + ":" + cores
		}
	case diskKnob.MatchString(file):
		return readSetting(root, path.Dir(path.Dir(file))+"/diskseq")
	case file == swapKnob:
		return "vm"
	}
	return ""
}
func planRuntime(root fs.FS, cpu, disk string, zram bool) (runtimePlan, error) {
	p := runtimePlan{Boot: readSetting(root, "proc/sys/kernel/random/boot_id")}
	if p.Boot == "" {
		return p, errors.New("identificação da inicialização ausente")
	}
	add := func(file, target string) error {
		c := hostChange{File: file, Before: currentValue(root, file), After: target, Device: deviceID(root, file)}
		if c.Before == "" || c.Device == "" {
			return fmt.Errorf("estado indisponível em %s", file)
		}
		if c.Before == target {
			return nil
		}
		if cpuKnob.MatchString(file) {
			dir := path.Dir(file)
			governors := strings.Fields(readSetting(root, dir+"/scaling_available_governors"))
			if !slices.Contains(governors, target) || !slices.Contains(governors, c.Before) || c.Before == "userspace" {
				return fmt.Errorf("troca de governador indisponível em %s", dir)
			}
			c.PreviousEPP = readSetting(root, dir+"/energy_performance_preference")
		}
		p.Changes = append(p.Changes, c)
		return nil
	}
	if cpu != "" {
		if !slices.Contains([]string{"performance", "powersave", "schedutil", "ondemand"}, cpu) {
			return p, errors.New("governador inválido")
		}
		names, _ := fs.Glob(root, governorDir+"policy*/scaling_governor")
		if len(names) == 0 {
			return p, errors.New("políticas de CPU indisponíveis")
		}
		for _, file := range names {
			if err := add(file, cpu); err != nil {
				return p, err
			}
		}
	}
	if disk != "" {
		target, e := diskTarget(root, disk)
		if e != nil {
			return p, e
		}
		file := "sys/block/" + disk + "/queue/scheduler"
		if err := add(file, target); err != nil {
			return p, err
		}
	}
	if zram {
		h := inspectHost(root, instances.ResourceReport{})
		if !h.ZramOnly || h.Swappiness == nil {
			return p, errors.New("requer swap ativa exclusivamente em ZRAM")
		}
		if *h.Swappiness < 100 {
			if err := add(swapKnob, "100"); err != nil {
				return p, err
			}
		}
	}
	if len(p.Changes) == 0 {
		return p, errors.New("nenhum ajuste necessário")
	}
	p.seal()
	return p, nil
}

type settingWriter func(file, value string) error

func writeSetting(file, value string) error {
	f, err := os.OpenFile("/"+file, os.O_WRONLY|syscall.O_NOFOLLOW, 0)
	if err != nil {
		return err
	}
	_, err = f.WriteString(value + "\n")
	return errors.Join(err, f.Close())
}

// Refuse drift before starting a batch and again immediately before each write.
func checkSetting(root fs.FS, c hostChange, undo bool) error {
	if c.Device == "" || deviceID(root, c.File) != c.Device {
		return fmt.Errorf("dispositivo alterado em %s", c.File)
	}
	current := currentValue(root, c.File)
	if current != c.Before && (!undo || current != c.After) {
		return fmt.Errorf("valor externo em %s, revise antes de continuar", c.File)
	}
	if c.File == swapKnob && !undo && !inspectHost(root, instances.ResourceReport{}).ZramOnly {
		return errors.New("swap ativa mudou")
	}
	if c.PreviousEPP != "" && cpuKnob.MatchString(c.File) {
		epp := readSetting(root, path.Dir(c.File)+"/energy_performance_preference")
		if epp != c.PreviousEPP && !(undo && c.After == "performance" && epp == "performance") {
			return fmt.Errorf("preferência energética externa em %s", c.File)
		}
	}
	return nil
}

func changeSetting(root fs.FS, c hostChange, undo bool, write settingWriter) error {
	if err := checkSetting(root, c, undo); err != nil {
		return err
	}
	to := c.After
	if undo {
		to = c.Before
	}
	if currentValue(root, c.File) != to {
		if err := write(c.File, to); err != nil {
			return err
		}
	}
	if currentValue(root, c.File) != to {
		return fmt.Errorf("alteração não confirmada em %s", c.File)
	}
	if undo && c.PreviousEPP != "" && cpuKnob.MatchString(c.File) {
		file := path.Dir(c.File) + "/energy_performance_preference"
		if readSetting(root, file) != c.PreviousEPP {
			if err := write(file, c.PreviousEPP); err != nil {
				return err
			}
			if readSetting(root, file) != c.PreviousEPP {
				return errors.New("preferência energética não restaurada")
			}
		}
	}
	return nil
}

// The journal is root-owned in /run, published before the first kernel write.
// Its lifetime matches these volatile settings. Never replace a pending plan.
func saveRuntime(file string, p runtimePlan) error {
	f, err := os.CreateTemp(path.Dir(file), ".crias-runtime-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = json.NewEncoder(f).Encode(p)
	if err == nil {
		err = f.Sync()
	}
	if err = errors.Join(err, f.Close()); err != nil {
		return err
	}
	return os.Link(f.Name(), file)
}
func rollbackPlan(root fs.FS, file string) (runtimePlan, error) {
	var p runtimePlan
	data, err := safefs.Local(file, 1<<20)
	if err != nil {
		return p, err
	}
	if err = json.Unmarshal(data, &p); err != nil {
		return p, err
	}
	token := p.Confirm
	p.seal()
	if p.Boot == "" || p.Boot != readSetting(root, "proc/sys/kernel/random/boot_id") || p.Confirm != token || p.Rollback || p.Applied || len(p.Changes) == 0 {
		return p, errors.New("registro de ajuste inválido ou de outra inicialização")
	}
	p.Rollback = true
	p.seal()
	return p, nil
}
func applyRuntime(root fs.FS, file string, p runtimePlan, token string, write settingWriter) error {
	p.seal()
	if token != p.Confirm || p.Boot == "" || p.Boot != readSetting(root, "proc/sys/kernel/random/boot_id") {
		return errors.New("prévia divergente, recalcule o plano")
	}
	for _, c := range p.Changes {
		if err := checkSetting(root, c, p.Rollback); err != nil {
			return err
		}
	}
	if p.Rollback {
		for i := len(p.Changes) - 1; i >= 0; i-- {
			if err := changeSetting(root, p.Changes[i], true, write); err != nil {
				return err
			}
		}
		return os.Remove(file)
	}
	if err := saveRuntime(file, p); err != nil {
		return fmt.Errorf("não foi possível reservar o ajuste, confira -rollback: %w", err)
	}
	for i, c := range p.Changes {
		if err := changeSetting(root, c, false, write); err != nil {
			// Restore independent settings even if a different device disappeared.
			var undo error
			for j := i; j >= 0; j-- {
				undo = errors.Join(undo, changeSetting(root, p.Changes[j], true, write))
			}
			if undo != nil {
				return errors.Join(err, fmt.Errorf("reversão incompleta, confira -rollback: %w", undo))
			}
			return errors.Join(err, os.Remove(file))
		}
	}
	return nil
}

func runtimeTuning(args []string) error {
	flags := flag.NewFlagSet("host-tuning", flag.ContinueOnError)
	profile := flags.String("profile", "", "eco, balanced ou performance")
	cpu := flags.String("cpu", "", "schedutil, ondemand, powersave ou performance")
	disk := flags.String("disk", "", "disco interno, por exemplo sda ou nvme0n1")
	zram := flags.Bool("zram", false, "ajustar swappiness somente com ZRAM exclusiva")
	undo := flags.Bool("rollback", false, "restaurar ajuste desta inicialização")
	token := flags.String("confirm", "", "confirmação da prévia")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *profile != "" {
		if *cpu != "" {
			return errors.New("escolha -profile ou -cpu")
		}
		*cpu = instances.ProfileGovernor(*profile)
		if *cpu == "" {
			return errors.New("perfil inválido")
		}
	}
	if flags.NArg() != 0 || *undo == (*cpu != "" || *disk != "" || *zram) {
		return errors.New("selecione -cpu, -disk ou -zram, ou use apenas -rollback")
	}
	if *undo || *token != "" {
		if os.Geteuid() != 0 || os.Getuid() != 0 {
			return errors.New("use root para confirmar ou consultar a reversão")
		}
		if err := safefs.SafeDir("/run", false); err != nil {
			return err
		}
		lock, err := lockHost()
		if err != nil {
			return err
		}
		defer lock.Close()
	}
	root := os.DirFS("/")
	var p runtimePlan
	var err error
	if *undo {
		p, err = rollbackPlan(root, tuningState)
	} else {
		if _, e := os.Lstat(tuningState); !os.IsNotExist(e) {
			return errors.New("confira o ajuste pendente com -rollback")
		}
		p, err = planRuntime(root, *cpu, *disk, *zram)
	}
	if err != nil {
		return err
	}
	if *token != "" {
		if err = applyRuntime(root, tuningState, p, *token, writeSetting); err != nil {
			return err
		}
		p.Applied = true
		p.Confirm = ""
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(p)
}

func diskTarget(root fs.FS, disk string) (string, error) {
	target := map[string]string{"HDD": "bfq", "SSD": "mq-deadline", "NVMe": "none"}[diskType(root, disk)]
	file := "sys/block/" + disk + "/queue/scheduler"
	if target == "" || readSetting(root, "sys/block/"+disk+"/removable") != "0" {
		return "", errors.New("selecione disco interno sd ou nvme com tipo conhecido")
	}
	options := strings.Fields(strings.NewReplacer("[", "", "]", "").Replace(readSetting(root, file)))
	if !slices.Contains(options, target) {
		return "", fmt.Errorf("%s indisponível em %s", target, disk)
	}

	return target, nil
}

func eligibleDisks(root fs.FS, hw hostTuningReport) map[string]string {
	choices := map[string]string{}
	for disk, current := range hw.Schedulers {
		if target, e := diskTarget(root, disk); e == nil && target != current {
			choices[disk] = current + " → " + target
		}
	}
	return choices
}
