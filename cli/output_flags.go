package cli

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

const (
	jsonFormat = "json"
	textFormat = "text"
	yamlFormat = "yaml"
	llmPreset  = "llm"
	boolKind   = "bool"
	trueValue  = "true"
	formatFlag = "format"
	outputFlag = "output"
)

// OutputOptions is a resolved v2 selection. MaxRows is zero for documents
// without a row limit. Summary affects the projection, Compact only layout.
type OutputOptions struct {
	Format  string
	Summary bool
	Compact bool
	MaxRows int
}

// OutputV2Flags holds one command's output selection. Set DefaultRows before
// registration only when the command supports a row-limited summary.
type OutputV2Flags struct {
	DefaultRows int
	values      map[string]string
}

// AddOutputV2Flags declares a single-document command and installs local flags.
// Validation runs before positional validation and before any pre-run hooks.
func AddOutputV2Flags(cmd *cobra.Command, flags *OutputV2Flags) {
	flags.values = make(map[string]string)
	declareOutput(cmd, documentPolicy, "Output: text, yaml, or JSON. Use --llm for compact summary JSON.")
	set := cmd.Flags()
	flags.add(set, outputFlag, "o", "string", "Output format (text, json, yaml)")
	flags.add(set, formatFlag, "f", "string", "Alias for --output")
	flags.add(set, jsonFormat, "", boolKind, "Full, pretty JSON by default")
	flags.add(set, llmPreset, "", boolKind, "Summary, compact JSON by default")
	flags.add(set, "summary", "", boolKind, "Select summary fields")
	flags.add(set, "full", "", boolKind, "Preserve all result fields")
	flags.add(set, "compact", "", boolKind, "Remove JSON indentation")
	flags.add(set, "pretty", "", boolKind, "Indent JSON")
	if flags.DefaultRows > 0 {
		flags.add(set, "max-rows", "", "int", fmt.Sprintf("Summary display limit (default %d)", flags.DefaultRows))
	}

	args := cmd.Args
	cmd.Args = func(cmd *cobra.Command, values []string) error {
		if _, err := flags.Resolve(); err != nil {
			return err
		}
		if args != nil {
			return args(cmd, values)
		}
		return nil
	}
}

func (f *OutputV2Flags) add(set *pflag.FlagSet, name, short, kind, usage string) {
	value := &selectionValue{flags: f, name: name, kind: kind}
	set.VarP(value, name, short, usage)
	flag := set.Lookup(name)
	if kind == boolKind {
		flag.NoOptDefVal = trueValue
	}
	markFlag(flag, documentPolicy)
}

// selectionValue records repeated options so conflicting occurrences cannot
// disappear under pflag's usual last-value-wins behavior.
type selectionValue struct {
	flags *OutputV2Flags
	name  string
	kind  string
}

func (v *selectionValue) Type() string { return v.kind }

func (v *selectionValue) String() string {
	if value, ok := v.flags.values[v.name]; ok {
		return value
	}
	switch v.kind {
	case boolKind:
		return "false"
	case "int":
		return "0"
	default:
		return ""
	}
}

func (v *selectionValue) Set(value string) error {
	if v.kind == boolKind {
		enabled, err := strconv.ParseBool(value)
		if err != nil {
			return err
		}
		value = strconv.FormatBool(enabled)
	}
	if prev, ok := v.flags.values[v.name]; ok && prev != value {
		return fmt.Errorf("conflicting --%s values", v.name)
	}
	v.flags.values[v.name] = value
	return nil
}

func (f *OutputV2Flags) enabled(name string) bool {
	return f.values[name] == trueValue
}

// Resolve applies explicit options, GZH_OUTPUT, agent detection and the
// command's text default in that order. It never changes the execution mode.
func (f *OutputV2Flags) Resolve() (OutputOptions, error) {
	format, err := f.format()
	if err != nil {
		return OutputOptions{}, err
	}
	if f.enabled("summary") && f.enabled("full") {
		return OutputOptions{}, fmt.Errorf("choose either --summary or --full")
	}
	if f.enabled("pretty") && f.enabled("compact") {
		return OutputOptions{}, fmt.Errorf("choose either --pretty or --compact")
	}
	preset := f.enabled(llmPreset) && format == ""
	jsonOptions := f.hasJSONOptions()
	if format == "" && jsonOptions {
		format = jsonFormat
	}
	if format == "" {
		format, preset = defaultOutputSelection()
	}
	if format != jsonFormat && jsonOptions {
		return OutputOptions{}, fmt.Errorf("JSON options conflict with --output %s", format)
	}
	switch format {
	case textFormat, yamlFormat, jsonFormat:
	default:
		return OutputOptions{}, fmt.Errorf("unsupported output format %q", format)
	}

	options := OutputOptions{
		Format:  format,
		Summary: f.enabled("summary") || (preset && !f.enabled("full")),
		Compact: f.enabled("compact") || (preset && !f.enabled("pretty")),
	}
	if options.Summary {
		options.MaxRows = f.DefaultRows
	}
	if raw, ok := f.values["max-rows"]; ok {
		count, err := strconv.Atoi(raw)
		if err != nil || count < 1 || !options.Summary {
			return OutputOptions{}, fmt.Errorf("--max-rows requires a positive count and summary output")
		}
		options.MaxRows = count
	}
	return options, nil
}

func (f *OutputV2Flags) format() (string, error) {
	format := ""
	if f.enabled(jsonFormat) {
		format = jsonFormat
	}
	for _, name := range []string{outputFlag, formatFlag} {
		if value, ok := f.values[name]; ok {
			if value == "" || (format != "" && format != value) {
				return "", fmt.Errorf("conflicting or empty output format")
			}
			format = value
		}
	}
	return format, nil
}

func (f *OutputV2Flags) hasJSONOptions() bool {
	return f.enabled(llmPreset) || f.enabled("summary") || f.enabled("full") ||
		f.enabled("compact") || f.enabled("pretty")
}

func defaultOutputSelection() (string, bool) {
	if value, set := os.LookupEnv("GZH_OUTPUT"); set {
		switch value {
		case "":
			return textFormat, false
		case llmPreset:
			return jsonFormat, true
		default:
			return value, false
		}
	}
	if os.Getenv("CODEX_THREAD_ID") != "" || os.Getenv("CLAUDECODE") == "1" {
		return jsonFormat, true
	}
	switch strings.ToLower(os.Getenv("AI_AGENT")) {
	case "codex", "claude", "hermes", "opencode", "gemini":
		return jsonFormat, true
	}
	return textFormat, false
}
