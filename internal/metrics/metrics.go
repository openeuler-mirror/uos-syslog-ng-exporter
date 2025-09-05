// SPDX-FileCopyrightText: 2025 UnionTech Software Technology Co., Ltd.
// SPDX-License-Identifier: MIT

package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
)

const (
	namespace = "syslog_ng" // For Prometheus metrics.
)

var (
	Name       = "uos_syslog_ng_exporter"
	Version    = "1.0.0"
	socketPath = "/var/lib/syslog-ng/syslog-ng.ctl" // 默认路径
)

type baseMetrics struct {
	labels []string
	desc   *prometheus.Desc
}

func NewMetrics(fqname, help string, labels []string) *baseMetrics {
	return &baseMetrics{
		labels: labels,
		desc: prometheus.NewDesc(
			fqname,
			help,
			labels,
			nil),
	}
}

func (c *baseMetrics) collect(ch chan<- prometheus.Metric, value float64, labels []string) {
	ch <- prometheus.MustNewConstMetric(c.desc, prometheus.GaugeValue, value, labels...)
}
