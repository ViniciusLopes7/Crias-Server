package instances

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

// A user preference shared by the launcher and the game panel. Never
// persist the dynamic MemAvailable reading or change kernel reservations.
func reservePath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil || !filepath.IsAbs(home) {
		return "", errors.New("HOME inválido para reserva")
	}
	return filepath.Join(home, ".config", "crias-hub", "reserve-mib"), nil
}

func readReserve() (int, error) {
	path, err := reservePath()
	if err != nil {
		return 0, err
	}
	f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if os.IsNotExist(err) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() > 16 {
		return 0, fmt.Errorf("reserva inválida em %s", path)
	}
	data, err := io.ReadAll(io.LimitReader(f, 17))
	n, e := strconv.ParseUint(strings.TrimSpace(string(data)), 10, 31)
	if err != nil || e != nil || n == 0 {
		return 0, fmt.Errorf("reserva inválida em %s", path)
	}
	return int(n), nil
}

// Zero restores automatic sizing. Recheck the reviewed hardware and
// previous preference while holding the writer lock.
func SaveReserve(before Hardware, value int) error {
	path, err := reservePath()
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err = os.MkdirAll(filepath.Dir(dir), 0700); err != nil {
		return err
	}
	if err = directory(dir); err != nil {
		return err
	}
	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer d.Close()
	if err = syscall.Flock(int(d.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return err
	}
	now, err := DetectHardware()
	if err != nil {
		return err
	}
	if now != before {
		return errors.New("recursos mudaram, revise novamente")
	}
	if value == 0 {
		if err = os.Remove(path); err != nil && !os.IsNotExist(err) {
			return err
		}
		return d.Sync()
	}
	if value < now.BaseReserve() || value > now.MemoryMiB-1024 {
		return errors.New("reserva fora da faixa permitida")
	}
	tmp, err := os.CreateTemp(dir, ".reserve-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err = fmt.Fprintln(tmp, value); err == nil {
		err = tmp.Sync()
	}
	closeErr := tmp.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if err = os.Rename(tmp.Name(), path); err != nil {
		return err
	}
	return d.Sync()
}
