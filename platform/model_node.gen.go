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

// A node of a metro that spans multiple nodes.
type Node struct {
	// The name of the node.
	Name string `json:"name"`
	// The state of the node.
	State NodeState `json:"state"`

	// AdditionalProperties captures any JSON object members that do not map to
	// an explicit field above.
	AdditionalProperties map[string]jsontext.Value `json:",embed"`
}

func (m *Node) UnmarshalJSON(data []byte) error {
	type Alias Node
	return json.Unmarshal(data, (*Alias)(m))
}

func (m Node) MarshalJSON() ([]byte, error) {
	type Alias Node
	return json.Marshal((Alias)(m))
}
