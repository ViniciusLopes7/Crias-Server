package instances

import "testing"

func TestConfigureIsolation(t *testing.T) {
	s := fixtureStore(t)
	old := s.Entries["alpha"].Server
	beta := s.Entries["beta"].Server
	token := makeBackup(t, s)
	for _, change := range []func(*Server){
		func(v *Server) { v.ID = "beta" },
		func(v *Server) { v.World = "another" },
		func(v *Server) { v.Game++ },
		func(v *Server) { v.CPU = 0 },
		func(v *Server) { v.Limit = v.Heap },
	} {
		bad := old
		change(&bad)
		if err := s.Configure(old, bad); err == nil || s.Entries["alpha"].Server != old {
			t.Fatal(bad)
		}
	}
	next := old
	next.Name = "Novo"
	next.Heap = 1536
	next.JavaMajor = 17
	if err := s.Configure(old, next); err != nil {
		t.Fatal(err)
	}
	if err := s.Configure(old, old); err == nil {
		t.Fatal("stale settings")
	}
	s.Close()
	reopened, err := Open(s.root)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	if _, err = reopened.Snapshot("restore", "alpha", "", token, nil); err != nil {
		t.Fatal(err)
	}
	if reopened.Entries["alpha"].Server != next || reopened.Entries["beta"].Server != beta {
		t.Fatal("profile drift")
	}
}
