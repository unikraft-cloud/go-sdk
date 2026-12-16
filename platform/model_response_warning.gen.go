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

// A warning about an API request, such as the use of a deprecated field.
type ResponseWarning struct {
	// The type of the warning. Not set for a generic warning.
	Type *ResponseWarningType `json:"type,omitzero"`
	// The description of the warning.
	Message string `json:"message"`

	// AdditionalProperties captures any JSON object members that do not map to
	// an explicit field above.
	AdditionalProperties map[string]jsontext.Value `json:",embed"`
}

func (m *ResponseWarning) UnmarshalJSON(data []byte) error {
	type Alias ResponseWarning
	return json.Unmarshal(data, (*Alias)(m))
}

func (m ResponseWarning) MarshalJSON() ([]byte, error) {
	type Alias ResponseWarning
	return json.Marshal((Alias)(m))
}
