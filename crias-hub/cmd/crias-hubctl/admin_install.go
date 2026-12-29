package main

import (
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/safefs"
)

// Only the system location is used in production. Tests exercise the same
// checks and coreutils operations under a private temporary directory.
type adminTarget struct {
	root, path string
	uid        uint32
}

func systemAdmin() adminTarget { return adminTarget{root: "/", path: adminController} }

func controllerDigest(path string) (string, error) {
	f, e := os.Open(path)
	if e != nil {
		return "", e
	}
	defer f.Close()
	h := sha256.New()
	if _, e = io.Copy(h, f); e != nil {
		return "", e
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}

var errAdminVersion = errors.New("outra versão do controlador já está instalada")

func (a adminTarget) status() (bool, error) {
	self, e := controllerDigest("/proc/self/exe")
	if e != nil {
		return false, e
	}
	return a.matches(self)
}

func (a adminTarget) matches(expected string) (bool, error) {
	for dir := filepath.Dir(a.path); ; dir = filepath.Dir(dir) {
		st, e := os.Lstat(dir)
		if e != nil {
			return false, e
		}
		if !st.IsDir() || st.Sys().(*syscall.Stat_t).Uid != a.uid || st.Mode().Perm()&0022 != 0 {
			return false, fmt.Errorf("diretório administrativo inseguro: %q", dir)
		}
		if dir == a.root {
			break
		}
		if dir == "/" {
			return false, errors.New("destino fora da raiz administrativa")
		}
	}
	st, e := os.Lstat(a.path)
	if os.IsNotExist(e) {
		return false, nil
	}
	if e != nil {
		return false, e
	}
	if !st.Mode().IsRegular() || st.Sys().(*syscall.Stat_t).Uid != a.uid || st.Mode()&(os.ModeSetuid|os.ModeSetgid|0022) != 0 || st.Mode().Perm()&0100 == 0 {
		return false, fmt.Errorf("controlador inseguro: %q", a.path)
	}
	other, e := controllerDigest(a.path)
	if e != nil {
		return false, e
	}
	if expected != other {
		return false, errAdminVersion
	}
	return true, nil
}

func (a adminTarget) install(run hostCommand) error {
	if ready, e := a.status(); e != nil || ready {
		return e
	}
	return a.publish(run, "")
}

func (a adminTarget) publish(run hostCommand, previous string) (err error) {
	sudo := func(args ...string) error {
		_, e := run(true, "/usr/bin/sudo", append([]string{"--"}, args...)...)
		return e
	}
	// Copy the running inode, never reopen an executable in the invoking
	// user's home. Stage in the protected directory, then publish without
	// replacement even if another installer has won the race.
	staged := a
	staged.path = filepath.Join(filepath.Dir(a.path), ".crias-hubctl-"+rand.Text())
	src := fmt.Sprintf("/proc/%d/exe", os.Getpid())
	defer func() {
		if _, e := os.Lstat(staged.path); !os.IsNotExist(e) {
			if e := sudo("/usr/bin/unlink", "--", staged.path); e != nil {
				err = errors.Join(err, fmt.Errorf("confira o temporário %q: %w", staged.path, e))
			}
		}
	}()
	if e := sudo("/usr/bin/install", "-T", "-m", "0755", "--", src, staged.path); e != nil {
		return e
	}
	if e := staged.verify(); e != nil {
		return e
	}
	if previous != "" {
		if e := sudo(staged.path, "native-promote", previous); e != nil {
			return e
		}
	} else if e := sudo("/usr/bin/ln", "-T", "--", staged.path, a.path); e != nil {
		return e
	}
	return a.verify()
}

func (a adminTarget) verify() error {
	ready, e := a.status()
	if e != nil {
		return e
	}
	if !ready {
		return errors.New("controlador ausente após cópia")
	}
	return nil
}

func (w *firstWizard) prepareAdmin(a adminTarget) bool {
	ready, err := a.status()
	if errors.Is(err, errAdminVersion) && w.root != "" {
		if old, e := previousController(w.root); e == nil {
			if ok, e := a.matches(old); e == nil && ok {
				return w.updateAdmin(a, old)
			}
		}
	}
	if err != nil {
		w.note(fmt.Sprintf("Limpeza e ajustes somente em prévia. Nenhum arquivo substituído. %v", err))
		return true
	}
	if ready {
		if amethystUI() {
			w.done = append(w.done, "Controlador administrativo já verificado.")
		} else {
			fmt.Println("Controlador administrativo já verificado.")
		}
		return true
	}
	digest, err := controllerDigest("/proc/self/exe")
	if err != nil {
		w.note(fmt.Sprintf("Controlador indisponível. %v", err))
		return true
	}
	switch reviewInput(w.ask, fmt.Sprintf("Preparação opcional para limpeza e ajustes do host\nDestino %q  |  root, modo 0755\nSHA-256 %s\n", a.path, digest), "Digite preparar para copiar com sudo ou Enter para manter somente prévias") {
	case "q":
		return false
	case "preparar":
		if err := a.install(w.run); err != nil {
			w.note(fmt.Sprintf("Confira a preparação administrativa antes de repetir. %v", err))
			return true
		}
		fmt.Println("Controlador administrativo instalado e verificado.")
		w.done = append(w.done, "controlador administrativo")
	}
	return true
}

// The system copy must match the immediate rollback image, not merely
// another binary with the same filename. Only the user reads the catalog.
func previousController(root string) (string, error) {
	if e := imageTransaction("native-verify", root, ".crias-native", "native", false, nil); e != nil {
		return "", e
	}
	link, e := os.Readlink(filepath.Join(root, "native"))
	if e != nil {
		return "", e
	}
	m := imageLink(".crias-native").FindStringSubmatch(link)
	if m == nil || m[2] == "none" {
		return "", errors.New("sem versão anterior")
	}
	store := filepath.Join(root, ".crias-native")
	active, e := controllerDigest(filepath.Join(store, m[1], "bin", controller))
	if e != nil {
		return "", e
	}
	self, e := controllerDigest("/proc/self/exe")
	if e != nil || active != self {
		return "", errors.New("reabra o controlador ativo")
	}
	if e = verifyTree(store, m[2]); e != nil {
		return "", e
	}
	previous := filepath.Join(store, m[2], "bin", controller)
	st, e := os.Lstat(previous)
	if e != nil || !st.Mode().IsRegular() {
		return "", errors.New("controlador anterior inválido")
	}
	return controllerDigest(previous)
}

func (w *firstWizard) updateAdmin(a adminTarget, old string) bool {
	next, e := controllerDigest("/proc/self/exe")
	if e != nil {
		fmt.Println(e)
		return true
	}
	switch reviewInput(w.ask, fmt.Sprintf("Controlador administrativo %q\nSHA-256 anterior %s\nSHA-256 ativo    %s\n", a.path, old, next), "Digite atualizar para substituir com sudo ou Enter para manter a versão anterior") {
	case "q":
		return false
	case "atualizar":
		verified, e := previousController(w.root)
		if e != nil || verified != old {
			fmt.Println("A instalação mudou, reabra o assistente.")
			return false
		}
		if e = a.publish(w.run, old); e != nil {
			w.note(fmt.Sprintf("Confira a versão administrativa antes de repetir. %v", e))
			return true
		}
		fmt.Println("Controlador administrativo atualizado e verificado.")
		w.done = append(w.done, "atualização do controlador administrativo")
	}
	return true
}

// Internal entry point run from the verified, root-owned staged copy.
// Never accept a source or destination path from the caller.
func adminReplace(args []string) error {
	if os.Getuid() != 0 || os.Geteuid() != 0 || len(args) != 1 {
		return errors.New("troca administrativa inválida")
	}
	exe, e := os.Executable()
	if e != nil {
		return e
	}
	lock, e := lockHost()
	if e != nil {
		return e
	}
	defer lock.Close()
	return systemAdmin().replace(exe, args[0])
}

func (a adminTarget) replace(exe, old string) error {
	if filepath.Dir(exe) != filepath.Dir(a.path) || !strings.HasPrefix(filepath.Base(exe), ".crias-hubctl-") {
		return errors.New("origem administrativa inválida")
	}
	staged := a
	staged.path = exe
	if e := staged.verify(); e != nil {
		return e
	}
	ok, e := a.matches(old)
	if e != nil {
		return e
	}
	if !ok {
		return errors.New("controlador anterior ausente")
	}
	if e = os.Rename(exe, a.path); e != nil {
		return e
	}
	return safefs.SyncDir(filepath.Dir(a.path))
}
