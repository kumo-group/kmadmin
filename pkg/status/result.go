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

import "fmt"

// Result represents either a value or an error status.
type Result[T any] struct {
	value    T
	status   Status
	hasValue bool
}

// Ok creates a successful Result containing value.
func Ok[T any](value T) Result[T] {
	return Result[T]{
		value:    value,
		status:   OkStatus(),
		hasValue: true,
	}
}

// Err creates a failed Result containing status.
func Err[T any](s Status) Result[T] {
	if s.OK() {
		panic("status: Err requires a non-success Status")
	}

	return Result[T]{
		status: s,
	}
}

// OK reports whether the Result contains a valid value.
func (r Result[T]) OK() bool {
	return r.hasValue && r.status.OK()
}

// Status returns the underlying status.
func (r Result[T]) Status() Status {
	if !r.hasValue && r.status.OK() {
		return UnknownStatus(0, "uninitialized Result")
	}
	return r.status
}

// Get returns the value and whether it is valid.
func (r Result[T]) Get() (T, bool) {
	if !r.OK() {
		var zero T
		return zero, false
	}
	return r.value, true
}

// Value returns the contained value.
// It panics if the Result is not successful.
func (r Result[T]) Value() T {
	if !r.OK() {
		panic(fmt.Sprintf("status: access value of failed Result: %s", r.Status()))
	}
	return r.value
}

// Unpack returns the value and status.
func (r Result[T]) Unpack() (T, Status) {
	if !r.OK() {
		var zero T
		return zero, r.Status()
	}
	return r.value, OkStatus()
}
