// Package webdist 把构建好的前端产物嵌进二进制。
//
// dist/ 在构建时由 scripts/build.mjs 从 apps/web/dist 拷进来；
// 开发期这里只有一个占位页。
package webdist

import "embed"

//go:embed all:dist
var Files embed.FS
