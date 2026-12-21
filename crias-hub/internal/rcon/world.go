package rcon

import (
	"context"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/worldzip"
	"io"
)

func writeWorld(ctx context.Context, dir, world string, dst io.Writer) error {
	return (worldzip.Layout{World: world}).Write(ctx, dir, dst)
}
func (b Backup) publish(ctx context.Context, path, world string) (string, error) {
	return (worldzip.Vault{Dir: b.Dir, Output: b.Output, Keep: b.Keep}).Publish(ctx, path, world, false)
}

func Restore(ctx context.Context, src, world, hash, dest string, apply bool) (worldzip.RestoreReport, error) {
	return (worldzip.Layout{World: world}).Restore(ctx, src, hash, dest, apply)
}
