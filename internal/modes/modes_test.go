package modes

import "testing"

// Every mode is defined once in modeDefs; the constructors and the CLI
// commands must agree with that table and with the pre-consolidation
// report text.
func TestModeConstructorsMatchTable(t *testing.T) {
	runtime := []struct {
		idx  int
		make func(string) (RuntimeModeReport, error)
	}{
		{modeRemote, RemoteMode},
		{modeSSH, SSHMode},
		{modeTeleport, TeleportMode},
	}
	for _, tc := range runtime {
		report, err := tc.make("host1")
		if err != nil {
			t.Fatalf("mode %s: %v", modeDefs[tc.idx].mode, err)
		}
		want := modeDefs[tc.idx].runtimeReport("host1")
		if report != want {
			t.Errorf("mode %s: got %+v, want %+v", modeDefs[tc.idx].mode, report, want)
		}
		if !report.Connected {
			t.Errorf("mode %s: Connected = false, want true", report.Mode)
		}
	}
	direct := []struct {
		idx  int
		make func(string) (DirectModeReport, error)
	}{
		{modeDirect, DirectConnect},
		{modeDeepLink, DeepLink},
	}
	for _, tc := range direct {
		report, err := tc.make("host1")
		if err != nil {
			t.Fatalf("mode %s: %v", modeDefs[tc.idx].mode, err)
		}
		want := modeDefs[tc.idx].directReport("host1")
		if report != want {
			t.Errorf("mode %s: got %+v, want %+v", modeDefs[tc.idx].mode, report, want)
		}
		if !report.Active || report.Target != "host1" {
			t.Errorf("mode %s: got %+v, want active target host1", report.Mode, report)
		}
	}
}

func TestModeReportText(t *testing.T) {
	cases := []struct {
		run  func(string) (string, error)
		want string
	}{
		{func(s string) (string, error) { r, err := RemoteMode(s); return r.AsText(), err },
			"mode=remote\nconnected=true\ndetail=Remote control placeholder prepared for host1"},
		{func(s string) (string, error) { r, err := SSHMode(s); return r.AsText(), err },
			"mode=ssh\nconnected=true\ndetail=SSH proxy placeholder prepared for host1"},
		{func(s string) (string, error) { r, err := TeleportMode(s); return r.AsText(), err },
			"mode=teleport\nconnected=true\ndetail=Teleport resume/create placeholder prepared for host1"},
		{func(s string) (string, error) { r, err := DirectConnect(s); return r.AsText(), err },
			"mode=direct-connect\ntarget=host1\nactive=true"},
		{func(s string) (string, error) { r, err := DeepLink(s); return r.AsText(), err },
			"mode=deep-link\ntarget=host1\nactive=true"},
	}
	for _, tc := range cases {
		got, err := tc.run("host1")
		if err != nil {
			t.Fatal(err)
		}
		if got != tc.want {
			t.Errorf("got %q, want %q", got, tc.want)
		}
	}
}

func TestCommandsCoverEveryModeOnce(t *testing.T) {
	cmds := Commands()
	if len(cmds) != len(modeDefs) {
		t.Fatalf("Commands() = %d, modeDefs = %d", len(cmds), len(modeDefs))
	}
	seen := map[string]bool{}
	for i, cmd := range cmds {
		def := modeDefs[i]
		if cmd.Use != def.use || cmd.Short != def.short {
			t.Errorf("command %d: got %q/%q, want %q/%q", i, cmd.Use, cmd.Short, def.use, def.short)
		}
		if seen[cmd.Use] {
			t.Errorf("duplicate command %q", cmd.Use)
		}
		seen[cmd.Use] = true
		text, err := cmd.Run("host1")
		if err != nil {
			t.Fatalf("command %q: %v", cmd.Use, err)
		}
		var want string
		if def.kind == directMode {
			want = def.directReport("host1").AsText()
		} else {
			want = def.runtimeReport("host1").AsText()
		}
		if text != want {
			t.Errorf("command %q: got %q, want %q", cmd.Use, text, want)
		}
	}
}
