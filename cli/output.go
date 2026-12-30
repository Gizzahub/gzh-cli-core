package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

// Output handles formatted output.
type Output struct {
	writer  io.Writer
	format  string
	options *OutputOptions
}

// NewOutput creates a new Output with default stdout writer.
func NewOutput() *Output {
	return &Output{
		writer: os.Stdout,
		format: "text",
	}
}

// SetWriter sets the output writer.
func (o *Output) SetWriter(w io.Writer) *Output {
	o.writer = w
	return o
}

// SetFormat sets the output format.
func (o *Output) SetFormat(format string) *Output {
	o.options = nil
	o.format = strings.ToLower(format)
	return o
}

// SetOptions selects v2 rendering. Callers supply the command's summary
// projection as data when Summary is true. By default all fields are kept.
func (o *Output) SetOptions(options OutputOptions) *Output {
	o.options = &options
	o.format = options.Format
	return o
}

// Print prints data in the configured format.
func (o *Output) Print(data any) error {
	if o.options != nil {
		return o.printDocument(data)
	}
	switch o.format {
	case jsonFormat:
		return o.printJSON(data)
	case "yaml", "yml":
		return o.printYAML(data)
	case llmPreset:
		return o.printLLM(data)
	default:
		return o.printText(data)
	}
}

func (o *Output) printDocument(data any) error {
	switch o.format {
	case "json":
		return o.printJSON(data)
	case "yaml":
		return o.printYAML(data)
	case "text":
		return o.printText(data)
	default:
		return fmt.Errorf("unsupported output format %q", o.format)
	}
}

// printLLM prints data in LLM-friendly compact format.
func (o *Output) printLLM(data any) error {
	formatter := &llmFormatter{}
	output := formatter.format(data, 0)
	if output == "" {
		return nil
	}
	_, err := fmt.Fprint(o.writer, output)
	return err
}

func (o *Output) printJSON(data any) error {
	enc := json.NewEncoder(o.writer)
	if o.options == nil || !o.options.Compact {
		enc.SetIndent("", "  ")
	}
	return enc.Encode(data)
}

func (o *Output) printYAML(data any) error {
	enc := yaml.NewEncoder(o.writer)
	enc.SetIndent(2)
	return enc.Encode(data)
}

func (o *Output) printText(data any) error {
	_, err := fmt.Fprintln(o.writer, data)
	return err
}

// Success prints a success message with checkmark.
func (o *Output) Success(msg string, args ...any) {
	fmt.Fprintf(o.writer, "✓ "+msg+"\n", args...)
}

// Error prints an error message with X mark.
func (o *Output) Error(msg string, args ...any) {
	fmt.Fprintf(o.writer, "✗ "+msg+"\n", args...)
}

// Warning prints a warning message.
func (o *Output) Warning(msg string, args ...any) {
	fmt.Fprintf(o.writer, "⚠ "+msg+"\n", args...)
}

// Info prints an info message.
func (o *Output) Info(msg string, args ...any) {
	fmt.Fprintf(o.writer, "ℹ "+msg+"\n", args...)
}

// Line prints a plain message.
func (o *Output) Line(msg string, args ...any) {
	fmt.Fprintf(o.writer, msg+"\n", args...)
}

// DryRun prints a dry-run notice.
func (o *Output) DryRun() {
	fmt.Fprintln(o.writer, "[DRY-RUN] No changes will be made")
}

// Package-level convenience functions

var defaultOutput = NewOutput()

// Success prints a success message.
func Success(msg string, args ...any) {
	defaultOutput.Success(msg, args...)
}

// Error prints an error message.
func Error(msg string, args ...any) {
	defaultOutput.Error(msg, args...)
}

// Warning prints a warning message.
func Warning(msg string, args ...any) {
	defaultOutput.Warning(msg, args...)
}

// Info prints an info message.
func Info(msg string, args ...any) {
	defaultOutput.Info(msg, args...)
}

// DryRun prints a dry-run notice.
func DryRun() {
	defaultOutput.DryRun()
}
