// This file is auto-generated. DO NOT EDIT.
// SPDX-License-Identifier: BSD-3-Clause
// Copyright (c) 2025, Unikraft GmbH.
// Licensed under the BSD-3-Clause License (the "License").
// You may not use this file except in compliance with the License.

package platform

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"strings"
	"time"

	"unikraft.com/cloud/sdk/pkg/httpclient"
	"unikraft.com/cloud/sdk/pkg/sse"
)

// Request is the utility structure for performing individual requests to
// a service location at KraftCloud.
type Request struct {
	copts      *ClientOptions
	endpoint   string
	httpClient httpclient.HTTPClient
	timeout    time.Duration
}

// NewRequestFromDefaultOptions is a constructor method which uses the
// prebuilt set of options as part of the request.
func NewRequestFromDefaultOptions(copts *ClientOptions) *Request {
	return &Request{
		copts: copts,
	}
}

// WithEndpoint returns a Request that uses the given endpoint in API requests.
func (r *Request) WithEndpoint(e string) *Request {
	rcpy := r.clone()
	rcpy.endpoint = e
	return rcpy
}

// WithMetro returns a Request that uses the given metro in API requests.
func (r *Request) WithMetro(m string) *Request {
	return r.WithEndpoint(EndpointForMetro(m))
}

// WithTimeout returns a Request that uses the specified timeout
// duration in API requests.
func (r *Request) WithTimeout(to time.Duration) *Request {
	rcpy := r.clone()
	rcpy.timeout = to
	return rcpy
}

// WithHTTPClient returns a Request which performs API requests using
// the given HTTPClient.
func (r *Request) WithHTTPClient(hc httpclient.HTTPClient) *Request {
	rcpy := r.clone()
	rcpy.httpClient = hc
	return rcpy
}

// Endpoint returns the endpoint that this request will perform against.
func (r *Request) Endpoint() string {
	return r.endpoint
}

// GetBearerToken uses the pre-defined token to construct the header used for
// authenticating requests.
func (r *Request) GetBearerToken() string {
	return "Bearer " + r.copts.Token()
}

// GetToken uses the pre-defined token to construct the Bearer token used
// for authenticating requests.
func (r *Request) GetToken() string {
	return r.copts.Token()
}

// GetUserAgent uses the pre-defined token to construct the Bearer token used
// for authenticating requests.
func (r *Request) GetUserAgent() string {
	return r.copts.UserAgent()
}

// clone returns a shallow copy of r.
func (r *Request) clone() *Request {
	rcpy := *r
	return &rcpy
}

// DefaultStreamHeartbeatTimeout bounds how long an event stream may be silent
// before it is treated as dead, unless the operation's Opts set a
// HeartbeatTimeout of their own.
//
// A stream with nothing to report is normal, so this cannot be short: it is the
// absence of the server's heartbeat that means something, not the absence of
// events. Set well above any sensible heartbeat interval.
const DefaultStreamHeartbeatTimeout = 120 * time.Second

// streamOption carries a stream setting from the generated method's options
// struct down to the request. Not exported: a caller sets it on the operation's
// Opts.
type streamOption func(*streamOptions)

type streamOptions struct {
	heartbeatTimeout time.Duration
}

func withHeartbeatTimeout(d time.Duration) streamOption {
	return func(o *streamOptions) {
		o.heartbeatTimeout = d
	}
}

// heartbeatReader resets a watchdog on anything read from the stream.
//
// Liveness is measured in bytes rather than events on purpose: a heartbeat is a
// comment, and whether one surfaces as an event depends on how the server frames
// it -- some terminate it with a blank line and some do not. Counting bytes is
// true for both, and for a stream which is simply quiet.
type heartbeatReader struct {
	r         io.Reader
	heartbeat *time.Timer
	timeout   time.Duration
}

func (s *heartbeatReader) Read(p []byte) (int, error) {
	n, err := s.r.Read(p)
	if n > 0 {
		s.heartbeat.Reset(s.timeout)
	}

	return n, err
}

