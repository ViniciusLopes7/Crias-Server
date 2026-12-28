package main

import (
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"syscall"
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

// Only an absent leaf is installable. Reject links, writable parents,
// alternate builds and special modes even if the file has matching bytes.
func (a adminTarget) status() (bool, error) {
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
	self, e := controllerDigest("/proc/self/exe")
	if e != nil {
		return false, e
	}
	other, e := controllerDigest(a.path)
	if e != nil {
		return false, e
	}
	if self != other {
		return false, errors.New("outra versão do controlador já está instalada")
	}
	return true, nil
}

func (a adminTarget) install(run hostCommand) (err error) {
	if ready, e := a.status(); e != nil || ready {
		return e
	}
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
	if e := sudo("/usr/bin/ln", "-T", "--", staged.path, a.path); e != nil {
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
	if err != nil {
		fmt.Println("Limpeza e ajustes somente em prévia. Nenhum arquivo substituído.", err)
		return true
	}
	if ready {
		fmt.Println("Controlador administrativo já verificado.")
		return true
	}
	digest, err := controllerDigest("/proc/self/exe")
	if err != nil {
		fmt.Println("Controlador indisponível.", err)
		return true
	}
	fmt.Printf("Preparação opcional para limpeza e ajustes do host\nDestino %q  |  root, modo 0755\nSHA-256 %s\n", a.path, digest)
	switch w.ask("Digite preparar para copiar com sudo ou Enter para manter somente prévias") {
	case "q":
		return false
	case "preparar":
		if err := a.install(w.run); err != nil {
			fmt.Println("Confira a preparação administrativa antes de repetir.", err)
			return true
		}
		fmt.Println("Controlador administrativo instalado e verificado.")
		w.done = append(w.done, "controlador administrativo")
	}
	return true
}
