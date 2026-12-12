// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2026 Ervins Strauhmanis

package cli_test

import (
	"strings"
	"testing"

	"github.com/resoltico/pdfconcat/internal/cli"
)

func TestInterleavedOperandsAndDelimiter(t *testing.T) {
	c, failure := cli.Parse([]string{"build", "a.pdf", "--blank", "-o", "out.pdf", "b.pdf", "--report=report.json", "--", "--blank", "-h"})
	if failure != nil || c.Output != "out.pdf" || c.Report != "report.json" || len(c.Operands) != 5 {
		t.Fatalf("command %+v diagnostics %+v", c, failure)
	}
	for i, want := range []struct {
		path  string
		blank bool
		index int
	}{{"a.pdf", false, 1}, {"", true, 2}, {"b.pdf", false, 5}, {"--blank", false, 8}, {"-h", false, 9}} {
		got := c.Operands[i]
		if got.Path != want.path || got.Blank != want.blank || got.Index != want.index {
			t.Fatalf("operand %d: %+v", i, got)
		}
	}
	c, failure = cli.Parse([]string{"check", "--plan=-", "--base-dir=here", "--fit-to", "297x210mm", "--overwrite"})
	if failure != nil || c.Plan != "-" || c.BaseDir != "here" || c.JSON || !c.Overwrite {
		t.Fatalf("options %+v %+v", c, failure)
	}
}

func TestUsageDiagnostics(t *testing.T) {
	for _, tc := range []struct {
		args []string
		code string
	}{
		{[]string{"other"}, "usage_unknown_command"}, {[]string{"report"}, "usage_unknown_command"},
		{[]string{"build", "--jobs", "2"}, "usage_unknown_option"}, {[]string{"build", "--progress"}, "usage_unknown_option"},
		{[]string{"build", "--plan"}, "usage_missing_value"}, {[]string{"build", "--json=true"}, "usage_invalid_value"},
		{[]string{"build", "--fit-to=inherit", "a"}, "usage_invalid_value"}, {[]string{"build", "--overwrite=true", "a"}, "usage_invalid_value"},
		{[]string{"build", "--plan=x", "a"}, "usage_conflict"}, {[]string{"build", "--plan=x", "--blank"}, "usage_conflict"},
		{[]string{"check", "--base-dir=x", "a"}, "usage_conflict"}, {[]string{"build", "-o", "a", "--output=b", "c"}, "usage_conflict"},
		{[]string{"build"}, "usage_missing_input"}, {[]string{"schema"}, "usage_invalid_value"}, {[]string{"schema", "other"}, "usage_invalid_value"},
		{[]string{"version", "--report=x"}, "usage_unknown_option"}, {[]string{"version", "x"}, "usage_conflict"},
		{[]string{"help", "unknown"}, "usage_unknown_command"}, {[]string{"build", string([]byte{0xff})}, "usage_invalid_value"},
	} {
		t.Run(strings.Join(tc.args, " "), func(t *testing.T) {
			_, failure := cli.Parse(tc.args)
			if failure == nil || len(failure.Diagnostics) != 1 || failure.Diagnostics[0].Code.String() != tc.code {
				t.Fatalf("want %s got %+v", tc.code, failure)
			}
		})
	}
}

func TestHelpAndVersionForms(t *testing.T) {
	for _, args := range [][]string{nil, {"help"}, {"--help"}, {"build", "--help"}, {"check", "-h"}, {"help", "version"}, {"schema", "--help"}} {
		c, failure := cli.Parse(args)
		if failure != nil || !c.Help || cli.Help(c.Name) == "" {
			t.Fatalf("help %v: %+v %+v", args, c, failure)
		}
	}
	for _, args := range [][]string{{"version"}, {"--version"}, {"version", "--json"}} {
		c, failure := cli.Parse(args)
		if failure != nil || c.Name != "version" {
			t.Fatalf("version %v: %+v %+v", args, c, failure)
		}
	}
	for _, command := range []string{"build", "check"} {
		help := cli.Help(command)
		for _, remedy := range []string{"size comes from a source", "--fit-to SIZE", "A0–A10", "Example:\n  pdfconcat " + command, "docs/CLI.md", "docs/PDF-POLICY.md", "docs/PLAN.md"} {
			if !strings.Contains(help, remedy) {
				t.Fatalf("%s help omits %q: %s", command, remedy, help)
			}
		}
		// Policy prose lives in the documentation, not in help.
		for _, prose := range []string{"FreeText", "NoRotate", "link hit areas", "optional_content"} {
			if strings.Contains(help, prose) {
				t.Fatalf("%s help repeats policy prose %q", command, prose)
			}
		}
	}
	help := cli.Help("build")
	for _, option := range []string{"--plan", "--output", "--base-dir", "--fit-to", "--fit-tolerance", "--report", "--overwrite", "--json", "--help"} {
		if !strings.Contains(help, option) {
			t.Fatalf("help omits %s", option)
		}
	}
	for _, removed := range []string{"--jobs", "--progress", "--plan-json"} {
		if strings.Contains(help, removed) {
			t.Fatalf("help advertises removed option %s", removed)
		}
	}
}

