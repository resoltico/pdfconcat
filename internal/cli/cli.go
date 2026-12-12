// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2026 Ervins Strauhmanis

// Package cli adapts argument grammar, process input and presentation to app.
package cli

import (
	"fmt"
	"slices"
	"strings"

	"github.com/resoltico/pdfconcat/internal/app"
	packet "github.com/resoltico/pdfconcat/internal/core"
)

// Operand is a source path or a plain generated page at an argv position.
type Operand struct {
	Path  string
	Blank bool
	Index int
}

// Command is a parsed request; parsing performs no filesystem I/O.
type Command struct {
	Name, Plan, Output, BaseDir, Report, Schema string
	Fitting                                     *packet.FitPolicy
	Overwrite, Help, JSON                       bool
	Operands                                    []Operand
}

var commands = []string{"build", "check", "schema", "version", "licenses", "help"}

func knownCommand(name string) bool { return slices.Contains(commands, name) }

type option struct{ name, alias, value, description string }

var options = []option{
	{"--blank", "", "", "Insert one generated page with default style; size comes from a source or --fit-to SIZE."},
	{"--plan", "", "FILE|-", fmt.Sprintf("Read a plan v%d JSON file or standard input.", app.PlanVersion)},
	{"--output", "-o", "FILE", "Output PDF; overrides plan output."},
	{"--base-dir", "", "DIR", "Base directory for --plan -."},
	{"--fit-to", "", "SIZE", packet.FittingDescription() + " Replaces the plan fitting policy."},
	{"--fit-tolerance", "", "LENGTH", packet.FitToleranceDescription() + " Requires --fit-to in the same invocation."},
	{"--report", "", "FILE", "Write a full JSON report."},
	{"--overwrite", "", "", "Replace existing output/report files."},
	{"--json", "", "", "Print one JSON result to standard output."},
	{"--help", "-h", "", "Show help."},
}

