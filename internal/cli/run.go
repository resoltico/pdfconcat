// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2026 Ervins Strauhmanis

package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/resoltico/pdfconcat/internal/app"
	"github.com/resoltico/pdfconcat/internal/legal"
)

// Host supplies process capabilities without coupling the CLI to process globals.
type Host struct {
	BuildMetadata     BuildMetadata
	InspectionWorkers int
	WorkingDir        func() (string, error)
	SourceDateEpoch   func() (string, bool)
	ReleaseOverride   string
}

func operationHint(name string) app.Operation {
	if name == "check" {
		return app.Check
	}
	if name == "build" {
		return app.Build
	}
	return ""
}

// Run adapts arguments, streams and host capabilities to the shared app.
func Run(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer, host Host) int {
	command, failure := Parse(args)
	out := &recordingWriter{w: stdout}
	stdout = out
	// failed reports what kept the command from delivering its output. No
	// result can carry it, so the CLI words it; stderr may be broken too.
	failed := func(err error) int {
		if out.err != nil {
			_, _ = fmt.Fprintf(stderr, "error: Writing to standard output failed. [detail %s]\n", terminalSafe(out.err.Error()))
		} else {
			_, _ = fmt.Fprintf(stderr, "error: %s\n", terminalSafe(err.Error()))
		}
		return 1
	}
	render := func(r app.Result) int {
		if err := renderFinal(stdout, stderr, r, command.JSON); err != nil {
			return failed(err)
		}
		return ExitCode(r.Status)
	}
	if failure != nil {
		if command.JSON {
			return render(*failure)
		}
		groups, _ := failure.Full().SummaryGroups()
		for _, g := range groups {
			if _, err := fmt.Fprintln(stderr, diagnosticText(g, nil)); err != nil {
				return 1
			}
		}
		help := "pdfconcat help"
		if knownCommand(command.Name) {
			help += " " + command.Name
		}
		if _, err := fmt.Fprintf(stderr, "Run %q for usage.\n", help); err != nil {
			return 1
		}
		return ExitCode(failure.Status)
	}
	query := func(err error) int {
		if err != nil {
			return failed(err)
		}
		return 0
	}
	if command.Help {
		_, err := io.WriteString(stdout, Help(command.Name))
		return query(err)
	}
	if command.Name == "schema" {
		data, err := app.Schema(app.SchemaKind(command.Schema))
		if err == nil {
			_, err = stdout.Write(append(data, '\n'))
		}
		return query(err)
	}
	if command.Name == "licenses" {
		text, err := legal.Text()
		if err == nil {
			_, err = io.WriteString(stdout, text)
		}
		return query(err)
	}
	if command.Name == "version" {
		v, err := Version(host.BuildMetadata, host.ReleaseOverride)
		if err == nil {
			switch {
			case command.JSON:
				err = JSON(stdout, v)
			case command.ShortVersion:
				_, err = fmt.Fprintf(stdout, "pdfconcat %s\n", v.Version)
			default:
				_, err = fmt.Fprintf(stdout, "pdfconcat %s (%s, %s, %s)\n", v.Version, v.Commit, v.Go, v.Platform)
			}
		}
		return query(err)
	}
	if host.WorkingDir == nil {
		return render(InvocationFailure(operationHint(command.Name), WorkingDirectoryUnavailable, "no host provider", ""))
	}
	cwd, err := host.WorkingDir()
	if err != nil {
		return render(InvocationFailure(operationHint(command.Name), WorkingDirectoryUnavailable, hostErrorText(err), ""))
	}

	var input app.Input
	if command.Plan != "" {
		if command.Plan == "-" {
			data, err := readStdin(ctx, stdin, app.MaxPlanBytes)
			if err != nil {
				kind := PlanUnreadable
				if ctx.Err() != nil || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
					kind = Interrupted
				}
				return render(InvocationFailure(operationHint(command.Name), kind, hostErrorText(err), ""))
			}
			input = app.PlanBytes{Data: data, Label: "<stdin>", BaseDir: command.BaseDir}
		} else {
			input = app.PlanFile{Path: command.Plan}
		}
	} else {
		items := make(app.Items, 0, len(command.Operands))
		for _, operand := range command.Operands {
			ref := fmt.Sprintf("argv:%d", operand.Index)
			if operand.Blank {
				items = append(items, app.BlankItem{Ref: ref})
			} else {
				items = append(items, app.SourceItem{Ref: ref, Path: operand.Path})
			}
		}
		input = items
	}

	var epoch *string
	if host.SourceDateEpoch != nil {
		if value, present := host.SourceDateEpoch(); present {
			epoch = &value
		}
	}
	request := app.Request{InspectionWorkers: host.InspectionWorkers, SourceDateEpoch: epoch, Operation: operationHint(command.Name), Input: input, WorkingDir: cwd, Output: command.Output, Report: command.Report, Overwrite: command.Overwrite}
	request.Fitting = command.Fitting
	request.Detail = app.PreviewResult
	if command.JSON {
		request.Detail = app.SummaryResult
	}
	return render(app.Execute(ctx, request))
}

// recordingWriter keeps the first error its writer returned, so a failed
// write to standard output can be told apart from other failures.
type recordingWriter struct {
	w   io.Writer
	err error
}

func (r *recordingWriter) Write(p []byte) (int, error) {
	n, err := r.w.Write(p)
	if err != nil && r.err == nil {
		r.err = err
	}
	return n, err
}

// hostErrorText makes a host error's text valid invocation text: valid UTF-8
// with NUL spelled out.
func hostErrorText(err error) string {
	return strings.ReplaceAll(strings.ToValidUTF8(err.Error(), "\uFFFD"), "\x00", `\x00`)
}
