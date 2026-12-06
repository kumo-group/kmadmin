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
	"strings"
	"testing"
)

func TestStatusCodeString(t *testing.T) {
	tests := []struct {
		code StatusCode
		want string
	}{
		{CodeSuccess, "Success"},
		{CodeCancelled, "Cancelled"},
		{CodeUnknown, "Unknown"},
		{CodeInvalidArgument, "InvalidArgument"},
		{CodeDeadlineExceeded, "DeadlineExceeded"},
		{CodeNotFound, "NotFound"},
		{CodeAlreadyExists, "AlreadyExists"},
		{CodePermissionDenied, "PermissionDenied"},
		{CodeResourceExhausted, "ResourceExhausted"},
		{CodeFailedPrecondition, "FailedPrecondition"},
		{CodeAborted, "Aborted"},
		{CodeOutOfRange, "OutOfRange"},
		{CodeUnimplemented, "Unimplemented"},
		{CodeInternal, "Internal"},
		{CodeUnavailable, "Unavailable"},
		{CodeDataLoss, "DataLoss"},
		{CodeUnauthenticated, "Unauthenticated"},
		{StatusCode(255), "UnknownStatusCode(255)"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			if got := tt.code.String(); got != tt.want {
				t.Errorf("String() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestOkStatus(t *testing.T) {
	s := OkStatus()

	if !s.OK() {
		t.Fatal("OkStatus() should be OK")
	}

	if s.Classify != CodeSuccess {
		t.Errorf("Classify = %v, want %v", s.Classify, CodeSuccess)
	}

	if s.Code != 0 {
		t.Errorf("Code = %d, want 0", s.Code)
	}

	if s.Message != "" {
		t.Errorf("Message = %q, want empty", s.Message)
	}

	if got := s.String(); got != "OK" {
		t.Errorf("String() = %q, want %q", got, "OK")
	}
}

func TestStatusZeroValue(t *testing.T) {
	var s Status

	if !s.OK() {
		t.Fatal("zero-value Status should be OK")
	}

	if s.Classify != CodeSuccess {
		t.Errorf("Classify = %v, want %v", s.Classify, CodeSuccess)
	}
}

func TestStatusFactories(t *testing.T) {
	tests := []struct {
		name     string
		create   func(int, string, ...any) Status
		classify StatusCode
	}{
		{"Cancelled", CancelledStatus, CodeCancelled},
		{"Unknown", UnknownStatus, CodeUnknown},
		{"InvalidArgument", InvalidArgumentStatus, CodeInvalidArgument},
		{"DeadlineExceeded", DeadlineExceededStatus, CodeDeadlineExceeded},
		{"NotFound", NotFoundStatus, CodeNotFound},
		{"AlreadyExists", AlreadyExistsStatus, CodeAlreadyExists},
		{"PermissionDenied", PermissionDeniedStatus, CodePermissionDenied},
		{"ResourceExhausted", ResourceExhaustedStatus, CodeResourceExhausted},
		{"FailedPrecondition", FailedPreconditionStatus, CodeFailedPrecondition},
		{"Aborted", AbortedStatus, CodeAborted},
		{"OutOfRange", OutOfRangeStatus, CodeOutOfRange},
		{"Unimplemented", UnimplementedStatus, CodeUnimplemented},
		{"Internal", InternalStatus, CodeInternal},
		{"Unavailable", UnavailableStatus, CodeUnavailable},
		{"DataLoss", DataLossStatus, CodeDataLoss},
		{"Unauthenticated", UnauthenticatedStatus, CodeUnauthenticated},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := tt.create(1001, "test error: %d", 42)

			if s.OK() {
				t.Fatal("error status should not be OK")
			}

			if s.Classify != tt.classify {
				t.Errorf("Classify = %v, want %v", s.Classify, tt.classify)
			}

			if s.Code != 1001 {
				t.Errorf("Code = %d, want 1001", s.Code)
			}

			if s.Message != "test error: 42" {
				t.Errorf("Message = %q, want %q", s.Message, "test error: 42")
			}
		})
	}
}

func TestStatusCustomCode(t *testing.T) {
	s := NotFoundStatus(0, "not found")

	if s.OK() {
		t.Fatal("NotFoundStatus with code 0 should not be OK")
	}

	s = NotFoundStatus(1001, "not found")
	if s.OK() {
		t.Fatal("NotFoundStatus should not be OK")
	}
}

func TestStatusString(t *testing.T) {
	s := NotFoundStatus(1002, "user %d not found", 123)

	want := `NotFound(5): code=1002, message="user 123 not found"`

	if got := s.String(); got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
}

func TestStatusStringWithStack(t *testing.T) {
	s := NotFoundStatus(1002, "user not found")
	s.PushStackAt("/app/user.go", 42)
	s.PushStackAt("/app/handler.go", 18)

	got := s.String()

	for _, want := range []string{
		`NotFound(5): code=1002`,
		`message="user not found"`,
		`at /app/user.go:42`,
		`at /app/handler.go:18`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("String() = %q, missing %q", got, want)
		}
	}
}

func TestStatusPushStack(t *testing.T) {
	s := NotFoundStatus(1001, "not found")
	s.PushStack()

	if len(s.Stacks) != 1 {
		t.Fatalf("Stacks length = %d, want 1", len(s.Stacks))
	}

	frame := s.Stacks[0]

	if frame.File == "" {
		t.Error("StackFrame.File should not be empty")
	}

	if frame.Line <= 0 {
		t.Errorf("StackFrame.Line = %d, want positive number", frame.Line)
	}

	if !strings.HasSuffix(frame.File, "status_test.go") {
		t.Errorf("StackFrame.File = %q, want suffix status_test.go", frame.File)
	}
}

func TestStatusPushStackAt(t *testing.T) {
	s := NotFoundStatus(1001, "not found")

	got := s.PushStackAt("/app/user.go", 42)

	if got != &s {
		t.Error("PushStackAt should return the receiver")
	}

	if len(s.Stacks) != 1 {
		t.Fatalf("Stacks length = %d, want 1", len(s.Stacks))
	}

	if s.Stacks[0] != (StackFrame{
		File: "/app/user.go",
		Line: 42,
	}) {
		t.Errorf("StackFrame = %+v, unexpected", s.Stacks[0])
	}
}

func TestStatusPushStackMultiple(t *testing.T) {
	s := NotFoundStatus(1001, "not found")

	s.PushStackAt("/app/a.go", 10)
	s.PushStackAt("/app/b.go", 20)
	s.PushStackAt("/app/c.go", 30)

	if len(s.Stacks) != 3 {
		t.Fatalf("Stacks length = %d, want 3", len(s.Stacks))
	}

	if s.Stacks[0].File != "/app/a.go" {
		t.Errorf("first frame = %+v", s.Stacks[0])
	}

	if s.Stacks[2].File != "/app/c.go" {
		t.Errorf("last frame = %+v", s.Stacks[2])
	}
}

func TestStatusError(t *testing.T) {
	s := NotFoundStatus(1001, "user not found")

	want := `NotFound(5): code=1001, message="user not found"`

	if got := s.Error(); got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}

	if got := fmt.Sprint(s); got != want {
		t.Errorf("fmt.Sprint(Status) = %q, want %q", got, want)
	}
}