// Parse returns command intent and an optional complete normalized failure.
// Token validation and error-format discovery perform no I/O.
func Parse(args []string) (Command, *app.Result) {
	c := Command{}
	failure := func(kind InvocationFaultKind, message string, index int) (Command, *app.Result) {
		c.JSON = wantsJSON(args)
		r := InvocationFailure(operationHint(c.Name), kind, message, fmt.Sprintf("argv:%d", index))
		return c, &r
	}
	encodingFailure := func(index int) (Command, *app.Result) {
		return failure(InvalidValue, "Arguments must be valid UTF-8 without NUL.", index)
	}
	if len(args) == 0 {
		c.Help = true
		return c, nil
	}
	if !validInvocationText(args[0]) {
		return encodingFailure(0)
	}
	switch args[0] {
	case "--help", "-h":
		c.Help = true
		if len(args) > 1 {
			return failure("usage_conflict", "Root help accepts no other arguments.", 1)
		}
		return c, nil
	case "--version":
		c.Name = "version"
	case "help":
		c.Help = true
		if len(args) == 1 {
			return c, nil
		}
		topic := args[1]
		if !validInvocationText(topic) {
			return encodingFailure(1)
		}
		if topic == "--help" || topic == "-h" {
			topic = "help"
		}
		if !knownCommand(topic) {
			return failure("usage_unknown_command", "Unknown help command: "+topic, 1)
		}
		if len(args) > 2 {
			return failure("usage_conflict", "help accepts at most one command.", 2)
		}
		c.Name = topic
		return c, nil
	default:
		if strings.HasPrefix(args[0], "-") {
			return failure("usage_unknown_option", "Unknown root option: "+args[0], 0)
		}
		if !knownCommand(args[0]) {
			return failure("usage_unknown_command", "Unknown command: "+args[0], 0)
		}
		c.Name = args[0]
	}
	if c.Name == "schema" {
		if len(args) > 1 && !validInvocationText(args[1]) {
			return encodingFailure(1)
		}
		if len(args) == 2 && (args[1] == "--help" || args[1] == "-h") {
			c.Help = true
			return c, nil
		}
		if len(args) < 2 || args[1] != "plan" && args[1] != "result" {
			return failure("usage_invalid_value", "schema requires plan or result.", 1)
		}
		if len(args) > 2 {
			return failure("usage_invalid_value", "schema accepts one selector.", 2)
		}
		c.Schema = args[1]
		return c, nil
	}
	if c.Name == "licenses" {
		if len(args) == 2 && (args[1] == "--help" || args[1] == "-h") {
			c.Help = true
			return c, nil
		}
		if len(args) > 1 {
			return failure("usage_conflict", "licenses accepts no arguments.", 1)
		}
		return c, nil
	}
	fitting := packet.DefaultFitPolicy(packet.Size{})
	var toleranceIndex, planIndex, baseDirIndex int
	seen := map[string]bool{}
	positional := false
	for i := 1; i < len(args); i++ {
		arg := args[i]
		if !validInvocationText(arg) {
			return encodingFailure(i)
		}
		if !positional && arg == "--" {
			positional = true
			continue
		}
		if !positional && arg == "--blank" && c.Name != "version" {
			c.Operands = append(c.Operands, Operand{Blank: true, Index: i})
			continue
		}
		if !positional && strings.HasPrefix(arg, "-") && arg != "-" {
			name, _, _ := strings.Cut(arg, "=")
			spec, value, equals := optionToken(arg)
			if !optionAllowed(c.Name, spec) {
				return failure("usage_unknown_option", "Unknown option: "+name, i)
			}
			if seen[spec.name] {
				return failure("usage_conflict", "Option may be used only once: "+spec.name, i)
			}
			seen[spec.name] = true
			optionIndex := i
			if spec.value != "" {
				if !equals {
					next, ok := separateValueIndex(args, i)
					if !ok {
						return failure("usage_missing_value", spec.name+" needs "+spec.value, i)
					}
					i = next
					value = args[i]
					if !validInvocationText(value) {
						return encodingFailure(i)
					}
				}
				if value == "" {
					return failure("usage_invalid_value", spec.name+" must not be empty.", i)
				}
			} else if equals {
				return failure("usage_invalid_value", spec.name+" accepts no value.", i)
			}
			switch spec.name {
			case "--plan":
				c.Plan, planIndex = value, optionIndex
			case "--output":
				c.Output = value
			case "--base-dir":
				c.BaseDir, baseDirIndex = value, optionIndex
			case "--fit-to":
				size, err := packet.ParseSize(value, false)
				if err != nil {
					return failure("usage_invalid_value", err.Error(), i)
				}
				fitting.Target = size
			case "--fit-tolerance":
				var err error
				fitting.Tolerance, err = packet.ParseFitToleranceLength(value)
				if err != nil {
					return failure("usage_invalid_value", err.Error(), i)
				}
				toleranceIndex = i
			case "--report":
				c.Report = value
			case "--overwrite":
				c.Overwrite = true
			case "--json":
				c.JSON = true
			case "--help":
				c.Help = true
			}
		} else {
			c.Operands = append(c.Operands, Operand{Path: arg, Index: i})
		}
	}
	if seen["--fit-to"] {
		c.Fitting = fitting
	} else if seen["--fit-tolerance"] {
		return failure("usage_conflict", "--fit-tolerance requires --fit-to.", toleranceIndex)
	}
	if c.Help {
		return c, nil
	}
	if c.Name == "version" {
		if len(c.Operands) > 0 {
			return failure("usage_conflict", "version accepts no operands.", c.Operands[0].Index)
		}
		return c, nil
	}
	if c.Plan != "" && len(c.Operands) > 0 {
		return failure("usage_conflict", "--plan cannot be combined with PDF operands or --blank.", max(planIndex, c.Operands[0].Index))
	}
	if c.BaseDir != "" && c.Plan != "-" {
		return failure("usage_conflict", "--base-dir requires --plan -.", baseDirIndex)
	}
	if c.Plan == "" && len(c.Operands) == 0 {
		return failure("usage_missing_input", "Give --plan FILE|- or at least one PDF path or --blank.", 0)
	}
	return c, nil
}

func optionToken(arg string) (*option, string, bool) {
	name, value, equals := strings.Cut(arg, "=")
	for i := range options {
		if name == options[i].name || options[i].alias != "" && name == options[i].alias {
			return &options[i], value, equals
		}
	}
	return nil, value, equals
}

