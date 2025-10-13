// SPDX-FileCopyrightText: 2025 UnionTech Software Technology Co., Ltd.
// SPDX-License-Identifier: MIT

package metrics

// SyslogNGConfigFiles 配置文件的收集器
type SyslogNGConfigFiles struct {
	*SyslogNGCollector
	configPath string
}

// SyslogNGConfigFileSize 配置文件大小的收集器
type SyslogNGConfigFileSize struct {
	*SyslogNGCollector
	configPath string
}

// SyslogNGConfigFileModified 配置文件修改时间的收集器
type SyslogNGConfigFileModified struct {
	*SyslogNGCollector
	configPath string
}
