// SPDX-License-Identifier: BSD-3-Clause
// Copyright (c) 2026, Unikraft GmbH.
// Licensed under the BSD-3-Clause License (the "License").
// You may not use this file except in compliance with the License.

package platform

import (
	"context"

	"unikraft.com/x/log"
)

// LogWarning logs the warning of an API response as a warning on the logger
// of ctx. It is the default warning handler of a client.
func LogWarning(ctx context.Context, w ResponseWarning) {
	ev := log.G(ctx).Warn()
	if w.Type != nil {
		ev = ev.Str("type", string(*w.Type))
	}
	ev.Msg(w.Message)
}