func optionAllowed(command string, spec *option) bool {
	return spec != nil && (command != "version" && command != "--version" || spec.name == "--json" || spec.name == "--help")
}

func separateValueIndex(args []string, index int) (int, bool) {
	next := index + 1
	if next >= len(args) || args[next] == "--blank" {
		return index, false
	}
	if spec, _, _ := optionToken(args[next]); spec != nil {
		return index, false
	}
	// A literal -- remains a value here; it ends options only at an option boundary.
	return next, true
}

// wantsJSON locates the exact machine-output flag before the first delimiter.
func wantsJSON(args []string) bool {
	if len(args) == 0 {
		return false
	}
	switch args[0] {
	case "build", "check", "version", "--version":
	default:
		return false
	}
	for i := 1; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			break
		}
		if arg == "--json" {
			return true
		}
		spec, _, equals := optionToken(arg)
		if optionAllowed(args[0], spec) && spec.value != "" && !equals {
			// A consumed literal -- is a value, not the option delimiter.
			// Reuse Parse's ownership rule even while discovering format after
			// an earlier failure, without changing first-fault validation.
			if next, ok := separateValueIndex(args, i); ok {
				i = next
			}
		}
	}
	return false
}

// Help uses the same option declarations as Parse.
func Help(command string) string {
	var b strings.Builder
	switch command {
	case "":
		b.WriteString("PDFConcat combines PDFs and selected pages into one ordered document.\nMerge files directly or use a plan for selections, sections and simple text inserts.\n\nCommands: " + strings.Join(commands, ", ") + "\nUse pdfconcat help build for inputs and options.\nDocumentation: https://github.com/resoltico/pdfconcat#readme\n\nCopyright (c) 2026 Ervins Strauhmanis. AGPL-3.0-only; no warranty.\nCopy, modify and redistribute under that license; run pdfconcat licenses for terms.\n")
		return b.String()
	case "help":
		return "Usage: pdfconcat help [COMMAND]\nShow the command list or help for a specific command.\nCommands: " + strings.Join(commands, ", ") + "\n"
	case "schema":
		return "Usage: pdfconcat schema plan|result\nPrint the JSON Schema.\n"
	case "licenses":
		return "Usage: pdfconcat licenses\nPrint the licenses of PDFConcat and of the third-party software it contains.\n"
	case "version":
		b.WriteString("Usage: pdfconcat version [--json]\n")
	default:
		fmt.Fprintf(&b, "Usage: pdfconcat %s [options] (--plan FILE|- | ITEM...)\n", command)
		b.WriteString("Each ITEM is a PDF path or --blank, in supplied order. Blank-only input needs --fit-to SIZE.\n")
		b.WriteString("Options may interleave with operands; -- ends options.\n")
	}
	for _, o := range options {
		if !optionAllowed(command, &o) {
			continue
		}
		names := o.name
		if o.alias != "" {
			names += " / " + o.alias
		}
		if o.value != "" {
			names += " " + o.value
		}
		fmt.Fprintf(&b, "  %-28s %s\n", names, o.description)
	}
	if command == "build" || command == "check" {
		b.WriteString("\nPlan contents use resolved labels, or an em dash (—) for unnumbered targets; links retain physical targets.\n")
		b.WriteString(packet.PaperNamesDescription() + "\n")
		b.WriteString("Custom sheet sizes use WIDTHxHEIGHT[unit]. Sizes and tolerances accept pt, mm, cm or in. For example, --fit-to 210x297mm --fit-tolerance 0.5mm.\n")
		b.WriteString(packet.FittingNavigationDescription() + "\n")
		b.WriteString(packet.FittingAppearanceDescription() + "\n")
		b.WriteString(packet.FittingHitAreaDescription() + "\n")
		b.WriteString("See https://github.com/resoltico/pdfconcat/blob/main/docs/PDF-POLICY.md#fitting\n")
		fmt.Fprintf(&b, "Plan optional_content accepts %s. %s\n", strings.Join(packet.OptionalContentRefuse.Values(), " or "), packet.OptionalContentDescription())
	}
	return b.String()
}
