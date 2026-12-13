package cli

import (
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

const (
	heartbeatID = "M5N7P9Q1R3S5"
	httpID      = "B2C4D6F8G1H3"
)

// updateRoutes answers the read of the monitor and the PATCH that changes it.
func updateRoutes(id, before, after string) map[string][]reply {
	return map[string][]reply{
		"GET /api/v1/monitors/" + id:   ok(before),
		"PATCH /api/v1/monitors/" + id: ok(after),
	}
}

// patches are the PATCH requests the fake Czar saw.
func patches(czar *fakeCzar) []request {
	var found []request
	for _, seen := range czar.requests {
		if seen.Method == http.MethodPatch {
			found = append(found, seen)
		}
	}

	return found
}

// The issue: send only the flags given, plus the stored type; never create's timeout_seconds.
func TestUpdateSendsOnlyTheGivenFieldsAndTheStoredType(t *testing.T) {
	cases := []struct {
		name string
		id   string
		args []string
		want map[string]any
	}{
		{"interval of a heartbeat", heartbeatID, []string{"--every", "1m"},
			map[string]any{"type": "heartbeat", "interval_seconds": float64(60)}},
		{"name only", heartbeatID, []string{"--name", "Nightly DB backup"},
			map[string]any{"type": "heartbeat", "name": "Nightly DB backup"}},
		{"interval and grace", heartbeatID, []string{"--every", "1h", "--grace", "10m"},
			map[string]any{"type": "heartbeat", "interval_seconds": float64(3600), "grace_seconds": float64(600)}},
		{"address of an http monitor", httpID, []string{"--url", "https://api.example.com/ready"},
			map[string]any{"type": "http", "url": "https://api.example.com/ready"}},
		{"interval of an http monitor", httpID, []string{"--every", "2m"},
			map[string]any{"type": "http", "interval_seconds": float64(120)}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			before := map[string]string{heartbeatID: "monitor_heartbeat", httpID: "monitor_http"}[tc.id]
			czar := newFakeCzar(t, updateRoutes(tc.id, before, before))

			run := runCLI(t, czar, options{}, append([]string{"monitors", "update", tc.id}, tc.args...)...)

			if run.code != 0 {
				t.Fatalf("exit %d: %s", run.code, run.stderr)
			}
			sent := patches(czar)
			if len(sent) != 1 {
				t.Fatalf("want 1 PATCH, got %d", len(sent))
			}
			if !reflect.DeepEqual(sent[0].Body, tc.want) {
				t.Errorf("body = %v, want %v", sent[0].Body, tc.want)
			}
			if sent[0].Path != "/api/v1/monitors/"+tc.id {
				t.Errorf("path = %s", sent[0].Path)
			}
		})
	}
}

