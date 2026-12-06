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

package bootstrap

import (
	"testing"

	"github.com/kumo-group/kmdadmin/pkg/status"
)

// resetBootstrapState resets global bootstrap state before each test.
func resetBootstrapState() {
	g_statusMu.Lock()
	defer g_statusMu.Unlock()

	g_status = status.UnknownStatus(0, "bootstrap not initialized")
	cached = false
}

func TestBootstrapInitialStatus(t *testing.T) {
	resetBootstrapState()

	if HasBootstrap() {
		t.Fatal("HasBootstrap() = true, want false")
	}

	if cached {
		t.Fatal("cached = true after checking an uninitialized status")
	}

	got := BootstrapStatus()
	if got.OK() {
		t.Fatal("BootstrapStatus() returned OK for an uninitialized status")
	}
}

func TestSetBootstrapStatusSuccess(t *testing.T) {
	resetBootstrapState()

	SetBootstrapStatus(status.OkStatus())

	if !cached {
		t.Fatal("cached = false, want true")
	}

	if !HasBootstrap() {
		t.Fatal("HasBootstrap() = false, want true")
	}

	if !BootstrapStatus().OK() {
		t.Fatal("BootstrapStatus() is not OK")
	}
}

func TestSetBootstrapStatusFailure(t *testing.T) {
	resetBootstrapState()

	want := status.NotFoundStatus(1001, "resource not found")
	SetBootstrapStatus(want)

	if cached {
		t.Fatal("cached = true for a failed status, want false")
	}

	if HasBootstrap() {
		t.Fatal("HasBootstrap() = true, want false")
	}

	got := BootstrapStatus()
	if got.OK() {
		t.Fatal("BootstrapStatus() returned OK for a failed status")
	}

	if got.Classify != want.Classify {
		t.Errorf("Classify = %v, want %v", got.Classify, want.Classify)
	}

	if got.Code != want.Code {
		t.Errorf("Code = %d, want %d", got.Code, want.Code)
	}

	if got.Message != want.Message {
		t.Errorf("Message = %q, want %q", got.Message, want.Message)
	}

	if cached {
		t.Fatal("cached = true after checking a failed status")
	}
}

func TestBootstrapFailureThenSuccess(t *testing.T) {
	resetBootstrapState()

	failed := status.NotFoundStatus(1001, "resource not found")
	SetBootstrapStatus(failed)

	if HasBootstrap() {
		t.Fatal("HasBootstrap() = true after setting failure")
	}

	if cached {
		t.Fatal("failed status should not be cached")
	}

	SetBootstrapStatus(status.OkStatus())

	if !cached {
		t.Fatal("successful status was not cached")
	}

	if !HasBootstrap() {
		t.Fatal("HasBootstrap() = false after setting success")
	}

	if !BootstrapStatus().OK() {
		t.Fatal("BootstrapStatus() is not OK after setting success")
	}
}

func TestBootstrapSuccessThenFailure(t *testing.T) {
	resetBootstrapState()

	SetBootstrapStatus(status.OkStatus())

	if !HasBootstrap() {
		t.Fatal("HasBootstrap() = false after setting success")
	}

	SetBootstrapStatus(status.InternalStatus(1002, "initialization failed"))

	if cached {
		t.Fatal("cached = true after setting failure")
	}

	if HasBootstrap() {
		t.Fatal("HasBootstrap() = true after setting failure")
	}

	got := BootstrapStatus()
	if got.OK() {
		t.Fatal("BootstrapStatus() returned OK after setting failure")
	}
}

func TestBootstrapRepeatedFailureChecks(t *testing.T) {
	resetBootstrapState()

	want := status.UnavailableStatus(1003, "service unavailable")
	SetBootstrapStatus(want)

	for i := 0; i < 5; i++ {
		if HasBootstrap() {
			t.Fatalf("HasBootstrap() = true on check %d, want false", i+1)
		}

		if cached {
			t.Fatalf("cached = true after failed check %d", i+1)
		}
	}
}
