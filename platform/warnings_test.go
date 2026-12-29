// SPDX-License-Identifier: BSD-3-Clause
// Copyright (c) 2026, Unikraft GmbH.
// Licensed under the BSD-3-Clause License (the "License").
// You may not use this file except in compliance with the License.

package platform_test

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"unikraft.com/x/log"

	"unikraft.com/cloud/sdk/platform"
)

const warningsBody = `"warnings": [
	{"type": "deprecated_migration", "message": "The field ` + "`cn`" + ` is deprecated"},
	{"message": "Something is off"}
]`

// serve starts a server that answers every request with status and body, of
// the given content type.
func serve(t *testing.T, contentType string, status int, body string) string {
	t.Helper()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", contentType)
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)

	return srv.URL
}

func TestClient_WarningHandler(t *testing.T) {
	tests := []struct {
		name        string
		contentType string
	}{{
		name:        "error",
		contentType: "application/json",
	}, {
		name:        "stream error",
		contentType: "text/event-stream",
	}}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got []platform.ResponseWarning
			client := platform.NewClient(
				platform.WithDefaultEndpoint(serve(t, tt.contentType, http.StatusBadRequest,
					`{"status": "error", "message": "bad request", `+warningsBody+`}`,
				)),
				platform.WithWarningHandler(func(_ context.Context, w platform.ResponseWarning) {
					got = append(got, w)
				}),
			)

			_, err := client.Healthz(t.Context())
			require.Error(t, err)

			assert.Equal(t, []platform.ResponseWarning{{
				Type:    new(platform.ResponseWarningTypeDeprecatedMigration),
				Message: "The field `cn` is deprecated",
			}, {
				Message: "Something is off",
			}}, got)
		})
	}
}

func TestClient_WarningHandler_Default(t *testing.T) {
	var buf bytes.Buffer
	logger, err := log.New(t.Context(), log.Config{Sink: &buf, Type: log.JSONType, Level: log.WarnLevel})
	require.NoError(t, err)

	client := platform.NewClient(platform.WithDefaultEndpoint(
		serve(t, "application/json", http.StatusOK, `{"status": "success", "data": {}, `+warningsBody+`}`),
	))

	_, err = client.Healthz(log.WithLogger(t.Context(), logger))
	require.NoError(t, err)

	lines := bytes.Split(bytes.TrimSpace(buf.Bytes()), []byte("\n"))
	require.Len(t, lines, 2)
	assert.Contains(t, string(lines[0]), `"level":"warn"`)
	assert.Contains(t, string(lines[0]), `"type":"deprecated_migration"`)
	assert.Contains(t, string(lines[0]), "The field `cn` is deprecated")
	assert.Contains(t, string(lines[1]), `"level":"warn"`)
	assert.NotContains(t, string(lines[1]), `"type"`)
	assert.Contains(t, string(lines[1]), "Something is off")
}
