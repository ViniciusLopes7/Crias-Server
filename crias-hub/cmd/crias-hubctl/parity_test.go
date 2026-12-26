package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strings"
	"testing"
)

// Freeze the 18 original management operations and check the real Go dispatcher.
func TestParityInventory(t *testing.T) {
	routes := map[string]string{
		"start": "game-service", "stop": "game-service", "restart": "game-service", "status": "service-status",
		"logs": "logs", "console": "console", "chunky": "chunky", "memory": "game-tune", "files": "files",
		"setup-files": "setup-files", "voicechat": "voice-status", "setup-console": "setup-console",
		"monitor": "monitor", "health": "health", "backup": "backup", "setup-cron": "backup-timers",
		"reconfigure-hardware": "game-tune", "hardware-report": "hardware-report",
	}
	f, err := parser.ParseFile(token.NewFileSet(), "main.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	commands := map[string]bool{}
	ast.Inspect(f, func(n ast.Node) bool {
		sw, ok := n.(*ast.SwitchStmt)
		if !ok {
			return true
		}
		id, ok := sw.Tag.(*ast.Ident)
		if !ok || id.Name != "action" {
			return false
		}
		for _, c := range sw.Body.List {
			for _, v := range c.(*ast.CaseClause).List {
				if l, ok := v.(*ast.BasicLit); ok {
					commands[strings.Trim(l.Value, "\"")] = true
				}
			}
		}
		return false
	})
	doc, e := os.ReadFile("../../../docs/hub-paridade.md")
	if e != nil && !os.IsNotExist(e) {
		t.Fatal(e)
	}
	for old, cmd := range routes {
		if !commands[cmd] {
			t.Errorf("%s missing %s", old, cmd)
		}
		if e == nil && strings.Count(string(doc), "\n| "+old+" |") != 1 {
			t.Error(old)
		}
	}
	for name := range commands {
		if strings.HasPrefix(name, "admin-") {
			t.Error(name)
		}
	}
}
