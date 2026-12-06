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
	"sync"

	"github.com/kumo-group/kmdadmin/pkg/status"
)

var (
	g_statusMu sync.RWMutex
	g_status   = status.UnknownStatus(0, "bootstrap not initialized")
	cached     = false
)

// SetBootstrapStatus updates the current bootstrap status.
// A successful status is cached to allow lock-free checks.
// Failed statuses are not cached, so subsequent checks can retrieve
// the latest status.
func SetBootstrapStatus(s status.Status) {
	g_statusMu.Lock()
	defer g_statusMu.Unlock()

	g_status = s
	cached = g_status.OK()
}

// BootstrapStatus returns the current bootstrap status.
// If bootstrap has already succeeded, it returns an OK status directly
// without acquiring the lock.
func BootstrapStatus() status.Status {
	if cached {
		return status.OkStatus()
	}

	g_statusMu.RLock()
	defer g_statusMu.RUnlock()

	return g_status
}

// HasBootstrap reports whether bootstrap has completed successfully.
// It first checks the cached success flag without acquiring the lock.
// If success has not been cached, it locks and checks the current status.
// Only successful results are cached; failures are checked again on
// subsequent calls.
func HasBootstrap() bool {
	if cached {
		return true
	}

	g_statusMu.Lock()
	defer g_statusMu.Unlock()

	cached = g_status.OK()

	return cached
}