func TestUsageJSONSelectionAndFirstFailure(t *testing.T) {
	for _, tc := range []struct {
		args       []string
		json       bool
		code, item string
	}{
		{[]string{"check", "--bad", "--json"}, true, "usage_unknown_option", "argv:1"},
		{[]string{"check", "--output", "--", "--json", "--bad"}, true, "usage_unknown_option", "argv:4"},
		{[]string{"build", "-o", "--", "--bad", "--json"}, true, "usage_unknown_option", "argv:3"},
		{[]string{"check", "--bad", "--output", "--", "--json"}, true, "usage_unknown_option", "argv:1"},
		{[]string{"check", "--plan", "--", "--json", "--bad"}, true, "usage_unknown_option", "argv:4"},
		{[]string{"check", "--report", "--", "--bad", "--json"}, true, "usage_unknown_option", "argv:3"},
		{[]string{"check", "--base-dir", "--", "--bad", "--json"}, true, "usage_unknown_option", "argv:3"},
		{[]string{"check", "--fit-to", "--", "--json", "--blank"}, true, "usage_invalid_value", "argv:2"},
		{[]string{"check", "--fit-tolerance", "--json", "--blank"}, true, "usage_missing_value", "argv:1"},
		{[]string{"check", "--fit-tolerance=--json", "--blank"}, false, "usage_invalid_value", "argv:1"},
		{[]string{"check", "--fit-tolerance", "--", "--json", "--blank"}, true, "usage_invalid_value", "argv:2"},
		{[]string{"check", "--fit-tolerance=1pt", "--plan=p.json", "--json"}, true, "usage_conflict", "argv:1"},
		{[]string{"check", "--fit-to=A4", "--fit-tolerance=1pt", "--fit-tolerance=0"}, false, "usage_conflict", "argv:3"},
		{[]string{"check", "--output=--", "--bad", "--json"}, true, "usage_unknown_option", "argv:2"},
		{[]string{"check", "--bad", "--output", "--", "--", "--json"}, false, "usage_unknown_option", "argv:1"},
		{[]string{"version", "--output", "--", "--json"}, false, "usage_unknown_option", "argv:1"},
		{[]string{"--version", "--output", "--", "--json"}, false, "usage_unknown_option", "argv:1"},

		{[]string{"check", "--json", "--bad"}, true, "usage_unknown_option", "argv:2"},
		{[]string{"check", "--report=", "--json"}, true, "usage_invalid_value", "argv:1"},
		{[]string{"check", "--report", "--json"}, true, "usage_missing_value", "argv:1"},
		{[]string{"check", "--json", "--report"}, true, "usage_missing_value", "argv:2"},
		{[]string{"check", "--bad=--json"}, false, "usage_unknown_option", "argv:1"},
		{[]string{"check", "--bad", "--report=--json"}, false, "usage_unknown_option", "argv:1"},
		{[]string{"check", "--bad", "--", "--json"}, false, "usage_unknown_option", "argv:1"},
		{[]string{"check", "--json=true"}, false, "usage_invalid_value", "argv:1"},
		{[]string{"check", "--json", "--json"}, true, "usage_conflict", "argv:2"},
		{[]string{"version", "--bad", "--json"}, true, "usage_unknown_option", "argv:1"},
		{[]string{"--version", "--bad", "--json"}, true, "usage_unknown_option", "argv:1"},
		{[]string{"schema", "--bad", "--json"}, false, "usage_invalid_value", "argv:1"},
		{[]string{"unknown", "--json"}, false, "usage_unknown_command", "argv:0"},
		{[]string{"check", "--format", "text", "--json"}, true, "usage_unknown_option", "argv:1"},
	} {
		t.Run(strings.Join(tc.args, " "), func(t *testing.T) {
			c, failure := cli.Parse(tc.args)
			if c.JSON != tc.json || failure == nil || len(failure.Diagnostics) != 1 || failure.Diagnostics[0].Code.String() != tc.code || len(failure.Diagnostics[0].Items) != 1 || failure.Diagnostics[0].Items[0] != tc.item {
				t.Fatalf("%+v / %+v", c, failure)
			}
		})
	}
}

func TestHelpTopicsMatchCommandFlags(t *testing.T) {
	for _, name := range []string{"build", "check", "schema", "version", "licenses", "help"} {
		for _, args := range [][]string{{"help", name}, {name, "--help"}, {name, "-h"}} {
			command, failure := cli.Parse(args)
			if failure != nil || !command.Help || command.Name != name ||
				!strings.HasPrefix(cli.Help(command.Name), "Usage: pdfconcat "+name) {
				t.Fatalf("%v: %+v %+v", args, command, failure)
			}
		}
	}
}

