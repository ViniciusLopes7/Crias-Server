package instances

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
)

type volume struct {
	dev  uint64
	free int64
}

func volumeAt(dir string) (volume, error) {
	var st syscall.Stat_t
	var disk syscall.Statfs_t
	if err := syscall.Stat(dir, &st); err != nil {
		return volume{}, err
	}
	if err := syscall.Statfs(dir, &disk); err != nil {
		return volume{}, err
	}
	return volume{uint64(st.Dev), int64(disk.Bavail) * int64(disk.Bsize)}, nil
}

func spaceLines(store, temp volume, backup, carried, build, archive int64) []string {
	// During import the unpacked game and its snapshot coexist. During
	// publication the temporary candidate, backup and new generation coexist.
	candidate := carried + build
	staging := max(2*build+archive, candidate)
	persistent := backup + candidate
	line := func(label string, need, free int64) string {
		status := "≈"
		if need > free {
			status = "INSUF. para"
		}
		return fmt.Sprintf("%s %s %.0f MiB | livres %.0f MiB", label, status, float64(need)/(1<<20), float64(free)/(1<<20))
	}
	if store.dev == temp.dev {
		return []string{line("Pico conjunto", max(staging, persistent+candidate), min(store.free, temp.free))}
	}
	return []string{line("Instância", persistent, store.free), line("Temporários", staging, temp.free)}
}

// Check actual logical bytes again immediately before copying. Free space
// can still change concurrently, so snapshot publication remains atomic.
func checkCopySpace(ctx context.Context, src, dst string) error {
	v, err := volumeAt(dst)
	if err != nil {
		return err
	}
	return filepath.WalkDir(src, func(path string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if d.IsDir() {
			return nil
		}
		info, e := d.Info()
		if e != nil {
			return e
		}
		v.free -= info.Size()
		if v.free < 0 {
			return fmt.Errorf("espaço insuficiente para copiar a geração em %s", dst)
		}
		return nil
	})
}

func previewSpace(root, file string, backup, carried, build int64) ([]string, error) {
	store, e := volumeAt(root)
	if e != nil {
		return nil, e
	}
	temp, e := volumeAt(os.TempDir())
	if e != nil {
		return nil, e
	}
	var archive int64
	if file != "" {
		info, e := os.Stat(file)
		if e != nil {
			return nil, e
		}
		archive = info.Size()
	}
	return spaceLines(store, temp, backup, carried, build, archive), nil
}
