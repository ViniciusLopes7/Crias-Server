package main

import (
	"bytes"
	"crypto/sha256"
	wire "encoding/binary"
	"testing"
)

func TestInstallerEnvelope(t *testing.T) {
	raw := []byte("release")
	hash := sha256.Sum256(raw)
	data := wire.BigEndian.AppendUint64(append([]byte("elf"), raw...), uint64(len(raw)))
	data = append(data, hash[:]...)
	if got, err := embeddedZIP(bytes.NewReader(data), int64(len(data))); err != nil || !bytes.Equal(got, raw) {
		t.Fatal(err)
	}
	for _, i := range []int{3, 10, len(data) - 1} {
		data[i] ^= 1
		if _, err := embeddedZIP(bytes.NewReader(data), int64(len(data))); err == nil {
			t.Fatal("corruption", i)
		}
		data[i] ^= 1
	}
	for i := range data {
		if _, err := embeddedZIP(bytes.NewReader(data[:i]), int64(i)); err == nil {
			t.Fatal("truncation", i)
		}
	}
}
