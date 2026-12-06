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
	"testing"
)

func TestResultOk(t *testing.T) {
	want := "hello"
	r := Ok(want)

	if !r.OK() {
		t.Fatal("Ok result should be OK")
	}

	if got := r.Value(); got != want {
		t.Errorf("Value() = %q, want %q", got, want)
	}

	if !r.Status().OK() {
		t.Error("Status() should be OK")
	}
}

func TestResultErr(t *testing.T) {
	s := NotFoundStatus(1001, "user not found")
	r := Err[string](s)

	if r.OK() {
		t.Fatal("Err result should not be OK")
	}

	if got := r.Status(); got.String() != s.String() {
		t.Errorf("Status() = %q, want %q", got, s)
	}
}

func TestResultZeroValue(t *testing.T) {
	var r Result[int]

	if r.OK() {
		t.Fatal("zero-value Result should not be OK")
	}

	s := r.Status()
	if s.OK() {
		t.Fatal("zero-value Result should return a non-OK Status")
	}
}

func TestResultGet(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		r := Ok(42)

		got, ok := r.Get()
		if !ok {
			t.Fatal("Get() should succeed")
		}

		if got != 42 {
			t.Errorf("Get() = %d, want 42", got)
		}
	})

	t.Run("failure", func(t *testing.T) {
		r := Err[int](NotFoundStatus(1001, "not found"))

		got, ok := r.Get()
		if ok {
			t.Fatal("Get() should fail")
		}

		if got != 0 {
			t.Errorf("Get() = %d, want zero value", got)
		}
	})
}

func TestResultValue(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		r := Ok(42)

		if got := r.Value(); got != 42 {
			t.Errorf("Value() = %d, want 42", got)
		}
	})

	t.Run("failure", func(t *testing.T) {
		r := Err[int](NotFoundStatus(1001, "not found"))

		defer func() {
			if recover() == nil {
				t.Fatal("Value() should panic on failed Result")
			}
		}()

		_ = r.Value()
	})
}

func TestResultUnpack(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		r := Ok(42)

		value, s := r.Unpack()

		if value != 42 {
			t.Errorf("value = %d, want 42", value)
		}

		if !s.OK() {
			t.Errorf("status = %v, want OK", s)
		}
	})

	t.Run("failure", func(t *testing.T) {
		want := NotFoundStatus(1001, "not found")
		r := Err[int](want)

		value, s := r.Unpack()

		if value != 0 {
			t.Errorf("value = %d, want zero value", value)
		}

		if s.String() != want.String() {
			t.Errorf("status = %v, want %v", s, want)
		}
	})
}

func TestResultErrWithOkStatus(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("Err() with OK status should panic")
		}
	}()

	_ = Err[int](OkStatus())
}

func TestResultStatus(t *testing.T) {
	s := InternalStatus(2001, "internal error")
	r := Err[int](s)

	got := r.Status()

	if got.Classify != s.Classify {
		t.Errorf("Classify = %v, want %v", got.Classify, s.Classify)
	}

	if got.Code != s.Code {
		t.Errorf("Code = %d, want %d", got.Code, s.Code)
	}

	if got.Message != s.Message {
		t.Errorf("Message = %q, want %q", got.Message, s.Message)
	}
}
