// guis
// Author  : Mr.Shu
// Website : www.cq6k.com
// QQ Group: 点击链接加入群聊【guis】：https://qm.qq.com/q/Be12Z5MVJ6

// Package guis 是 GUIS 框架的门面包（模块根路径上的导入点）：
// 让 `go get github.com/2252688138/Guis` 与 `import "github.com/2252688138/Guis"` 开箱可用，
// 同时把版本、仓库等元信息以稳定 API 暴露给外部使用者。
//
// 框架主体在子包中：
//
//	ui      纯 Go 自绘 GUI 组件与窗口
//	game    2D 游戏 / 场景 / 精灵能力
//	script  Lua 脚本驱动界面（热重载）
//	httpc   类 axios 的 HTTP 客户端
//	netplay 联机（房间 / 同步）
//	models  通用数据模型
//	mobile  移动端（Android）外壳
//
// 安装：
//
//	go get github.com/2252688138/Guis@latest
//
// 最小示例见 https://github.com/2252688138/Guis 的 README。
package guis

import "github.com/2252688138/Guis/internal/version"

// ModulePath 是模块导入根路径。
const ModulePath = "github.com/2252688138/Guis"

// Name 是框架名称。
const Name = "guis"

// Version 返回框架版本号，如 "1.3.0"。
func Version() string { return version.Number }

// String 返回形如 "v1.3.0" 的版本字符串。
func String() string { return version.String() }

// Repos 返回源码仓库地址（GitHub 主仓库、Gitee 镜像）。
func Repos() []string { return version.Repos() }
