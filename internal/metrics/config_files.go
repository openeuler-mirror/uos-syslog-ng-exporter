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

// NewSyslogNGConfigFiles 创建一个新的配置文件数量收集器
func NewSyslogNGConfigFiles(fqname, help string, labels []string) *SyslogNGConfigFiles {
	return &SyslogNGConfigFiles{
		SyslogNGCollector: NewSyslogNGCollector(fqname, help, labels),
		configPath:        "/etc/syslog-ng",
	}
}

// NewSyslogNGConfigFileSize 创建一个新的配置文件大小收集器
func NewSyslogNGConfigFileSize(fqname, help string, labels []string) *SyslogNGConfigFileSize {
	return &SyslogNGConfigFileSize{
		SyslogNGCollector: NewSyslogNGCollector(fqname, help, labels),
		configPath:        "/etc/syslog-ng",
	}
}

// NewSyslogNGConfigFileModified 创建一个新的配置文件修改时间收集器
func NewSyslogNGConfigFileModified(fqname, help string, labels []string) *SyslogNGConfigFileModified {
	return &SyslogNGConfigFileModified{
		SyslogNGCollector: NewSyslogNGCollector(fqname, help, labels),
		configPath:        "/etc/syslog-ng",
	}
}
