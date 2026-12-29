package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"golang.org/x/term"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/journal"
)

func manage(args []string) error {
	if os.Geteuid() == 0 || len(args) < 2 {
		return errors.New("use sem root: --instances PASTA list|profile|tune|import|install|install-native|update-native|versions|diagnose|storage|clean-temp|compact|prune|update|rollback|backup|archive|verify-zip|recover-zip|prune-zip|export|verify|recover|restore|path|unit|unit-profile|logs|services|service|host|session|live|setup")
	}
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGHUP, syscall.SIGTERM)
	defer cancel()
	if args[1] == "prune-zip" {
		if len(args) != 4 && !(len(args) == 6 && args[4] == "--confirm" && args[5] != "") {
			return errors.New("use prune-zip ID QUANTIDADE [--confirm CODIGO]")
		}
		n, err := strconv.Atoi(args[3])
		if err != nil {
			return err
		}
		confirm := ""
		if len(args) == 6 {
			confirm = args[5]
		}
		plan, err := instances.PruneVault(ctx, args[0], args[2], n, confirm)
		if err != nil {
			return err
		}
		return json.NewEncoder(os.Stdout).Encode(plan)
	}
	if args[1] == "recover-zip" || args[1] == "recover" {
		if len(args) != 4 {
			return errors.New("use recover PASTA SHA256")
		}
		recoverFn := instances.RecoverInto
		if args[1] == "recover-zip" {
			recoverFn = instances.RecoverArchive
		}
		key, err := recoverFn(ctx, args[0], args[2], args[3])
		if err == nil {
			fmt.Println(key)
		}
		return err
	}
	if args[1] == "verify-zip" || args[1] == "verify" {
		if len(args) != 3 {
			return errors.New("use --instances PASTA_EXPORTADA verify SHA256")
		}
		verifyFn := instances.VerifyExport
		if args[1] == "verify-zip" {
			verifyFn = instances.VerifyArchive
		}
		m, err := verifyFn(ctx, args[0], args[2])
		if err != nil {
			return err
		}
		return json.NewEncoder(os.Stdout).Encode(m)
	}
	s, e := instances.Open(args[0])
	if e != nil {
		return e
	}
	if args[1] == "logs" {
		// Do not hold the registry lock during a potentially indefinite follow.
		s.Close()
		if len(args) < 3 || len(args) > 4 || s.Entries[args[2]] == nil {
			return errors.New("use logs ID_CADASTRADO [recent|boot|alerts|follow]")
		}
		mode := "recent"
		if len(args) == 4 {
			mode = args[3]
		}
		return journal.Read(ctx, s.Entries[args[2]].Server.Unit(), mode, os.Stdout, os.Stderr)
	}
	defer s.Close()
	op := args[1]
	a := args[2:]
	var val string
	if (op == "switch" || op == "focus") && len(a) == 2 && s.Entries[a[1]] == nil {
		return fmt.Errorf("instância %q ausente • consulte hub list ou use hub install", a[1])
	}
	if len(s.Entries) == 0 && (op == "session" && len(a) == 1 || op == "live" && len(a) == 1 || op == "host" && len(a) == 0) {
		if !term.IsTerminal(int(os.Stdin.Fd())) || !term.IsTerminal(int(os.Stdout.Fd())) {
			return errors.New("nenhuma instância cadastrada • abra hub install em um terminal")
		}
		if op == "host" {
			a = []string{"auto"}
		}
		op = "setup"
	}
	switch {
	case op == "install" || op == "update":
		if len(a) > 0 && !strings.HasPrefix(a[0], "-") {
			return errors.New("sintaxe antiga desativada. Use live ou informe -mrpack, -pack-sha256, -sha256 e -accept-eula antes do perfil ou ID. Para atualizar, inclua -confirm GERAÇÃO")
		}
		val, e = nativePack(ctx, s, op+"-native", a)
	case op == "install-native" || op == "update-native":
		val, e = nativePack(ctx, s, op, a)
	case op == "service" && len(a) == 4 && a[2] == "--confirm" && s.Entries[a[1]] != nil:
		profile := s.Entries[a[1]].Server
		if a[0] != "stop" {
			var err error
			if profile, err = s.UnitProfile(a[1]); err != nil {
				return err
			}
		}
		report, err := instances.ControlService(ctx, profile, a[0], a[3])
		if err != nil {
			return err
		}
		return json.NewEncoder(os.Stdout).Encode(report)
	case op == "host" && len(a) == 0:
		f := s.Fleet(0)
		if err := f.Validate(); err != nil {
			return err
		}
		return live(ctx, &instances.Java{Store: s, Ctx: ctx}, f, nil, true, packScreen{}, "", false)
	case op == "services" && len(a) == 0:
		reports, err := instances.Units(ctx, s.Fleet(0).Servers)
		if err != nil {
			return err
		}
		return json.NewEncoder(os.Stdout).Encode(reports)
	case op == "diagnose" && len(a) == 1:
		checks, err := s.Diagnose(a[0])
		if err != nil {
			return err
		}
		return json.NewEncoder(os.Stdout).Encode(checks)
	case op == "tune" && (len(a) == 1 || len(a) == 3 && a[1] == "--confirm" && a[2] != ""):
		h, err := instances.DetectHardware()
		if err != nil {
			return err
		}
		confirm := ""
		if len(a) == 3 {
			confirm = a[2]
		}
		plan, err := s.Tune(a[0], h, confirm)
		if err != nil {
			return err
		}
		return json.NewEncoder(os.Stdout).Encode(plan)
	case op == "profile" && len(a) == 1:
		spec, err := s.Profile(a[0])
		if err != nil {
			return err
		}
		h, err := instances.DetectHardware()
		if err != nil {
			return err
		}
		if h.GameBudget() < 1024 {
			return fmt.Errorf("Minecraft exige 1024 MiB após a reserva do host, disponíveis %d MiB", h.GameBudget())
		}
		return json.NewEncoder(os.Stdout).Encode(fitProfile(spec, instances.Budget{Memory: h.GameBudget(), CPU: h.CPUPercent}))
	case (op == "clean-temp" || op == "compact") && (len(a) == 1 || len(a) == 3 && a[1] == "--confirm" && a[2] != ""):
		confirm := ""
		if len(a) == 3 {
			confirm = a[2]
		}
		if op == "compact" {
			plan, err := s.Compact(ctx, a[0], confirm)
			if err != nil {
				return err
			}
			return json.NewEncoder(os.Stdout).Encode(plan)
		}
		plan, err := s.Residuals(ctx, a[0], confirm)
		if err != nil {
			return err
		}
		return json.NewEncoder(os.Stdout).Encode(plan)
	case op == "prune" && (len(a) == 3 || len(a) == 5 && a[3] == "--confirm" && a[4] != ""):
		b, err := strconv.Atoi(a[1])
		if err != nil {
			return err
		}
		h, err := strconv.Atoi(a[2])
		if err != nil {
			return err
		}
		confirm := ""
		if len(a) == 5 {
			confirm = a[4]
		}
		plan, err := s.Prune(ctx, a[0], b, h, confirm)
		if err != nil {
			return err
		}
		return json.NewEncoder(os.Stdout).Encode(plan)
	case op == "storage" && len(a) == 1:
		inv, err := s.Inventory(ctx, a[0])
		if err != nil {
			return err
		}
		return json.NewEncoder(os.Stdout).Encode(inv)
	case op == "versions" && len(a) == 1 && s.Entries[a[0]] != nil:
		return json.NewEncoder(os.Stdout).Encode(s.Entries[a[0]])
	case op == "rollback" && len(a) == 3 && a[1] == "--confirm":
		val, e = s.Rollback(a[0], a[2])
	case op == "list" && len(a) == 0:
		return json.NewEncoder(os.Stdout).Encode(s)
	case (op == "unit" || op == "unit-profile") && len(a) == 1 && s.Entries[a[0]] != nil:
		profile, err := s.UnitProfile(a[0])
		if err != nil {
			return err
		}
		if op == "unit-profile" {
			return json.NewEncoder(os.Stdout).Encode(profile)
		}
		val = profile.UnitText()
	case op == "path" && len(a) == 1:
		val, e = s.Path(a[0])
	case op == "archive" && (len(a) == 2 || len(a) == 3 && a[2] != ""):
		token := ""
		if len(a) == 3 {
			token = a[2]
		}
		item, err := s.Archive(ctx, a[0], a[1], token)
		if err != nil {
			return err
		}
		return json.NewEncoder(os.Stdout).Encode(item)
	case op == "export" && (len(a) == 2 || len(a) == 3):
		token := ""
		if len(a) == 3 {
			token = a[2]
			if token == "" {
				return errors.New("token vazio")
			}
		}
		val, e = s.Export(ctx, a[0], a[1], token)
	case op == "backup" && len(a) == 1:
		val, e = s.Snapshot(op, a[0], "", "", nil)
	case op == "restore" && len(a) == 2:
		val, e = s.Snapshot(op, a[0], "", a[1], nil)
	case op == "import" && len(a) == 2:
		b, err := os.ReadFile(a[0])
		if err != nil {
			return err
		}
		var v instances.Server
		if err = json.Unmarshal(b, &v); err != nil {
			return err
		}
		val, e = s.Snapshot(op, v.ID, a[1], "", &instances.Entry{Server: v})
	case (op == "switch" || op == "focus") && len(a) == 2 && s.Entries[a[1]] != nil, op == "session" && len(a) == 1,
		op == "setup" && (len(a) == 1 || len(a) == 3),
		op == "live" && (len(a) == 1 || len(a) == 3 || len(a) == 4 && a[3] == "--accept-eula"):
		h, err := instances.DetectHardware()
		if err != nil {
			return err
		}
		mem, err := strconv.Atoi(a[0])
		if a[0] == "auto" {
			mem, err = h.GameBudget(), nil
		}
		if mem > h.GameBudget() {
			return fmt.Errorf("orçamento máximo %d MiB, use auto", h.GameBudget())
		}
		if err != nil || mem < 1024 {
			return fmt.Errorf("informe pelo menos 1024 MiB para Minecraft • orçamento do host %d MiB", h.GameBudget())
		}
		f := s.Fleet(mem)
		f.Budget.CPU = h.CPUPercent
		if err = f.Validate(); err != nil && (op == "session" || len(f.Servers) > 0) {
			return err
		}
		j := &instances.Java{Store: s, Ctx: ctx}
		if op != "session" {
			var proposal *instances.Proposal
			var wizard packScreen
			selected := ""
			if op == "switch" || op == "focus" {
				selected = a[1]
			} else if op == "setup" {
				wizard, err = setupScreen(a[1:])
				if err != nil {
					return err
				}
			} else if len(a) > 1 {
				proposal, err = s.Propose(a[1], a[2], len(a) == 4)
				if err != nil {
					return err
				}
			}
			return live(ctx, j, f, proposal, false, wizard, selected, op == "switch")
		}
		return session(ctx, j, f)
	default:
		return errors.New("argumentos inválidos")
	}
	if e == nil {
		fmt.Println(val)
	}
	return e
}
func session(ctx context.Context, j *instances.Java, f instances.Fleet) (err error) {
	defer func() { err = errors.Join(err, j.Close()) }()
	var ctrl instances.Controller
	var failed error
	lines := make(chan string)
	go func() {
		defer close(lines)
		scan := bufio.NewScanner(os.Stdin)
		for scan.Scan() {
			select {
			case lines <- scan.Text():
			case <-ctx.Done():
				return
			}
		}
	}()
	enc := json.NewEncoder(os.Stdout)
	timer := time.NewTimer(time.Hour)
	defer timer.Stop()
	for {
		var alarm <-chan time.Time
		if id, due := j.NextBackup(); id != "" {
			timer.Reset(time.Until(due))
			alarm = timer.C
		} else {
			timer.Stop()
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case now := <-alarm:
			if err := j.RunDue(now); err != nil {
				failed = fmt.Errorf("backup agendado: %w", err)
				fmt.Fprintln(os.Stderr, failed)
			}
		case line, ok := <-lines:
			if !ok || line == "quit" {
				return failed
			}
			a := strings.SplitN(strings.TrimSpace(line), " ", 3)
			var e error
			switch {
			case len(a) == 2 && (a[0] == "start" || a[0] == "parallel"):
				cpu := f.Budget.CPU
				f = j.Store.Fleet(f.Budget.Memory)
				f.Budget.CPU = min(f.Budget.CPU, cpu)
				if a[0] == "parallel" {
					f.Mode = instances.Parallel
				}
				e = ctrl.Apply(f, a[1], j)
			case len(a) == 3 && a[0] == "policy":
				e = j.SetPolicy(a[1], a[2])
				if e == nil {
					enc.Encode(j.Store.Entries[a[1]].Policy)
					continue
				}
			case line == "schedules":
				enc.Encode(j.Schedules())
				continue
			case len(a) == 3 && a[0] == "schedule":
				e = j.SetSchedule(a[1], a[2])
				if e == nil {
					enc.Encode(j.Schedules())
					continue
				}
			case len(a) == 2 && a[0] == "backup":
				var key string
				key, e = j.Backup(a[1])
				if e == nil {
					enc.Encode(map[string]string{"backup": key})
					continue
				}
			case len(a) == 2 && a[0] == "stop" && j.Store.Entries[a[1]] != nil:
				e = j.SaveStop(j.Store.Entries[a[1]].Server)
			case len(a) == 3 && a[0] == "console":
				e = j.Send(a[1], a[2])
			case len(a) == 2 && a[0] == "logs":
				var text string
				text, e = j.Logs(a[1])
				if e == nil {
					enc.Encode(text)
					continue
				}
			case len(a) == 2 && a[0] == "history" && j.Store.Entries[a[1]] != nil:
				enc.Encode(j.History(a[1]))
				continue
			case line == "metrics":
				enc.Encode(j.Usage())
				continue
			case line == "status":
			default:
				e = errors.New("comando inválido")
			}
			if e != nil {
				failed = errors.New("sessão com erros")
				enc.Encode(map[string]string{"error": e.Error()})
				continue
			}
			running, _ := j.Active()
			m := map[string]string{}
			for k := range running {
				m[k] = "running"
			}
			enc.Encode(m)
		}
	}
}
