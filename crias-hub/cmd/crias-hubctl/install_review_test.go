package main

import (
	"strings"
	"testing"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
)

func TestInstallReviewSeparatesPendingAndApplied(t *testing.T) {
	w := firstWizard{root: "/tmp/hub", done: []string{"host-zram"}}
	w.recordMissing(plan{Missing: []string{"java", "unzip"}})
	w.note("Somente prévia")
	s := strings.Join(w.reviewLines("Minecraft", "games", []string{"pack", "abc"}, instances.ResourceReport{}), "\n")
	pending, done, ok := strings.Cut(s, "Etapas concluídas")
	if !ok || !strings.Contains(pending, "java, unzip") || !strings.Contains(pending, "Somente prévia") || !strings.Contains(pending, "/tmp/hub/games") || !strings.Contains(done, "ZRAM") || strings.Contains(done, "java") {
		t.Fatal(s)
	}
}
