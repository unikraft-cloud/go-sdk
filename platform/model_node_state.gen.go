// This file is auto-generated. DO NOT EDIT.
// SPDX-License-Identifier: BSD-3-Clause
// Copyright (c) 2025, Unikraft GmbH.
// Licensed under the BSD-3-Clause License (the "License").
// You may not use this file except in compliance with the License.

package platform

// The state of a node.
type NodeState string

const (
	NodeStateReady       NodeState = "ready"
	NodeStateUnavailable NodeState = "unavailable"
	NodeStateCordoned    NodeState = "cordoned"
	NodeStateDraining    NodeState = "draining"
	NodeStateUnknown     NodeState = "unknown"
)
