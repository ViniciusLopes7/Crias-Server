package systembus

import (
	"bytes"
	"context"
	"encoding/binary"
	"github.com/godbus/dbus/v5"
	"testing"
)

type fixtureManager struct{ t *testing.T }

func (m fixtureManager) CallWithContext(ctx context.Context, method string, flags dbus.Flags, args ...any) *dbus.Call {
	names := args[0].([]string)
	if method != managerName+".Manager.ListUnitsByNames" || names[1] != "minecraft@the-nest.service" {
		m.t.Fatal(method, names)
	}
	rows := []unitRow{{Name: names[1], Load: "loaded", Active: "active", Sub: "running", Path: "/unit/b", JobPath: "/"}, {Name: names[0], Load: "not-found", Active: "inactive", Sub: "dead", Path: "/unit/a", JobPath: "/"}}
	msg := dbus.Message{Type: dbus.TypeMethodReply, Headers: map[dbus.HeaderField]dbus.Variant{dbus.FieldReplySerial: dbus.MakeVariant(uint32(1)), dbus.FieldSignature: dbus.MakeVariant(dbus.SignatureOf(rows))}, Body: []any{rows}}
	var buf bytes.Buffer
	if err := msg.EncodeTo(&buf, binary.LittleEndian); err != nil {
		m.t.Fatal(err)
	}
	decoded, err := dbus.DecodeMessage(&buf)
	if err != nil {
		m.t.Fatal(err)
	}
	return &dbus.Call{Body: decoded.Body}
}
func TestManagerWire(t *testing.T) {
	rows, err := queryUnits(context.Background(), fixtureManager{t}, []string{"minecraft@alpha.service", "minecraft@the-nest.service", "minecraft@beta.service"})
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 3 || rows[0].Load != "not-found" || rows[1].Active != "active" || rows[2].Load != "desconhecido" {
		t.Fatal(rows)
	}
}
