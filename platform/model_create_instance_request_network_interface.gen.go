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

// Network interface configuration for a new instance.
type CreateInstanceRequestNetworkInterface struct {
	// The interface name. If omitted, Unikraft Cloud generates one as
	// <instance-name>-ethX, falling back to eth-<suffix> when the
	// instance name is too long.
	Name *string `json:"name,omitzero"`
	// The TAP device to attach the interface to. Provide it together
	// with ip.
	TapName *string `json:"tap_name,omitzero"`
	// Absolute path of the network namespace that holds tap_name. Defaults to
	// the platform's namespace.
	TapNetns *string `json:"tap_netns,omitzero"`
	// The interface IP address in CIDR notation. Provide it together
	// with tap_name to bring your own interface.
	Ip *string `json:"ip,omitzero"`
	// The interface MAC address. Provide it together with tap_name. Must be
	// a unicast address outside the platform's address pool.
	Mac *string `json:"mac,omitzero"`
	// Whether the guest configures the interface itself. Defaults to true.
	Autoconfig *bool `json:"autoconfig,omitzero"`
	// Relay configuration for this interface.
	Relay *NetworkInterfaceRelay `json:"relay,omitzero"`

	// AdditionalProperties captures any JSON object members that do not map to
	// an explicit field above.
	AdditionalProperties map[string]jsontext.Value `json:",embed"`
}

func (m *CreateInstanceRequestNetworkInterface) UnmarshalJSON(data []byte) error {
	type Alias CreateInstanceRequestNetworkInterface
	return json.Unmarshal(data, (*Alias)(m))
}

func (m CreateInstanceRequestNetworkInterface) MarshalJSON() ([]byte, error) {
	type Alias CreateInstanceRequestNetworkInterface
	return json.Marshal((Alias)(m))
}
