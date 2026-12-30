package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func resetOutputEnv(t *testing.T) {
	t.Helper()
	for _, name := range []string{"GZH_OUTPUT", "CODEX_THREAD_ID", "CLAUDECODE", "AI_AGENT"} {
		t.Setenv(name, "")
	}
}

func outputFixture(t *testing.T, rows int, args ...string) (OutputOptions, string, int, error) {
	t.Helper()
	var output, diagnostics bytes.Buffer
	flags := OutputV2Flags{DefaultRows: rows}
	var selection OutputOptions
	effects := 0
	cmd := &cobra.Command{
		Use:              "inspect",
		PersistentPreRun: func(*cobra.Command, []string) { effects++ },
		RunE: func(cmd *cobra.Command, _ []string) error {
			var err error
			selection, err = flags.Resolve()
			if err != nil {
				return err
			}
			record := map[string]any{"status": "ok", "count": 0, "items": []string{"a  b", "c"}}
			if selection.Summary {
				delete(record, "items")
			}
			return NewOutput().SetWriter(cmd.OutOrStdout()).SetOptions(selection).Print(record)
		},
	}
	AddGlobalV2Flags(cmd, &GlobalFlags{})
	AddOutputV2Flags(cmd, &flags)
	cmd.SetOut(&output)
	cmd.SetErr(&diagnostics)
	cmd.SetArgs(append([]string{}, args...))
	err := cmd.Execute()
	if err != nil && diagnostics.Len() == 0 {
		t.Errorf("missing stderr diagnostic for %v", err)
	}
	return selection, output.String(), effects, err
}

func TestOutputV2ExplicitHelp(t *testing.T) {
	_, raw, effects, err := outputFixture(t, 0, "--help")
	if err != nil || effects != 0 || !strings.Contains(raw, "--output") {
		t.Fatalf("help=%q effects=%d err=%v", raw, effects, err)
	}
}

func TestOutputV2Documents(t *testing.T) {
	resetOutputEnv(t)
	for _, tc := range []struct {
		args             []string
		summary, compact bool
	}{
		{[]string{"--json"}, false, false},
		{[]string{"-o", "json"}, false, false},
		{[]string{"--json", "--compact"}, false, true},
		{[]string{"--summary"}, true, false},
		{[]string{"--json", "--summary", "--compact"}, true, true},
		{[]string{"--llm"}, true, true},
		{[]string{"--llm", "--json"}, false, false},
		{[]string{"--json", "--llm"}, false, false},
		{[]string{"--llm", "--pretty"}, true, false},
		{[]string{"--llm", "--full"}, false, true},
		{[]string{"-f", "json", "--output=json"}, false, false},
	} {
		t.Run(strings.Join(tc.args, " "), func(t *testing.T) {
			got, raw, effects, err := outputFixture(t, 0, tc.args...)
			if err != nil || effects != 1 || got.Format != "json" || got.Summary != tc.summary || got.Compact != tc.compact {
				t.Fatalf("options=%+v effects=%d err=%v", got, effects, err)
			}
			if (strings.Count(raw, "\n") == 1) != tc.compact {
				t.Fatalf("unexpected JSON layout %q", raw)
			}
			want := map[string]any{"status": "ok", "count": float64(0)}
			if !tc.summary {
				want["items"] = []any{"a  b", "c"}
			}
			var decoded map[string]any
			if err := json.Unmarshal([]byte(raw), &decoded); err != nil || !reflect.DeepEqual(decoded, want) {
				t.Fatalf("unexpected JSON %q: %v", raw, err)
			}
		})
	}
}

func TestOutputV2ValidationBeforeEffects(t *testing.T) {
	resetOutputEnv(t)
	for _, args := range [][]string{
		{"--full", "--summary"}, {"--summary", "--full"},
		{"--pretty", "--compact"}, {"--compact", "--pretty"},
		{"--output=json", "-o", "text"}, {"-f", "yaml", "--json"},
		{"--json", "-f", "yaml"}, {"-o", "text", "--format", "json"},
		{"--output=unknown"}, {"--output="}, {"--format=llm"},
		{"--llm", "--output=yaml"}, {"--summary", "-o", "text"},
		{"--max-rows", "0", "--summary"}, {"--summary", "--max-rows", "-1"},
		{"--max-rows", "2", "--json"}, {"--max-rows", "bad", "--llm"},
		{"--quiet", "--debug"}, {"--debug", "-q"}, {"-v", "-q"}, {"-q", "--verbose"},
	} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			_, raw, effects, err := outputFixture(t, 10, args...)
			if err == nil || raw != "" || effects != 0 {
				t.Fatalf("raw=%q effects=%d err=%v", raw, effects, err)
			}
		})
	}
}

func TestOutputV2DefaultsAndRows(t *testing.T) {
	resetOutputEnv(t)
	t.Setenv("CODEX_THREAD_ID", "fixture")
	for _, tc := range []struct {
		env  string
		args []string
		want OutputOptions
	}{
		{"", nil, OutputOptions{Format: "text"}},
		{"json", nil, OutputOptions{Format: "json"}},
		{"llm", nil, OutputOptions{Format: "json", Summary: true, Compact: true, MaxRows: 10}},
		{"yaml", []string{"--summary", "--max-rows", "3"}, OutputOptions{Format: "json", Summary: true, MaxRows: 3}},
		{"llm", []string{"--json"}, OutputOptions{Format: "json"}},
		{"json", []string{"--output", "text"}, OutputOptions{Format: "text"}},
	} {
		t.Setenv("GZH_OUTPUT", tc.env)
		got, _, _, err := outputFixture(t, 10, tc.args...)
		if err != nil || got != tc.want {
			t.Errorf("env=%q args=%v got=%+v err=%v", tc.env, tc.args, got, err)
		}
	}
	if _, _, effects, err := outputFixture(t, 0, "--llm", "--max-rows", "2"); err == nil || effects != 0 {
		t.Errorf("unexpected unbounded document selection: effects=%d err=%v", effects, err)
	}
}

func TestOutputV2AgentDetection(t *testing.T) {
	resetOutputEnv(t)
	// t.Setenv restores the caller's environment after the test.
	if err := os.Unsetenv("GZH_OUTPUT"); err != nil {
		t.Fatal(err)
	}
	for _, marker := range []string{"CODEX_THREAD_ID", "CLAUDECODE", "AI_AGENT"} {
		value := "1"
		if marker == "AI_AGENT" {
			value = "codex"
		}
		t.Setenv(marker, value)
		got, _, _, err := outputFixture(t, 0)
		if err != nil || !got.Summary || !got.Compact || got.Format != "json" {
			t.Errorf("%s: options=%+v err=%v", marker, got, err)
		}
		t.Setenv(marker, "")
	}
}
