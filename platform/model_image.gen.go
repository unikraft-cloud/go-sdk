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

// An image representing a VM which can be deployed on Unikraft Cloud.
type Image struct {
	// The UUID of the image. Not returned by the image store.
	Uuid *string `json:"uuid,omitzero"`
	// The name of the image, if it has one.
	Name *string `json:"name,omitzero"`
	// The current state of the image (e.g. `ready`). Not returned by the image
	// store.
	State *string `json:"state,omitzero"`
	// The image URL.
	Url string `json:"url"`
	// The time the image was created.
	CreatedAt time.Time `json:"created_at"`
	// The UUID of the user that owns the image. Only returned to callers
	// with the `root` permission. Not returned by the image store.
	Owner *string `json:"owner,omitzero"`
	// Whether the image is an initrd or ROM.
	InitrdOrRom bool `json:"initrd_or_rom"`
	// The size of the image in bytes.
	SizeInBytes int64 `json:"size_in_bytes"`
	// Command-line arguments for the image: the `Cmd` of its config.
	Args []string `json:"args,omitzero"`
	// The entrypoint of the image: the `Entrypoint` of its config.
	Entrypoint []string `json:"entrypoint,omitzero"`
	// The working directory of the image: the `WorkingDir` of its config.
	Workdir *string `json:"workdir,omitzero"`
	// Environment variables for the image.
	Env map[string]string `json:"env,omitzero"`
	// Tags associated with the image.
	Tags []string `json:"tags,omitzero"`
	// Users associated with the image.
	Users []string `json:"users,omitzero"`
	// Whether the image is pinned and exempt from cache eviction. Only
	// populated (and only ever `true`) for callers with image manager
	// permissions; omitted otherwise, including when the image is not pinned.
	Persistent *bool `json:"persistent,omitzero"`
	// Automatic unpin-on-idle configuration of the image. Only populated for
	// callers with image manager permissions, on a pinned image that has an
	// autokill time.
	Autokill *ImageAutokill `json:"autokill,omitzero"`

	// AdditionalProperties captures any JSON object members that do not map to
	// an explicit field above.
	AdditionalProperties map[string]jsontext.Value `json:",embed"`
}

func (m *Image) UnmarshalJSON(data []byte) error {
	type Alias Image
	return json.Unmarshal(data, (*Alias)(m))
}

func (m Image) MarshalJSON() ([]byte, error) {
	type Alias Image
	return json.Marshal((Alias)(m))
}