func TestInvocationPreservesCommandAndOffendingArgument(t *testing.T) {
	for _, tc := range []struct {
		args                         []string
		command, code, item, message string
		json                         bool
	}{
		{[]string{"che\xffck", "--json"}, "", "usage_invalid_value", "argv:0", "valid UTF-8", false},
		{[]string{"build", "\xff.pdf", "--json"}, "build", "usage_invalid_value", "argv:1", "valid UTF-8", true},
		{[]string{"check", "--plan", "--", "\xff.pdf", "--json"}, "check", "usage_invalid_value", "argv:3", "valid UTF-8", true},
		{[]string{"check", "--", "\xff.pdf", "--json"}, "check", "usage_invalid_value", "argv:2", "valid UTF-8", false},
		{[]string{"other", "\xff.pdf", "--json"}, "", "usage_unknown_command", "argv:0", "Unknown command: other", false},
		{[]string{"--other", "\xff.pdf", "--json"}, "", "usage_unknown_option", "argv:0", "Unknown root option: --other", false},
		{[]string{"check", "--unknown-option", "\xff.pdf", "--json"}, "check", "usage_unknown_option", "argv:1", "Unknown option: --unknown-option", true},
		{[]string{"check", "\xff.pdf", "--unknown-option", "--json"}, "check", "usage_invalid_value", "argv:1", "valid UTF-8", true},
		{[]string{"check", "--report=", "\xff.pdf", "--json"}, "check", "usage_invalid_value", "argv:1", "must not be empty", true},
		{[]string{"check", "--json", "--json", "\xff.pdf"}, "check", "usage_conflict", "argv:2", "may be used only once", true},
		{[]string{"check", "--plan", "--report=\xff", "--json"}, "check", "usage_missing_value", "argv:1", "--plan needs", true},
		{[]string{"build", "-o", "\xff.pdf", "--bad", "--json"}, "build", "usage_invalid_value", "argv:2", "valid UTF-8", true},
		{[]string{"check", "--plan=\xff", "--json"}, "check", "usage_invalid_value", "argv:1", "valid UTF-8", true},
		{[]string{"check", "--report", "bad\x00name", "--json"}, "check", "usage_invalid_value", "argv:2", "without NUL", true},
		{[]string{"--help", "\xff"}, "", "usage_conflict", "argv:1", "Root help accepts no other arguments", false},
		{[]string{"licenses", "\xff"}, "", "usage_conflict", "argv:1", "licenses accepts no arguments", false},
		{[]string{"help", "\xff", "extra"}, "", "usage_invalid_value", "argv:1", "valid UTF-8", false},
		{[]string{"help", "other", "\xff"}, "", "usage_unknown_command", "argv:1", "Unknown help command: other", false},
		{[]string{"check", "--base-dir", "here", "source.pdf"}, "check", "usage_conflict", "argv:1", "requires --plan -", false},
		{[]string{"check", "--plan=file.json", "--base-dir=here"}, "check", "usage_conflict", "argv:2", "requires --plan -", false},
		{[]string{"build", "--plan", "file.json", "source.pdf", "--json"}, "build", "usage_conflict", "argv:3", "cannot be combined", true},
		{[]string{"check", "source.pdf", "--plan", "file.json"}, "check", "usage_conflict", "argv:2", "cannot be combined", false},
		{[]string{"build", "--blank", "--plan=file.json"}, "build", "usage_conflict", "argv:2", "cannot be combined", false},
		{[]string{"build", "--plan=file.json", "--blank"}, "build", "usage_conflict", "argv:2", "cannot be combined", false},
		{[]string{"schema", "plan", "result"}, "", "usage_invalid_value", "argv:2", "accepts one selector", false},
		{[]string{"schema", "unknown", "result"}, "", "usage_invalid_value", "argv:1", "requires plan or result", false},
		{[]string{"schema", "unknown", "\xff"}, "", "usage_invalid_value", "argv:1", "requires plan or result", false},
		{[]string{"schema", "plan", "\xff"}, "", "usage_invalid_value", "argv:2", "accepts one selector", false},
		{[]string{"schema", "\xff", "plan"}, "", "usage_invalid_value", "argv:1", "valid UTF-8", false},
	} {
		t.Run(strings.Join(tc.args, " "), func(t *testing.T) {
			command, failure := cli.Parse(tc.args)
			if failure == nil || len(failure.Diagnostics) != 1 || failure.Status != "invalid" || failure.Command != tc.command || command.JSON != tc.json {
				t.Fatalf("wrong invocation context: %+v / %+v", command, failure)
			}
			d := failure.Diagnostics[0]
			if d.Code.String() != tc.code || len(d.Items) != 1 || d.Items[0] != tc.item || !strings.Contains(d.Message, tc.message) {
				t.Fatalf("wrong argument attribution: %+v", d)
			}
		})
	}
}
