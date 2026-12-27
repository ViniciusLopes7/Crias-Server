package instances

import (
	"testing"
	"testing/fstest"
)

func TestHostSignals(t *testing.T) {
	m := fstest.MapFS{"proc/pressure/memory": {Data: []byte("some avg10=3.14 avg60=2.44\nfull avg10=0.11\n")}, "sys/class/thermal/thermal_zone0/temp": {Data: []byte("52000")}, "sys/class/thermal/thermal_zone0/type": {Data: []byte("acpitz")}}
	h := HostSignals(m)
	if h.MemoryPressure10 == nil || *h.MemoryPressure10 != 3.14 || h.HottestSensorC == nil || *h.HottestSensorC != 52 {
		t.Fatal(h)
	}
	for _, v := range []string{"NaN", "-1", "101", "Inf", ""} {
		m["proc/pressure/memory"].Data = []byte("some avg10=" + v)
		if HostSignals(m).MemoryPressure10 != nil {
			t.Fatal(v)
		}
	}
	if HostSignals(fstest.MapFS{}).HottestSensorC != nil {
		t.Fatal("unavailable")
	}
}
