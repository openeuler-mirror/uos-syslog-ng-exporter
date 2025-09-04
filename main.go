// SPDX-FileCopyrightText: 2025 UnionTech Software Technology Co., Ltd.
// SPDX-License-Identifier: MIT

package main

import (
	"fmt"
	"os"
	"github.com/sirupsen/logrus"
)

var (
	Name    = "uos_syslog_ng_exporter"
	Version = "1.0.0"
)

func main() {
	// 使用debug级别输出更多日志
	logrus.SetLevel(logrus.DebugLevel)
	
	// 输出当前工作目录
	cwd, err := os.Getwd()
	if err != nil {
		logrus.Warnf("Failed to get current working directory: %v", err)
	} else {
		logrus.Infof("Current working directory: %s", cwd)
	}
	
	logrus.Infof("Starting %s version %s", Name, Version)
	logrus.Info("Project structure initialization completed")
	
	// TODO: 待添加其他模块后将实现完整的Run函数
	fmt.Printf("%s %s is ready to run\n", Name, Version)
}