// The issue's rules: every flag is checked before anything is sent. Lengths are in
// seconds as the API states them: interval 60-86400, grace 0-432000, name at most 255.
func TestUpdateAcceptsOnlyValidValues(t *testing.T) {
	cases := []struct {
		name    string
		id      string
		args    []string
		message string // empty means the value is accepted
		field   string // with an accepted value: the body field and its value
		value   any
	}{
		{"interval 59s", heartbeatID, []string{"--every", "59s"}, `--every must be from 60s to 1d; got "59s"`, "", nil},
		{"interval 60s", heartbeatID, []string{"--every", "60s"}, "", "interval_seconds", float64(60)},
		{"interval 1d", heartbeatID, []string{"--every", "1d"}, "", "interval_seconds", float64(86400)},
		{"interval 1d and 1s", heartbeatID, []string{"--every", "86401s"}, `--every must be from 60s to 1d; got "86401s"`, "", nil},
		{"interval 2d", heartbeatID, []string{"--every", "2d"}, `--every must be from 60s to 1d; got "2d"`, "", nil},
		{"interval not a length", heartbeatID, []string{"--every", "1.5h"}, `--every: "1.5h" is not a length; use a number and s, m, h or d, such as 5m`, "", nil},
		{"interval too large to count", heartbeatID, []string{"--every", "999999999999999999d"}, `--every: "999999999999999999d" is not a length; use a number and s, m, h or d, such as 5m`, "", nil},
		{"grace 0s", heartbeatID, []string{"--grace", "0s"}, "", "grace_seconds", float64(0)},
		{"grace 5d", heartbeatID, []string{"--grace", "5d"}, "", "grace_seconds", float64(432000)},
		{"grace 5d and 1s", heartbeatID, []string{"--grace", "432001s"}, `--grace must be from 0s to 5d; got "432001s"`, "", nil},
		{"grace negative", heartbeatID, []string{"--grace", "-1s"}, `--grace: "-1s" is not a length; use a number and s, m, h or d, such as 5m`, "", nil},
		{"url http", httpID, []string{"--url", "http://example.com"}, "", "url", "http://example.com"},
		{"url without a scheme", httpID, []string{"--url", "example.com"}, `--url must be an http:// or https:// address with a host; got "example.com"`, "", nil},
		{"url of another scheme", httpID, []string{"--url", "ftp://example.com"}, `--url must be an http:// or https:// address with a host; got "ftp://example.com"`, "", nil},
		{"url without a host", httpID, []string{"--url", "https:///health"}, `--url must be an http:// or https:// address with a host; got "https:///health"`, "", nil},
		{"name empty", heartbeatID, []string{"--name", ""}, "--name must not be empty", "", nil},
		{"name only spaces", heartbeatID, []string{"--name", "   "}, "--name must not be empty", "", nil},
		{"name of 255 characters", heartbeatID, []string{"--name", strings.Repeat("é", 255)}, "", "name", strings.Repeat("é", 255)},
		{"name of 256 characters", heartbeatID, []string{"--name", strings.Repeat("a", 256)}, "--name must be at most 255 characters; got 256", "", nil},
		{"no flags", heartbeatID, nil, "give at least one of --name, --every, --grace, --url", "", nil},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			before := map[string]string{heartbeatID: "monitor_heartbeat", httpID: "monitor_http"}[tc.id]
			czar := newFakeCzar(t, updateRoutes(tc.id, before, before))

			run := runCLI(t, czar, options{}, append([]string{"monitors", "update", tc.id}, tc.args...)...)

			if tc.message != "" {
				assertUsageError(t, run, tc.message)
				if len(czar.requests) != 0 {
					t.Errorf("a refused value reached the server: %+v", czar.requests)
				}

				return
			}
			if run.code != 0 {
				t.Fatalf("exit %d: %s", run.code, run.stderr)
			}
			if sent := patches(czar); len(sent) != 1 || sent[0].Body[tc.field] != tc.value {
				t.Errorf("PATCH = %+v, want %s = %v", sent, tc.field, tc.value)
			}
		})
	}
}

// The issue: --grace on http or --url on a heartbeat is a usage error. The type is
// known only after the monitor is read, so the read happens and the write does not.
func TestUpdateRefusesAFlagOfTheOtherType(t *testing.T) {
	cases := []struct {
		name    string
		id      string
		args    []string
		message string
	}{
		{"grace on http", httpID, []string{"--grace", "1h"}, "--grace is for heartbeat monitors only"},
		{"url on a heartbeat", heartbeatID, []string{"--url", "https://example.com"}, "--url is for http monitors only"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			before := map[string]string{heartbeatID: "monitor_heartbeat", httpID: "monitor_http"}[tc.id]
			czar := newFakeCzar(t, updateRoutes(tc.id, before, before))

			run := runCLI(t, czar, options{}, append([]string{"monitors", "update", tc.id}, tc.args...)...)

			assertUsageError(t, run, tc.message)
			if sent := patches(czar); len(sent) != 0 {
				t.Errorf("the write was sent: %+v", sent)
			}
		})
	}
}

func TestUpdatePrintsTheThreeForms(t *testing.T) {
	routes := func() map[string][]reply {
		return updateRoutes(heartbeatID, "monitor_heartbeat", "monitor_heartbeat_updated")
	}
	args := []string{"monitors", "update", heartbeatID, "--every", "1h", "--grace", "10m"}

	table := runCLI(t, newFakeCzar(t, routes()), options{terminal: true}, args...)
	compact := runCLI(t, newFakeCzar(t, routes()), options{}, args...)
	asJSON := runCLI(t, newFakeCzar(t, routes()), options{terminal: true}, append(args, "--json")...)

	for _, run := range []result{table, compact, asJSON} {
		if run.code != 0 || run.stderr != "" {
			t.Fatalf("exit %d, stderr %q", run.code, run.stderr)
		}
	}
	assertGolden(t, "monitors_update.table", table.stdout)
	assertGolden(t, "monitors_update.compact", compact.stdout)
	if asJSON.stdout != string(readFixture(t, "monitor_heartbeat_updated")) {
		t.Errorf("--json changed the body:\n%s", asJSON.stdout)
	}
}

