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

type CreateAutoscaleConfigurationsRequestConfiguration struct {
	// The UUID of the resource.
	Uuid *string `json:"uuid,omitzero"`
	// The name of the resource.
	Name *string `json:"name,omitzero"`
	// The minimum number of instances to keep running. Must not be larger than
	// `max_size`, nor smaller than the minimum of the account.
	MinSize *int64 `json:"min_size,omitzero"`
	// The maximum number of instances to keep running. Must not be larger than
	// the maximum of the account.
	MaxSize *int64 `json:"max_size,omitzero"`
	// The warmup time in milliseconds for new instances. At most the
	// platform's maximum (600000 ms by default).
	WarmupTimeMs *int64 `json:"warmup_time_ms,omitzero"`
	// The cooldown time in milliseconds for the autoscale configuration. At
	// most the platform's maximum (600000 ms by default).
	CooldownTimeMs *int64 `json:"cooldown_time_ms,omitzero"`
	// The fraction of `max_size` at which the service group counts as near its
	// maximum. Once the group has that many instances, rounded up and at least
	// one, the platform reports it, in the `Autoscale-Info` response header
	// where the proxy is configured to add it. A value of 0, the default,
	// disables it.
	HighWatermark *float64 `json:"high_watermark,omitzero"`
	// The instance template the autoscale configuration creates instances
	// from. An existing template is referenced by `name` or `uuid` and used as
	// is; otherwise, the platform creates the template from `create_args`.
	Template CreateInstanceRequestTemplate `json:"template"`
	// The policies to apply to the autoscale configuration. Policy names must
	// be unique, ignoring case.
	Policies []AutoscalePolicy `json:"policies,omitzero"`

	// AdditionalProperties captures any JSON object members that do not map to
	// an explicit field above.
	AdditionalProperties map[string]jsontext.Value `json:",embed"`
}

func (m *CreateAutoscaleConfigurationsRequestConfiguration) UnmarshalJSON(data []byte) error {
	type Alias CreateAutoscaleConfigurationsRequestConfiguration
	return json.Unmarshal(data, (*Alias)(m))
}

func (m CreateAutoscaleConfigurationsRequestConfiguration) MarshalJSON() ([]byte, error) {
	type Alias CreateAutoscaleConfigurationsRequestConfiguration
	return json.Marshal((Alias)(m))
}
