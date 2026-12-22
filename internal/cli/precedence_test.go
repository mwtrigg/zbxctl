package cli

import (
	"fmt"
	"slices"
	"testing"
)

// Flag over context over default, through the real command: --dry-run previews even
// where the context runs, --apply (or --yes) runs even where the context is pinned
// to preview, both together preview, and with no flag the context decides (unset runs).
func TestPrecedenceFlagContextDefault(t *testing.T) {
	for _, c := range []struct {
		mode  string
		flags []string
		runs  bool
	}{
		{"", nil, true}, {"apply", nil, true}, {"dry-run", nil, false},
		{"", []string{"--dry-run"}, false}, {"", []string{"--check"}, false}, {"apply", []string{"--check"}, false}, {"dry-run", []string{"--apply", "--check"}, false}, {"apply", []string{"--dry-run"}, false}, {"dry-run", []string{"--dry-run"}, false},
		{"", []string{"--apply"}, true}, {"dry-run", []string{"--apply"}, true}, {"dry-run", []string{"--yes"}, true}, {"dry-run", []string{"-y"}, true},
		{"", []string{"--apply", "--dry-run"}, false}, {"dry-run", []string{"--apply", "--dry-run"}, false},
	} {
		t.Run(fmt.Sprintf("mode=%q flags=%v", c.mode, c.flags), func(t *testing.T) {
			defer resetBulkFlags()
			t.Setenv("ZBXCTL_MODE", c.mode)
			args := append([]string{"disable", "host", "web1", "--state-dir", t.TempDir()}, c.flags...)
			_, methods := runCLI(t, args...)
			if lastErr != nil {
				t.Fatalf("error: %v", lastErr)
			}
			if got := slices.Contains(methods, "host.update"); got != c.runs {
				t.Fatalf("host.update sent=%v, want %v (methods %v)", got, c.runs, methods)
			}
		})
	}
}

// The write tier still decides: a readonly (default-tier) context refuses a change, whether
// it would run or preview, and nothing is sent.
func TestReadonlyRefusesAChange(t *testing.T) {
	defer resetBulkFlags()
	for _, flags := range [][]string{nil, {"--dry-run"}, {"--apply"}} {
		f := &fakeZabbix{DefaultTier: true, Handler: func(c rpcCall) fakeReply { return fakeReply{Result: "[]"} }}
		_, err := runFake(t, f, append([]string{"create", "group", "--name", "G1"}, flags...)...)
		if err == nil || len(f.called("hostgroup.create")) != 0 {
			t.Fatalf("readonly must refuse a change (flags %v): err=%v", flags, err)
		}
	}
}

// A process started by the MCP server never runs a change without --apply, whatever the context says.
func TestMCPChildNeverAppliesByDefault(t *testing.T) {
	defer resetBulkFlags()
	for _, mode := range []string{"", "apply"} {
		t.Setenv("ZBXCTL_FROM_MCP", "1")
		t.Setenv("ZBXCTL_MODE", mode)
		f := &fakeZabbix{Handler: func(c rpcCall) fakeReply {
			if c.Method == "hostgroup.get" {
				return fakeReply{Result: "[]"}
			}
			return fakeReply{Result: `{"groupids":["50"]}`}
		}}
		if _, err := runFake(t, f, "create", "group", "--name", "G1"); err != nil || len(f.called("hostgroup.create")) != 0 {
			t.Fatalf("mode %q: an MCP child must preview by default: err=%v", mode, err)
		}
	}
}
