// SPDX-FileCopyrightText: 2025 UnionTech Software Technology Co., Ltd.
// SPDX-License-Identifier: MIT

package exporter

import "github.com/prometheus/client_golang/prometheus"

// Metric 接口定义了所有指标收集器必须实现的方法
type Metric interface {
	Describe(ch chan<- *prometheus.Desc)
	Collect(ch chan<- prometheus.Metric)
}
