// Package web 内嵌前端构建产物（go:embed，ADR-009 单二进制部署）。
//
// 构建流程：cd frontend && npm run build，产物拷贝到本包 dist/ 目录
// （仓库根 Makefile 的 `make web` target 封装该流程；dist/ 为构建产物
// 不入 git，占位 .gitkeep 保证全新 clone 可编译——嵌入空目录）。
package web

import (
	"embed"
	"mime"
)

// DistFS 是前端 dist 构建产物（vite outDir=dist）。
//
//go:embed all:dist
var DistFS embed.FS

// RegisterMimeTypes 登记内嵌产物里需要固定类型、且各平台查出来不一致的文件类型。
//
// 界面字体（frontend/src/assets/fonts）是 woff2：Go 内建类型表里没有，只能问操作系统——
// Windows 注册表给的是旧名 font/x-woff2，精简 Linux 上可能没有 /etc/mime.types（查不到，
// 只能靠浏览器嗅探）。这里统一成 RFC 8081 的 font/woff2；后登记的覆盖先登记的。
func RegisterMimeTypes() {
	_ = mime.AddExtensionType(".woff2", "font/woff2")
}

func init() {
	RegisterMimeTypes()
}
