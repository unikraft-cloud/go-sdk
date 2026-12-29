// SPDX-License-Identifier: BSD-3-Clause
// Copyright (c) 2026, Unikraft GmbH.
// Licensed under the BSD-3-Clause License (the "License").
// You may not use this file except in compliance with the License.

// Package metrics turns the answers of the instance metrics endpoint into
// values over time. A counter, such as the CPU time, gives a rate per second.
package metrics

import (
	"cmp"
	"time"

	"unikraft.com/cloud/sdk/platform"
)

// Sample is the metrics of an instance and the time at which they arrived.
type Sample struct {
	Metrics platform.GetInstancesMetricsResponseInstanceMetrics
	At      time.Time
}

// Capacity is the most that an instance can use. For an instance with
// vertical scaling, it is the upper bound of the scaling.
type Capacity struct {
	VCPUs       int
	MemoryBytes uint64
}

// CapacityOf returns the capacity of the instance.
func CapacityOf(i platform.Instance) Capacity {
	return Capacity{
		VCPUs:       int(*cmp.Or(i.MaxVcpus, &i.Vcpus)),
		MemoryBytes: *cmp.Or(i.MaxMemoryMb, &i.MemoryMb) << 20,
	}
}

// Metric is one value of the metrics of an instance.
type Metric struct {
	// Name is the short name, such as "cpu".
	Name string
	// Unit is the unit of the values, such as "bytes/s".
	Unit string
	// Counter marks a value that only grows. Its values are rates.
	Counter bool

	read func(m *platform.GetInstancesMetricsResponseInstanceMetrics) uint64
	// perCapacity scales a rate by the capacity. Nil means that the capacity
	// has no effect.
	perCapacity func(c Capacity) float64
	ceiling     func(c Capacity) float64
}

// Ceiling returns the largest value of the metric, or zero for no limit.
func (m Metric) Ceiling(c Capacity) float64 {
	if m.ceiling == nil {
		return 0
	}
	return m.ceiling(c)
}

var (
	// CPU is the use of all vCPUs in percent. 100 means that every vCPU is busy.
	CPU = Metric{
		Name: "cpu", Unit: "percent", Counter: true,
		read:        func(m *platform.GetInstancesMetricsResponseInstanceMetrics) uint64 { return m.CpuTimeMs },
		perCapacity: func(c Capacity) float64 { return 1 / (10 * float64(max(c.VCPUs, 1))) },
		ceiling:     func(Capacity) float64 { return 100 },
	}
	// Memory is the resident set size in bytes.
	Memory = Metric{
		Name: "memory", Unit: "bytes",
		read:    func(m *platform.GetInstancesMetricsResponseInstanceMetrics) uint64 { return m.RssBytes },
		ceiling: func(c Capacity) float64 { return float64(c.MemoryBytes) },
	}
	// RX is the bytes received each second.
	RX = Metric{
		Name: "rx", Unit: "bytes/s", Counter: true,
		read: func(m *platform.GetInstancesMetricsResponseInstanceMetrics) uint64 { return m.RxBytes },
	}
	// TX is the bytes sent each second.
	TX = Metric{
		Name: "tx", Unit: "bytes/s", Counter: true,
		read: func(m *platform.GetInstancesMetricsResponseInstanceMetrics) uint64 { return m.TxBytes },
	}
	// Conns is the number of open connections that are not HTTP.
	Conns = Metric{
		Name: "conns", Unit: "count",
		read: func(m *platform.GetInstancesMetricsResponseInstanceMetrics) uint64 { return m.Nconns },
	}
	// Reqs is the number of HTTP requests in flight.
	Reqs = Metric{
		Name: "reqs", Unit: "count",
		read: func(m *platform.GetInstancesMetricsResponseInstanceMetrics) uint64 { return m.Nreqs },
	}
	// Queued is the number of connections and requests in the queue.
	Queued = Metric{
		Name: "queued", Unit: "count",
		read: func(m *platform.GetInstancesMetricsResponseInstanceMetrics) uint64 { return m.Nqueued },
	}
	// Handled is the connections and requests handled each second.
	Handled = Metric{
		Name: "handled", Unit: "per second", Counter: true,
		read: func(m *platform.GetInstancesMetricsResponseInstanceMetrics) uint64 { return m.Ntotal },
	}
)

// All lists every metric.
var All = []Metric{CPU, Memory, RX, TX, Conns, Reqs, Queued, Handled}

// Series turns the samples of one metric of one instance into values.
type Series struct {
	metric   Metric
	capacity Capacity
	last     Sample
	hasLast  bool
}

// NewSeries returns a series of the metric for an instance of the capacity.
func NewSeries(m Metric, c Capacity) *Series {
	return &Series{metric: m, capacity: c}
}

// Capacity returns the capacity of the instance.
func (s *Series) Capacity() Capacity {
	return s.capacity
}

// Resize sets the capacity of the instance. If the capacity changes a rate
// that it scales, the rate starts again.
func (s *Series) Resize(c Capacity) {
	if s.metric.perCapacity != nil && c.VCPUs != s.capacity.VCPUs {
		s.hasLast = false
	}
	s.capacity = c
}

// Add returns the value of the sample. A rate has no value at its first
// sample, when the counter went back, or for a sample that is not newer.
func (s *Series) Add(sample Sample) (float64, bool) {
	raw := s.metric.read(&sample.Metrics)
	if !s.metric.Counter {
		return float64(raw), true
	}
	last, hasLast := s.last, s.hasLast
	if hasLast && !sample.At.After(last.At) {
		return 0, false
	}
	s.last, s.hasLast = sample, true
	prev := s.metric.read(&last.Metrics)
	if !hasLast || raw < prev {
		return 0, false
	}
	rate := float64(raw-prev) / sample.At.Sub(last.At).Seconds()
	if s.metric.perCapacity != nil {
		rate *= s.metric.perCapacity(s.capacity)
	}
	return rate, true
}
