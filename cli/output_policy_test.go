package cli

import (
	"bytes"
	"reflect"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func policyFixture() *cobra.Command {
	root := &cobra.Command{Use: "app"}
	DeclareTextOutput(root)
	AddGlobalV2Flags(root, &GlobalFlags{})
	child := &cobra.Command{Use: "show", Aliases: []string{"list"}, Hidden: true}
	AddOutputV2Flags(child, &OutputV2Flags{})
	root.AddCommand(child)
	DeclareCobraBuiltins(root)
	return root
}

func TestOutputPolicyTree(t *testing.T) {
	root := policyFixture()
	if err := ValidateOutputTree(root); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"help", "completion", "list"} {
		cmd, _, err := root.Find([]string{name})
		if err != nil || cmd == root || !strings.Contains(cmd.Long, "Output:") {
			t.Fatalf("missing declaration for %s: %v", name, err)
		}
	}
}

func TestOutputPolicyRejectsMissingAndShadowed(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*cobra.Command)
	}{
		{"missing root", func(root *cobra.Command) { root.Annotations = nil }},
		{"hidden child", func(root *cobra.Command) { root.AddCommand(&cobra.Command{Use: "new", Hidden: true}) }},
		{"new nested command", func(root *cobra.Command) {
			group := &cobra.Command{Use: "group"}
			DeclareTextOutput(group)
			group.AddCommand(&cobra.Command{Use: "new"})
			root.AddCommand(group)
		}},
		{"argument owner", func(root *cobra.Command) { root.DisableFlagParsing = true }},
		{"legacy flags", func(root *cobra.Command) { AddOutputFlags(root, &OutputFlags{}) }},
		{"shadowed long", func(root *cobra.Command) {
			cmd := &cobra.Command{Use: "other"}
			DeclareTextOutput(cmd)
			cmd.Flags().Bool("verbose", false, "detail")
			root.AddCommand(cmd)
		}},
		{"reserved shorthand", func(root *cobra.Command) { root.Flags().StringP("path", "o", "", "path") }},
		{"reserved persistent", func(root *cobra.Command) { root.PersistentFlags().Bool("summary", false, "summary") }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := policyFixture()
			tc.change(root)
			if err := ValidateOutputTree(root); err == nil {
				t.Fatal("invalid command tree passed")
			}
		})
	}
}

func TestOutputPolicyPassthrough(t *testing.T) {
	root := policyFixture()
	var received []string
	child := &cobra.Command{
		Use: "run",
		Run: func(_ *cobra.Command, args []string) { received = args },
	}
	DeclarePassthroughOutput(child)
	root.AddCommand(child)
	if err := ValidateOutputTree(root); err != nil {
		t.Fatal(err)
	}
	args := []string{"tool", "-o", "json", "--", "--summary", "--verbose"}
	root.SetArgs(append([]string{"run"}, args...))
	root.SetErr(&bytes.Buffer{})
	if err := root.Execute(); err != nil || !reflect.DeepEqual(received, args) {
		t.Fatalf("received %v, err=%v", received, err)
	}
}