// doRequest performs the request and handles the return media type differently
// depending on the media type:
//
//   - application/json: hydrates a target type with response body and closes the
//     body.
//   - text/event-stream: returns a channel of events which will be closed when
//     the context is done or the connection is closed.  The channel will contain
//     pointers to the event type, which are decoded from the event data.
func doRequest[T any](ctx context.Context, req *Request, method, path string, query url.Values, reqBody io.Reader, target *Response[T], sopts []streamOption) error {
	var m string
	var u *url.URL
	var err error

	if req.endpoint != "" {
		m = req.endpoint
	} else {
		m = req.copts.DefaultEndpoint()
	}
	u, err = url.Parse(m)
	if err != nil {
		return fmt.Errorf("error constructing URL: %w", err)
	}

	u = u.JoinPath(path)
	u.RawQuery = strings.ReplaceAll(query.Encode(), "%2C", ",")

	httpReq, err := http.NewRequestWithContext(ctx, method, u.String(), reqBody)
	if err != nil {
		return fmt.Errorf("error creating the request: %w", err)
	}

	accept := "application/json"
	if len(sopts) > 0 {
		accept = "text/event-stream"
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", accept)
	if req.GetToken() != "" {
		httpReq.Header.Set("Authorization", req.GetBearerToken())
	}
	if req.GetUserAgent() != "" {
		httpReq.Header.Set("User-Agent", req.GetUserAgent())
	}

	hc := req.copts.HTTPClient()
	if req.httpClient != nil {
		hc = req.httpClient
	}

	resp, err := hc.Do(httpReq)
	if err != nil {
		return fmt.Errorf("error performing the request: %w", err)
	}

	// Store the raw response in the target.
	target.raw = resp

	ct, _, err := mime.ParseMediaType(resp.Header.Get("Content-Type"))
	if err != nil {
		return fmt.Errorf("parsing media type: %v", err)
	}

	switch ct {
	case "text/event-stream":
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			defer func() {
				_ = resp.Body.Close()
			}()

			rerr := fmt.Errorf("request failed: %s", resp.Status)
			if _, err = io.Copy(&target.body, resp.Body); err != nil {
				return errors.Join(rerr, fmt.Errorf("reading response: %w", err))
			}
			if err := json.Unmarshal(target.body.Bytes(), target); err != nil {
				return errors.Join(rerr, fmt.Errorf("parsing response: %w", err))
			}
			for _, w := range target.Warnings {
				req.copts.WarningHandler()(ctx, w)
			}
			return errors.Join(rerr, NewFromResponse(target))
		}

		target.events = make(chan *T)

		// Start a goroutine to process the event stream.
		go func() {
			defer close(target.events)
			defer func() {
				_ = resp.Body.Close()
			}()

			so := streamOptions{heartbeatTimeout: DefaultStreamHeartbeatTimeout}
			for _, opt := range sopts {
				opt(&so)
			}
			if so.heartbeatTimeout <= 0 {
				so.heartbeatTimeout = DefaultStreamHeartbeatTimeout
			}

			timeout := so.heartbeatTimeout

			heartbeat := time.AfterFunc(timeout, func() {
				_ = resp.Body.Close()
			})
			defer heartbeat.Stop()

			// Create an SSE reader.
			reader := sse.NewReader(&heartbeatReader{r: resp.Body, heartbeat: heartbeat, timeout: timeout})

			// Process events until context is done or connection is closed
			for {
				select {
				case <-resp.Request.Context().Done():
					return
				default:
					event, err := reader.ReadEvent()
					if err != nil {
						return
					}

					// Skip if event data is empty or it's a keep-alive
					if len(event.Data) == 0 || bytes.Equal(event.Data, []byte(":keep-alive")) {
						continue
					}

					var item T
					if err := json.Unmarshal(event.Data, &item); err != nil {
						continue
					}

					heartbeat.Stop()

					// Send the decoded item to the channel
					select {
					case target.events <- &item:
					case <-resp.Request.Context().Done():
						return
					}

					heartbeat.Reset(timeout)
				}
			}
		}()

	default: // case "application/json":
		defer func() {
			_ = resp.Body.Close()
		}()

		var rerr error
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			rerr = fmt.Errorf("request failed: %s", resp.Status)
		}

		if _, err = io.Copy(&target.body, resp.Body); err != nil {
			return errors.Join(rerr, fmt.Errorf("reading response: %w", err))
		}

		if err := json.Unmarshal(target.body.Bytes(), target); err != nil {
			return errors.Join(rerr, fmt.Errorf("parsing response: %w", err))
		}
		for _, w := range target.Warnings {
			req.copts.WarningHandler()(ctx, w)
		}
		if target.Status != ResponseStatusSuccess && target.Status != "" {
			return errors.Join(rerr, NewFromResponse(target))
		}
		if rerr != nil {
			return rerr
		}
	}

	return nil
}
