package instances

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

func BenchmarkIntegrity(b *testing.B) {
	dir := b.TempDir()
	data := make([]byte, 4096)
	for i := 0; i < 512; i++ {
		if err := os.WriteFile(filepath.Join(dir, strconv.Itoa(i)), data, 0600); err != nil {
			b.Fatal(err)
		}
	}
	b.SetBytes(512 * 4096)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := tree(dir, ""); err != nil {
			b.Fatal(err)
		}
	}
}
