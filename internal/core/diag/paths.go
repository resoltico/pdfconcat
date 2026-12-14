// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2026 Ervins Strauhmanis

package diag

import "errors"

// PathCause is a classified reason a user-supplied path cannot be used. The
// files adapter derives it from path grammar and native errors; the core
// decides what it means for each path role.
type PathCause uint8

// Path causes. PathCauseUnknown is an environment fault, not a user input error.
const (
	PathCauseUnknown PathCause = iota
	PathEmpty
	PathDriveRelative
	PathRootedWithoutDrive
	PathInvalidCharacter
	PathStreamSyntax
	PathAlteredName
	PathReservedName
	PathTooLong
	PathNotFound
	PathAccessDenied
	PathInUse
	PathNotDirectory
	PathNotRegular
)

// PathRole names what a path is used for.
type PathRole uint8

// Path roles.
const (
	SourcePath PathRole = iota
	PlanPath
	FontPath
	OutputPath
	ReportPath
)

// PathError carries a classified path cause with its native evidence.
type PathError struct {
	Cause PathCause
	Err   error
}

func (e *PathError) Error() string { return e.Err.Error() }
func (e *PathError) Unwrap() error { return e.Err }

var pathMessages = map[PathCause]*Message{
	PathEmpty: message("path_empty", "The path is empty or contains a NUL character.", "Give a nonempty path."),
	PathDriveRelative: message("path_drive_relative",
		"The path names a drive without a root, such as C:file, so it depends on that drive's current folder.",
		`Use an absolute path such as C:\folder\file, or an ordinary relative path.`),
	PathRootedWithoutDrive: message("path_rooted_without_drive",
		`The path starts at the root of the current drive, such as \folder\file, without naming the drive.`,
		`Use an absolute path such as C:\folder\file, or an ordinary relative path.`),
	PathInvalidCharacter: message("path_invalid_character",
		"The path contains a character that Windows does not allow in file names.",
		`Remove < > " | ? * and control characters from the names in the path.`),
	PathStreamSyntax: message("path_stream_syntax",
		"The path uses alternate data stream syntax (name:stream), which does not name a separate file.",
		"Remove the colon from the file name."),
	PathAlteredName: message("path_altered_name",
		"A name in the path ends with a dot or space, which Windows would silently remove.",
		"Remove trailing dots and spaces from each name in the path."),
	PathReservedName: message("path_reserved_name",
		"A name in the path is reserved by Windows for a device, such as CON or NUL.",
		"Choose a different file name."),
	PathTooLong: message("path_too_long",
		"The path or a name in it is too long for the file system.",
		"Shorten the path or the names in it."),
	PathNotFound: message("path_not_found",
		"The file or a folder in its path does not exist.",
		"Check the path for typing errors and that the file exists."),
	PathAccessDenied: message("path_access_denied",
		"Access is denied, or the file or its folder is read-only.",
		"Grant access, clear the read-only attribute, or choose another location."),
	PathInUse: message("path_in_use",
		"Another program has the file open.",
		"Close the file in the other program and run the command again."),
	PathNotDirectory: message("path_not_directory",
		"A name in the path that must be a folder is a file.",
		"Check the folders in the path."),
	PathNotRegular: message("path_not_regular",
		"The path does not name a regular file.",
		"Name a regular file, not a folder, device or pipe."),
}

var pathUnusable = message("path_unusable", "The path could not be used.", "")

// PathExplanation explains a path failure; native text is detail only.
func PathExplanation(err error) Explanation {
	var path *PathError
	if errors.As(err, &path) {
		if m, ok := pathMessages[path.Cause]; ok {
			return m.say().WithDetail(path.Err.Error())
		}
	}
	return pathUnusable.say().WithDetail(err.Error())
}

// PathCode classifies a path failure for its role: every user-path cause is
// invalid input. It reports false for environment faults, which stay with
// the caller's failure code.
func PathCode(role PathRole, err error) (Code, bool) {
	var path *PathError
	if !errors.As(err, &path) {
		return Code{}, false
	}
	switch path.Cause {
	case PathCauseUnknown:
		return Code{}, false
	case PathEmpty, PathDriveRelative, PathRootedWithoutDrive, PathInvalidCharacter,
		PathStreamSyntax, PathAlteredName, PathReservedName, PathTooLong:
		return PathInvalid, true
	case PathNotFound, PathAccessDenied, PathInUse, PathNotDirectory, PathNotRegular:
	}
	switch role {
	case SourcePath:
		return SourceInputInvalid, true
	case PlanPath:
		return PlanInputInvalid, true
	case FontPath:
		return FontInputInvalid, true
	case OutputPath, ReportPath:
	}
	// A destination's absence or kind is observed by its own checks; at
	// publication those errors concern the private staged file instead.
	if path.Cause != PathAccessDenied && path.Cause != PathInUse {
		return Code{}, false
	}
	if role == ReportPath {
		return ReportUnavailable, true
	}
	return OutputUnavailable, true
}

// PathFailure reports an input or destination path failure for its role,
// keeping fallback for environment faults.
func PathFailure(role PathRole, fallback Code, err error, file string) Diagnostic {
	code, ok := PathCode(role, err)
	if !ok {
		code = fallback
	}
	d := Report(code, PathExplanation(err))
	d.File = file
	return d
}
