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

// The response message for creating an autoscale configuration policy.
type CreateAutoscaleConfigurationPolicyResponse struct {
	// The status of the response.
	Status ResponseStatus `json:"status"`
	// An optional message providing additional information about the status.
	Message *string `json:"message,omitzero"`
	// The response data for this request.
	Data *CreateAutoscaleConfigurationPolicyResponseData `json:"data,omitzero"`
	// A list of errors which may have occurred during the request.
	Errors []ResponseError `json:"errors,omitzero"`
	// A list of warnings about the request, set also on failed requests.
	Warnings []ResponseWarning `json:"warnings,omitzero"`
	// The operation time in microseconds.
	OpTimeUs *uint64 `json:"op_time_us,omitzero"`

	// AdditionalProperties captures any JSON object members that do not map to
	// an explicit field above.
	AdditionalProperties map[string]jsontext.Value `json:",embed"`
}

func (m *CreateAutoscaleConfigurationPolicyResponse) UnmarshalJSON(data []byte) error {
	type Alias CreateAutoscaleConfigurationPolicyResponse
	return json.Unmarshal(data, (*Alias)(m))
}

func (m CreateAutoscaleConfigurationPolicyResponse) MarshalJSON() ([]byte, error) {
	type Alias CreateAutoscaleConfigurationPolicyResponse
	return json.Marshal((Alias)(m))
}
