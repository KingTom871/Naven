package server

// 构建脚本通过 ldflags 注入这三个值：
//
//	-X naven/internal/server.Version=0.2.0
//	-X naven/internal/server.Commit=7023315
//	-X naven/internal/server.Built=2026-12-08T12:00:00Z
var (
	Version = "0.1.0-dev"
	Commit  = "dev"
	Built   = "unknown"
)
