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

type UpdateTemplateVolumeByUUIDRequestBody struct {
	// A client-provided identifier for tracking this operation in the response.
	Id *string `json:"id,omitzero"`
	// The property to modify.
	Prop MutableTemplateVolumeProperty `json:"prop"`
	// The operation to perform. Defaults to `set`.
	Op *MutableTemplateVolumeOperation `json:"op,omitzero"`
	// The value for the update operation. The type depends on the property and operation:
	// - For "tags": array of strings
	// - For "delete_lock": boolean (SET only)
	Value *interface{} `json:"value,omitzero"`

	// AdditionalProperties captures any JSON object members that do not map to
	// an explicit field above.
	AdditionalProperties map[string]jsontext.Value `json:",embed"`
}

func (m *UpdateTemplateVolumeByUUIDRequestBody) UnmarshalJSON(data []byte) error {
	type Alias UpdateTemplateVolumeByUUIDRequestBody
	return json.Unmarshal(data, (*Alias)(m))
}

func (m UpdateTemplateVolumeByUUIDRequestBody) MarshalJSON() ([]byte, error) {
	type Alias UpdateTemplateVolumeByUUIDRequestBody
	return json.Marshal((Alias)(m))
}
