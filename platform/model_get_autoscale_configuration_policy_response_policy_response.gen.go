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

// Per-item result for a get autoscale configuration policy operation: the
// policy's fields next to the item status. An item that failed carries only
// the requested `name` with the error.
type GetAutoscaleConfigurationPolicyResponsePolicyResponse struct {
	// Indicates whether the operation was successful for this item.
	Status ResponseStatus `json:"status"`
	// An optional message providing additional information.
	Message *string `json:"message,omitzero"`
	// An optional error code.
	Error *int32 `json:"error,omitzero"`
	// The name of the policy, unique within the service group and stored in
	// lowercase. At most 31 characters of letters and digits, with single
	// hyphens inside and dots between labels, as in a DNS name without the
	// trailing dot.
	Name *string `json:"name,omitzero"`
	// The type of the policy.
	Type *AutoscalePolicyType `json:"type,omitzero"`
	// Whether the policy is enabled. Only reported in responses.
	Enabled *bool `json:"enabled,omitzero"`
	// Metric to scale on. Only for `step` policies; defaults to `cpu`.
	Metric *StepPolicyMetric `json:"metric,omitzero"`
	// The type of adjustment of the steps. Only for `step` policies; defaults
	// to `change`.
	AdjustmentType *AdjustmentType `json:"adjustment_type,omitzero"`
	// The steps of the policy, between 1 and 4. Each step defines an
	// adjustment value and optional bounds; steps must be sorted, must not
	// overlap and must leave no gaps. Required for `step` policies, and only
	// valid for them.
	Steps []AutoscalePolicyStep `json:"steps,omitzero"`
	// Time in milliseconds after which an idle instance is deleted. Required
	// for `idle` policies, and only valid for them.
	IdleTimeMs *int64 `json:"idle_time_ms,omitzero"`
	// Number of requests after which a new instance is created. Required for
	// `create` policies, and only valid for them.
	NumRequests *int64 `json:"num_requests,omitzero"`
	// Whether to replace the instance that went over `num_requests`. Only for
	// `create` policies.
	Replace *bool `json:"replace,omitzero"`

	// AdditionalProperties captures any JSON object members that do not map to
	// an explicit field above.
	AdditionalProperties map[string]jsontext.Value `json:",embed"`
}

func (m *GetAutoscaleConfigurationPolicyResponsePolicyResponse) UnmarshalJSON(data []byte) error {
	type Alias GetAutoscaleConfigurationPolicyResponsePolicyResponse
	return json.Unmarshal(data, (*Alias)(m))
}

func (m GetAutoscaleConfigurationPolicyResponsePolicyResponse) MarshalJSON() ([]byte, error) {
	type Alias GetAutoscaleConfigurationPolicyResponsePolicyResponse
	return json.Marshal((Alias)(m))
}
