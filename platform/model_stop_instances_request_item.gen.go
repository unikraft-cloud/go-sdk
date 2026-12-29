// This file is auto-generated. DO NOT EDIT.
// SPDX-License-Identifier: BSD-3-Clause
// Copyright (c) 2025, Unikraft GmbH.
// Licensed under the BSD-3-Clause License (the "License").
// You may not use this file except in compliance with the License.

package platform

import (
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"time"
)

var _ time.Time

// A single request item to stop an instance.
type StopInstancesRequestItem struct {
	// The UUID of the resource.
	Uuid *string `json:"uuid,omitzero"`
	// The name of the resource.
	Name *string `json:"name,omitzero"`
	// Whether to immediately force stop the instance. Cannot be combined with
	// a non-zero `drain_timeout_ms`.
	Force *bool `json:"force,omitzero"`
	// Timeout for draining connections in milliseconds.
	// No draining will occur if set to 0. The instance
	// does not receive new connections in the draining
	// phase. The instance is stopped when the last
	// connection has been closed or the timeout expired.
	// The maximum timeout may vary. Use -1 for the
	// largest possible value. Values below -1 are
	// rejected.
	//
	// A forced stop does not drain: with `force` set,
	// `drain_timeout_ms` must be 0 or omitted, and any
	// other value is rejected, -1 included.
	//
	// Note: This endpoint does not block. Use the wait
	// endpoint for the instance to reach the stopped
	// state.
	DrainTimeoutMs *int64 `json:"drain_timeout_ms,omitzero"`
	// Whether to perform a quick shutdown. This flag is
	// overridden by force.
	Quick *bool `json:"quick,omitzero"`
	// Only stop the instance if it is in this state.
	Ifstate *string `json:"ifstate,omitzero"`
	// If set, forces the VMM to shutdown immediately and generate a coredump.
	// Can only be used in conjunction with force.
	Dump *bool `json:"dump,omitzero"`

	// AdditionalProperties captures any JSON object members that do not map to
	// an explicit field above.
	AdditionalProperties map[string]jsontext.Value `json:",embed"`
}

func (m *StopInstancesRequestItem) UnmarshalJSON(data []byte) error {
	type Alias StopInstancesRequestItem
	return json.Unmarshal(data, (*Alias)(m))
}

func (m StopInstancesRequestItem) MarshalJSON() ([]byte, error) {
	type Alias StopInstancesRequestItem
	return json.Marshal((Alias)(m))
}
