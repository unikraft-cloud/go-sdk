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

// A single update operation to be applied to a service group.
type UpdateServiceGroupsRequestItem struct {
	// The UUID of the resource.
	Uuid *string `json:"uuid,omitzero"`
	// The name of the resource.
	Name *string `json:"name,omitzero"`
	// A client-provided identifier for tracking this operation in the response.
	Id *string `json:"id,omitzero"`
	// The property to modify.
	Prop MutableServiceGroupProperty `json:"prop"`
	// The operation to perform. Defaults to `set`.
	Op *MutableServiceGroupOperation `json:"op,omitzero"`
	// The value for the update operation. The type depends on the property and operation:
	// - For "services": array of service objects, as in `services` of the create
	// request. SET replaces all services, ADD adds them, and DEL removes the services
	// with the given port and protocol, skipping those the group does not have.
	// - For "domains": array of domain objects, as in `domains` of the create request.
	// SET replaces all domains, ADD adds them, and DEL removes the domains with the given name,
	// skipping those the group does not have.
	// - For "soft_limit": integer from 1 to 65535 (SET only)
	// - For "hard_limit": integer from 1 to 65535 (SET only)
	// - For "autokill": object with time_ms field (SET only)
	Value *interface{} `json:"value,omitzero"`

	// AdditionalProperties captures any JSON object members that do not map to
	// an explicit field above.
	AdditionalProperties map[string]jsontext.Value `json:",embed"`
}

func (m *UpdateServiceGroupsRequestItem) UnmarshalJSON(data []byte) error {
	type Alias UpdateServiceGroupsRequestItem
	return json.Unmarshal(data, (*Alias)(m))
}

func (m UpdateServiceGroupsRequestItem) MarshalJSON() ([]byte, error) {
	type Alias UpdateServiceGroupsRequestItem
	return json.Marshal((Alias)(m))
}
