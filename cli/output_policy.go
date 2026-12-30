package cli

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

const (
	outputAnnotation  = "gzh.cli.output.v2"
	documentPolicy    = "document"
	textPolicy        = "text"
	passthroughPolicy = "passthrough"
	diagnosticPolicy  = "diagnostic"
	debugFlag         = "debug"
	quietFlag         = "quiet"
	verboseFlag       = "verbose"
)

var reservedFlags = map[string]string{
	outputFlag: "o", formatFlag: "f", jsonFormat: "", llmPreset: "",
	"summary": "", "full": "", "pretty": "", "compact": "", "max-rows": "",
	quietFlag: "q", verboseFlag: "v", debugFlag: "",
}

func declareOutput(cmd *cobra.Command, policy, help string) {
	// Cobra sends automatic usage to stdout on failures. Keep that stream
	// available for results and leave error messages on stderr.
	cmd.SilenceUsage = true
	if cmd.Annotations == nil {
		cmd.Annotations = make(map[string]string)
	}
	cmd.Annotations[outputAnnotation] = policy
	if cmd.Long == "" {
		cmd.Long = cmd.Short
	}
	if cmd.Long != "" {
		cmd.Long += "\n\n"
	}
	cmd.Long += help
}

func markFlag(flag *pflag.Flag, policy string) {
	if flag.Annotations == nil {
		flag.Annotations = make(map[string][]string)
	}
	flag.Annotations[outputAnnotation] = []string{policy}
}

// DeclareTextOutput declares a command with text-only output, including a
// command group whose default action prints help.
func DeclareTextOutput(cmd *cobra.Command) {
	declareOutput(cmd, textPolicy, "Output: text only.")
}

// DeclarePassthroughOutput declares a child-owned command. The handler
// receives raw arguments, including options that resemble output flags.
func DeclarePassthroughOutput(cmd *cobra.Command) {
	cmd.DisableFlagParsing = true
	declareOutput(cmd, passthroughPolicy, "Output and arguments are controlled by the external command.")
}

// DeclareCobraBuiltins initializes Cobra's help and shell-script commands.
// Call it after registering application commands. Existing custom commands
// must declare their own policies.
func DeclareCobraBuiltins(root *cobra.Command) {
	existing := make(map[*cobra.Command]bool)
	for _, child := range root.Commands() {
		existing[child] = true
	}
	root.InitDefaultHelpCmd()
	root.InitDefaultCompletionCmd()
	for _, child := range root.Commands() {
		if existing[child] {
			continue
		}
		DeclareTextOutput(child)
		for _, shell := range child.Commands() {
			DeclareTextOutput(shell)
		}
	}
}

// AddGlobalV2Flags registers diagnostics.
// Diagnostics are written to cmd.ErrOrStderr by the consuming command.
func AddGlobalV2Flags(root *cobra.Command, flags *GlobalFlags) {
	set := root.PersistentFlags()
	for _, name := range []string{quietFlag, verboseFlag, debugFlag} {
		set.VarP(&diagnosticValue{flags: flags, name: name}, name, reservedFlags[name], "Enable "+name+" diagnostics on stderr")
		flag := set.Lookup(name)
		flag.NoOptDefVal = trueValue
		markFlag(flag, diagnosticPolicy)
	}
}

type diagnosticValue struct {
	flags *GlobalFlags
	name  string
}

func (v *diagnosticValue) Type() string { return boolKind }

func (v *diagnosticValue) target() *bool {
	switch v.name {
	case quietFlag:
		return &v.flags.Quiet
	case verboseFlag:
		return &v.flags.Verbose
	default:
		return &v.flags.Debug
	}
}

func (v *diagnosticValue) String() string { return strconv.FormatBool(*v.target()) }

func (v *diagnosticValue) Set(raw string) error {
	value, err := strconv.ParseBool(raw)
	if err != nil {
		return err
	}
	*v.target() = value
	if v.flags.Quiet && (v.flags.Verbose || v.flags.Debug) {
		return fmt.Errorf("--quiet conflicts with --verbose and --debug")
	}
	return nil
}

// ValidateOutputTree checks the actual registered command tree, including
// hidden commands. Aliases share their command's policy. Call this in CI
// against the same root constructor used by the executable.
func ValidateOutputTree(root *cobra.Command) error {
	policy := root.Annotations[outputAnnotation]
	switch policy {
	case documentPolicy, textPolicy, passthroughPolicy:
	default:
		return fmt.Errorf("%s: missing output policy", root.CommandPath())
	}
	if root.DisableFlagParsing != (policy == passthroughPolicy) {
		return fmt.Errorf("%s: argument ownership conflicts with output policy", root.CommandPath())
	}
	if err := validateFlags(root, policy); err != nil {
		return err
	}
	for _, child := range root.Commands() {
		if err := ValidateOutputTree(child); err != nil {
			return err
		}
	}
	return nil
}

func validateFlags(cmd *cobra.Command, policy string) error {
	var failure error
	check := func(flag *pflag.Flag) {
		if failure == nil {
			failure = validateFlag(cmd, flag, policy)
		}
	}
	// Check local shorthands before Cobra merges inherited flags. pflag
	// panics if two different names claim the same shorthand.
	cmd.PersistentFlags().VisitAll(check)
	cmd.Flags().VisitAll(func(flag *pflag.Flag) {
		for parent := cmd.Parent(); parent != nil; parent = parent.Parent() {
			if parent.PersistentFlags().Lookup(flag.Name) == flag {
				return
			}
		}
		check(flag)
	})
	if failure != nil {
		return failure
	}
	if policy == documentPolicy {
		for _, name := range []string{outputFlag, formatFlag, jsonFormat, llmPreset, "full", "summary", "compact", "pretty"} {
			if cmd.Flags().Lookup(name) == nil {
				return fmt.Errorf("%s: missing --%s", cmd.CommandPath(), name)
			}
		}
	}
	return nil
}

func validateFlag(cmd *cobra.Command, flag *pflag.Flag, policy string) error {
	short, reserved := reservedFlags[flag.Name]
	if !reserved {
		for _, alias := range reservedFlags {
			if alias != "" && alias == flag.Shorthand {
				return fmt.Errorf("%s: reserved shorthand -%s", cmd.CommandPath(), alias)
			}
		}
		return nil
	}
	mark := flag.Annotations[outputAnnotation]
	expected := documentPolicy
	if flag.Name == quietFlag || flag.Name == debugFlag || flag.Name == verboseFlag {
		expected = diagnosticPolicy
	}
	if len(mark) != 1 || mark[0] != expected || short != flag.Shorthand ||
		(expected == documentPolicy && policy != documentPolicy) ||
		(expected == documentPolicy && cmd.PersistentFlags().Lookup(flag.Name) == flag) ||
		(expected == diagnosticPolicy && cmd.HasParent()) {
		return fmt.Errorf("%s: conflicting --%s", cmd.CommandPath(), flag.Name)
	}
	return nil
}