func TestUpdateOnATerminalSaysWhenNothingChanged(t *testing.T) {
	czar := newFakeCzar(t, updateRoutes(heartbeatID, "monitor_heartbeat", "monitor_heartbeat"))

	run := runCLI(t, czar, options{terminal: true}, "monitors", "update", heartbeatID, "--every", "1d")

	if want := "✓ Updated Nightly backup\n  nothing changed\n"; !strings.HasPrefix(run.stdout, want) {
		t.Errorf("stdout = %q, want it to start with %q", run.stdout, want)
	}
}

// The issue's exit codes: a server 422 is 1, a read only token's 403 is 4.
func TestUpdateExitCodesForServerRefusals(t *testing.T) {
	cases := []struct {
		name    string
		status  int
		fixture string
		exit    int
	}{
		{"422", http.StatusUnprocessableEntity, "invalid_duplicate", exitError},
		{"read only token", http.StatusForbidden, "forbidden", exitAuth},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			czar := newFakeCzar(t, map[string][]reply{
				"GET /api/v1/monitors/" + httpID:   ok("monitor_http"),
				"PATCH /api/v1/monitors/" + httpID: {{tc.status, tc.fixture}},
			})

			run := runCLI(t, czar, options{}, "monitors", "update", httpID, "--url", "https://example.com")

			if run.code != tc.exit {
				t.Errorf("exit = %d, want %d; stderr %q", run.code, tc.exit, run.stderr)
			}
		})
	}
}

func TestUpdateTakesANameAndRefusesAnAmbiguousOne(t *testing.T) {
	named := newFakeCzar(t, map[string][]reply{
		"GET /api/v1/board":                ok("board"),
		"GET /api/v1/monitors/" + httpID:   ok("monitor_http"),
		"PATCH /api/v1/monitors/" + httpID: ok("monitor_http"),
	})
	ambiguous := newFakeCzar(t, map[string][]reply{"GET /api/v1/board": ok("board_similar")})

	byName := runCLI(t, named, options{}, "monitors", "update", "checkout", "--every", "1m")
	twoMatches := runCLI(t, ambiguous, options{}, "monitors", "update", "billing", "--every", "1m")

	if sent := patches(named); byName.code != 0 || len(sent) != 1 {
		t.Errorf("by name: exit %d, patches %+v, stderr %q", byName.code, sent, byName.stderr)
	}
	if twoMatches.code != exitUsage || !strings.Contains(twoMatches.stderr, `"billing" matches 2 monitors`) {
		t.Errorf("ambiguous: exit %d, stderr %q", twoMatches.code, twoMatches.stderr)
	}
	if sent := patches(ambiguous); len(sent) != 0 {
		t.Errorf("an ambiguous name was written: %+v", sent)
	}
}

// The issue: no delete command, and no way to change the ping address, the token or the type.
func TestTheCLICannotDeleteOrChangeWhatIsFixed(t *testing.T) {
	root := (&app{}).newRoot()

	commands := []*cobra.Command{root}
	for len(commands) > 0 {
		cmd := commands[0]
		commands = append(commands[1:], cmd.Commands()...)

		for _, word := range append([]string{cmd.Name()}, cmd.Aliases...) {
			switch word {
			case "delete", "rm", "remove", "destroy":
				t.Errorf("%q is a command", cmd.CommandPath())
			}
		}
	}

	update, _, err := root.Find([]string{"monitors", "update"})
	if err != nil || update.Name() != "update" {
		t.Fatalf("monitors update not found: %v", err)
	}
	var flags []string
	update.LocalNonPersistentFlags().VisitAll(func(flag *pflag.Flag) { flags = append(flags, flag.Name) })
	if want := []string{"every", "grace", "name", "url"}; !reflect.DeepEqual(flags, want) {
		t.Errorf("update flags = %v, want %v", flags, want)
	}
}
