// SPDX-License-Identifier: BSD-3-Clause
// Copyright (c) 2026, Unikraft GmbH.
// Licensed under the BSD-3-Clause License (the "License").
// You may not use this file except in compliance with the License.

package metrics

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"unikraft.com/cloud/sdk/platform"
)

var t0 = time.Date(2026, 1, 2, 12, 0, 0, 0, time.UTC)

func sample(at time.Duration, m platform.GetInstancesMetricsResponseInstanceMetrics) Sample {
	return Sample{Metrics: m, At: t0.Add(at)}
}

func TestCapacityOf(t *testing.T) {
	t.Parallel()
	assert.Equal(t, Capacity{VCPUs: 2, MemoryBytes: 256 << 20}, CapacityOf(platform.Instance{Vcpus: 2, MemoryMb: 256}))
	assert.Equal(t, Capacity{VCPUs: 4, MemoryBytes: 1 << 30}, CapacityOf(platform.Instance{
		Vcpus: 1, MaxVcpus: new(uint32(4)), MemoryMb: 256, MaxMemoryMb: new(uint64(1024)),
	}), "vertical scaling uses its upper bound")
}

func TestMetrics(t *testing.T) {
	t.Parallel()
	type m = platform.GetInstancesMetricsResponseInstanceMetrics
	tests := []struct {
		metric  Metric
		set     m
		want    float64
		ceiling float64
	}{
		{CPU, m{CpuTimeMs: 500}, 50, 100},
		{Memory, m{RssBytes: 500}, 500, 1 << 30},
		{RX, m{RxBytes: 500}, 500, 0},
		{TX, m{TxBytes: 500}, 500, 0},
		{Conns, m{Nconns: 500}, 500, 0},
		{Reqs, m{Nreqs: 500}, 500, 0},
		{Queued, m{Nqueued: 500}, 500, 0},
		{Handled, m{Ntotal: 500}, 500, 0},
	}
	require.Len(t, All, len(tests))
	c := Capacity{VCPUs: 1, MemoryBytes: 1 << 30}
	for _, tt := range tests {
		s := NewSeries(tt.metric, c)
		_, ok := s.Add(sample(0, m{}))
		assert.Equal(t, !tt.metric.Counter, ok, "%s: only a level has a value at the first sample", tt.metric.Name)
		v, ok := s.Add(sample(time.Second, tt.set))
		assert.True(t, ok, tt.metric.Name)
		assert.InDelta(t, tt.want, v, 1e-9, tt.metric.Name)
		assert.InDelta(t, tt.ceiling, tt.metric.Ceiling(c), 0, tt.metric.Name)
	}
}

func TestSeriesRate(t *testing.T) {
	t.Parallel()
	s := NewSeries(CPU, Capacity{VCPUs: 2})
	_, ok := s.Add(sample(0, platform.GetInstancesMetricsResponseInstanceMetrics{CpuTimeMs: 1000}))
	assert.False(t, ok, "a rate needs two samples")

	v, ok := s.Add(sample(4*time.Second, platform.GetInstancesMetricsResponseInstanceMetrics{CpuTimeMs: 5000}))
	assert.True(t, ok)
	assert.InDelta(t, 50, v, 1e-9, "4000 CPU ms in 4 s on 2 vCPUs")

	_, ok = s.Add(sample(2*time.Second, platform.GetInstancesMetricsResponseInstanceMetrics{CpuTimeMs: 4000}))
	assert.False(t, ok, "a sample that is not newer")

	v, _ = s.Add(sample(6*time.Second, platform.GetInstancesMetricsResponseInstanceMetrics{CpuTimeMs: 7000}))
	assert.InDelta(t, 50, v, 1e-9, "the rate starts from the newest sample")

	_, ok = s.Add(sample(8*time.Second, platform.GetInstancesMetricsResponseInstanceMetrics{CpuTimeMs: 10}))
	assert.False(t, ok, "a counter that went back")
}

func TestSeriesResize(t *testing.T) {
	t.Parallel()
	cpu, rx := NewSeries(CPU, Capacity{VCPUs: 2}), NewSeries(RX, Capacity{VCPUs: 2})
	for _, s := range []*Series{cpu, rx} {
		s.Add(sample(0, platform.GetInstancesMetricsResponseInstanceMetrics{}))
		s.Resize(Capacity{VCPUs: 4})
	}
	next := sample(2*time.Second, platform.GetInstancesMetricsResponseInstanceMetrics{CpuTimeMs: 8000, RxBytes: 2000})
	_, ok := cpu.Add(next)
	assert.False(t, ok, "the CPU rate starts again on new vCPUs")
	v, ok := rx.Add(next)
	assert.True(t, ok)
	assert.InDelta(t, 1000, v, 1e-9, "a rate that the vCPUs do not scale goes on")

	v, _ = cpu.Add(sample(4*time.Second, platform.GetInstancesMetricsResponseInstanceMetrics{CpuTimeMs: 16000}))
	assert.InDelta(t, 100, v, 1e-9, "8000 CPU ms in 2 s on 4 vCPUs")
}
