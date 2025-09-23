// SPDX-FileCopyrightText: 2025 UnionTech Software Technology Co., Ltd.
// SPDX-License-Identifier: MIT

package metrics

import (
	"fmt"
	"strconv"
	"strings"
	"sync"

	"github.com/go-kit/log"
)

// Stat 结构体用于解析 syslog-ng 提供的统计信息
type Stat struct {
	objectType string
	id         string
	instance   string
	state      string
	metric     string
	value      float64
}

// SyslogNGCollector 是所有 syslog-ng 指标收集器的基础结构
type SyslogNGCollector struct {
	*baseMetrics
	mutex    sync.Mutex
	logger   log.Logger
	sockPath string
}

// SyslogNGSourceProcessed 源处理的消息数量
type SyslogNGSourceProcessed struct {
	*SyslogNGCollector
}

// SyslogNGDestProcessed 目标处理的消息数量
type SyslogNGDestProcessed struct {
	*SyslogNGCollector
}

// SyslogNGDestDropped 目标丢弃的消息数量
type SyslogNGDestDropped struct {
	*SyslogNGCollector
}

// SyslogNGDestStored 目标存储的消息数量
type SyslogNGDestStored struct {
	*SyslogNGCollector
}

// SyslogNGDestWritten 目标成功写入的消息数量
type SyslogNGDestWritten struct {
	*SyslogNGCollector
}

// SyslogNGDestMemory 目标使用的内存量
type SyslogNGDestMemory struct {
	*SyslogNGCollector
}

// SyslogNGUp syslog-ng 是否可访问
type SyslogNGUp struct {
	*SyslogNGCollector
}

// parseStatLine 解析一行统计数据
func parseStatLine(line string) (Stat, error) {
	part := strings.SplitN(strings.TrimSpace(line), ";", 6)
	if len(part) < 6 {
		return Stat{}, fmt.Errorf("insufficient parts: %d < 6", len(part))
	}

	if len(part[0]) < 4 {
		return Stat{}, fmt.Errorf("invalid name: %s", part[0])
	}

	val, err := strconv.ParseFloat(part[5], 64)
	if err != nil {
		return Stat{}, err
	}

	stat := Stat{part[0], part[1], part[2], part[3], part[4], val}

	return stat, nil
}
