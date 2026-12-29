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

// The request message for creating a new service group.
type CreateServiceGroupRequest struct {
	// The name of the resource. If not provided, a random name is generated.
	// The name must be unique within the context of your account.
	Name *string `json:"name,omitzero"`
	// The name of the node to place the resource on. If not provided, the
	// platform picks one. Only accepted on metros that span multiple nodes.
	Node *string `json:"node,omitzero"`
	// Services to expose. The list may be empty: a service group without
	// services takes no external traffic, and services can be added later
	// with an update.
	Services []Service `json:"services"`
	// Description of domains associated with the service group.
	Domains []CreateServiceGroupRequestDomain `json:"domains,omitzero"`
	// The soft limit is used by the Unikraft Cloud load balancer to decide when
	// to wake up another standby instance.
	//
	// For example, if the soft limit is set to 5 and the service consists of 2
	// standby instances, one of the instances receives up to 5 concurrent
	// requests. The 6th parallel requests wakes up the second instance. If
	// there are no more standby instances to wake up, the number of requests
	// assigned to each instance will exceed the soft limit. The load balancer
	// makes sure that when the number of in-flight requests goes down again,
	// instances are put into standby as fast as possible.
	SoftLimit *uint64 `json:"soft_limit,omitzero"`
	// The hard limit defines the maximum number of concurrent requests that an
	// instance assigned to the this service can handle.
	//
	// The load balancer will never assign more requests to a single instance. In
	// case there are no other instances available, excess requests fail (i.e.,
	// they are blocked and not queued).
	HardLimit *uint64 `json:"hard_limit,omitzero"`
	// Automatic delete-on-idle configuration.
	Autokill *CreateServiceGroupRequestAutokill `json:"autokill,omitzero"`

	// AdditionalProperties captures any JSON object members that do not map to
	// an explicit field above.
	AdditionalProperties map[string]jsontext.Value `json:",embed"`
}

func (m *CreateServiceGroupRequest) UnmarshalJSON(data []byte) error {
	type Alias CreateServiceGroupRequest
	return json.Unmarshal(data, (*Alias)(m))
}

func (m CreateServiceGroupRequest) MarshalJSON() ([]byte, error) {
	type Alias CreateServiceGroupRequest
	return json.Marshal((Alias)(m))
}
