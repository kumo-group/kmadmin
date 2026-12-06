// Copyright (C) 2026 Kumo inc. and its affiliates. All Rights Reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//	http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//

package status

import (
	"fmt"
	"runtime"
	"strings"
)

// StatusCode represents the standard classification of a status.
type StatusCode uint8

const (
	CodeSuccess StatusCode = iota
	CodeCancelled
	CodeUnknown
	CodeInvalidArgument
	CodeDeadlineExceeded
	CodeNotFound
	CodeAlreadyExists
	CodePermissionDenied
	CodeResourceExhausted
	CodeFailedPrecondition
	CodeAborted
	CodeOutOfRange
	CodeUnimplemented
	CodeInternal
	CodeUnavailable
	CodeDataLoss
	CodeUnauthenticated
)

func (c StatusCode) String() string {
	switch c {
	case CodeSuccess:
		return "Success"
	case CodeCancelled:
		return "Cancelled"
	case CodeUnknown:
		return "Unknown"
	case CodeInvalidArgument:
		return "InvalidArgument"
	case CodeDeadlineExceeded:
		return "DeadlineExceeded"
	case CodeNotFound:
		return "NotFound"
	case CodeAlreadyExists:
		return "AlreadyExists"
	case CodePermissionDenied:
		return "PermissionDenied"
	case CodeResourceExhausted:
		return "ResourceExhausted"
	case CodeFailedPrecondition:
		return "FailedPrecondition"
	case CodeAborted:
		return "Aborted"
	case CodeOutOfRange:
		return "OutOfRange"
	case CodeUnimplemented:
		return "Unimplemented"
	case CodeInternal:
		return "Internal"
	case CodeUnavailable:
		return "Unavailable"
	case CodeDataLoss:
		return "DataLoss"
	case CodeUnauthenticated:
		return "Unauthenticated"
	default:
		return fmt.Sprintf("UnknownStatusCode(%d)", c)
	}
}

// StackFrame represents a source location in the error propagation stack.
type StackFrame struct {
	File string
	Line int
}

// Status represents the result of an operation.
type Status struct {
	Classify StatusCode
	Code     int
	Message  string
	Stacks   []StackFrame
}

// OK reports whether the status represents success.
func (s Status) OK() bool {
	return s.Classify == CodeSuccess
}

// Error returns the status message.
func (s Status) Error() string {
	return s.String()
}

func (s Status) String() string {
	if s.OK() {
		return "OK"
	}

	var b strings.Builder

	fmt.Fprintf(&b, "%s(%d): code=%d",
		s.Classify, s.Classify, s.Code)

	if s.Message != "" {
		fmt.Fprintf(&b, ", message=%q", s.Message)
	}

	for _, frame := range s.Stacks {
		fmt.Fprintf(&b, "\n  at %s:%d", frame.File, frame.Line)
	}

	return b.String()
}

// PushStack appends the caller's source location.
func (s *Status) PushStack() *Status {
	_, file, line, ok := runtime.Caller(1)
	if ok {
		s.Stacks = append(s.Stacks, StackFrame{
			File: file,
			Line: line,
		})
	}
	return s
}

// PushStackAt appends an explicitly specified source location.
func (s *Status) PushStackAt(file string, line int) *Status {
	s.Stacks = append(s.Stacks, StackFrame{
		File: file,
		Line: line,
	})
	return s
}

// makeStatus creates a status internally.
func makeStatus(classify StatusCode, code int, format string, args ...any) Status {
	return Status{
		Classify: classify,
		Code:     code,
		Message:  fmt.Sprintf(format, args...),
	}
}

// OkStatus creates a successful status.
func OkStatus() Status {
	return Status{Classify: CodeSuccess}
}

// CancelledStatus creates a cancelled status.
func CancelledStatus(code int, format string, args ...any) Status {
	return makeStatus(CodeCancelled, code, format, args...)
}

// UnknownStatus creates an unknown status.
func UnknownStatus(code int, format string, args ...any) Status {
	return makeStatus(CodeUnknown, code, format, args...)
}

// InvalidArgumentStatus creates an invalid argument status.
func InvalidArgumentStatus(code int, format string, args ...any) Status {
	return makeStatus(CodeInvalidArgument, code, format, args...)
}

// DeadlineExceededStatus creates a deadline exceeded status.
func DeadlineExceededStatus(code int, format string, args ...any) Status {
	return makeStatus(CodeDeadlineExceeded, code, format, args...)
}

// NotFoundStatus creates a not found status.
func NotFoundStatus(code int, format string, args ...any) Status {
	return makeStatus(CodeNotFound, code, format, args...)
}

// AlreadyExistsStatus creates an already exists status.
func AlreadyExistsStatus(code int, format string, args ...any) Status {
	return makeStatus(CodeAlreadyExists, code, format, args...)
}

// PermissionDeniedStatus creates a permission denied status.
func PermissionDeniedStatus(code int, format string, args ...any) Status {
	return makeStatus(CodePermissionDenied, code, format, args...)
}

// ResourceExhaustedStatus creates a resource exhausted status.
func ResourceExhaustedStatus(code int, format string, args ...any) Status {
	return makeStatus(CodeResourceExhausted, code, format, args...)
}

// FailedPreconditionStatus creates a failed precondition status.
func FailedPreconditionStatus(code int, format string, args ...any) Status {
	return makeStatus(CodeFailedPrecondition, code, format, args...)
}

// AbortedStatus creates an aborted status.
func AbortedStatus(code int, format string, args ...any) Status {
	return makeStatus(CodeAborted, code, format, args...)
}

// OutOfRangeStatus creates an out of range status.
func OutOfRangeStatus(code int, format string, args ...any) Status {
	return makeStatus(CodeOutOfRange, code, format, args...)
}

// UnimplementedStatus creates an unimplemented status.
func UnimplementedStatus(code int, format string, args ...any) Status {
	return makeStatus(CodeUnimplemented, code, format, args...)
}

// InternalStatus creates an internal status.
func InternalStatus(code int, format string, args ...any) Status {
	return makeStatus(CodeInternal, code, format, args...)
}

// UnavailableStatus creates an unavailable status.
func UnavailableStatus(code int, format string, args ...any) Status {
	return makeStatus(CodeUnavailable, code, format, args...)
}

// DataLossStatus creates a data loss status.
func DataLossStatus(code int, format string, args ...any) Status {
	return makeStatus(CodeDataLoss, code, format, args...)
}

// UnauthenticatedStatus creates an unauthenticated status.
func UnauthenticatedStatus(code int, format string, args ...any) Status {
	return makeStatus(CodeUnauthenticated, code, format, args...)
}
