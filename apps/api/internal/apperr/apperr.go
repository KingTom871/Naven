// Package apperr 统一错误码。
//
// 码段划分：
//
//	NAV-0xxx  前端/连接            NAV-1xxx  配置与目录
//	NAV-2xxx  素材库与路径          NAV-3xxx  台词表
//	NAV-4xxx  音频与素材文件        NAV-5xxx  上传
//	NAV-6xxx  台词改动              NAV-7xxx  历史记录
//	NAV-8xxx  打包                  NAV-9xxx  请求与兜底
//	NAV-95xx  检查更新与自动更新
package apperr

import "strings"

type Code string

const (
	// 请求
	BadRequest   Code = "NAV-9001"
	NeedConfirm  Code = "NAV-9002"
	NothingToDo  Code = "NAV-9003"
	BadAction    Code = "NAV-9004"
	Internal     Code = "NAV-9999"

	// 配置
	ConfigWrite  Code = "NAV-1001"
	ConfigDir    Code = "NAV-1002"
	PrefsWrite   Code = "NAV-1003"

	// 素材库
	LibNone      Code = "NAV-2001"
	LibMissing   Code = "NAV-2002"
	LibPathBad   Code = "NAV-2003"
	LibNoOgg     Code = "NAV-2004"
	DirUnreadable Code = "NAV-2005"

	// 台词表
	CsvUnreadable Code = "NAV-3001"
	CsvNoChanges  Code = "NAV-3002"
	CsvNoBackup   Code = "NAV-3003"
	CsvPlanFail   Code = "NAV-3004"
	CsvBackupFail Code = "NAV-3005"
	CsvWriteFail  Code = "NAV-3006"
	CsvRestoreFail Code = "NAV-3007"

	// 音频
	FileMissing  Code = "NAV-4001"
	MaterialGone Code = "NAV-4002"
	AudioWrite   Code = "NAV-4003"
	BlankMissing Code = "NAV-4004"
	BadPath      Code = "NAV-4005"
	AudioRead    Code = "NAV-4006"

	// 上传
	UploadType    Code = "NAV-5001"
	UploadRead    Code = "NAV-5002"
	UploadSave    Code = "NAV-5003"
	UploadNotOgg  Code = "NAV-5004"

	// 台词改动
	EditSave    Code = "NAV-6001"
	EditRevert  Code = "NAV-6002"
	EditClear   Code = "NAV-6003"

	// 历史
	HistoryAdd     Code = "NAV-7001"
	HistoryRead    Code = "NAV-7002"
	HistoryDelete  Code = "NAV-7003"

	// 打包
	PakTool   Code = "NAV-8001"
	PakStage  Code = "NAV-8002"
	PakRun    Code = "NAV-8003"
	PakOutput Code = "NAV-8004"
	PakEmpty  Code = "NAV-8005"
	PakName   Code = "NAV-8006"
	PakFile   Code = "NAV-8007"
	PakUnpack Code = "NAV-8008"

	// 更新
	UpdateCheck    Code = "NAV-9501"
	UpdateDownload Code = "NAV-9502"
	UpdateChecksum Code = "NAV-9503"
	UpdatePackage  Code = "NAV-9504"
	UpdateInstall  Code = "NAV-9505"
	UpdateLocation Code = "NAV-9506"
)

// Detail 是返回给前端的一条错误。
type Detail struct {
	Code      Code
	Message   string // 用户看的
	Hint      string // 能自己解决的建议
	Technical string // 原始错误，复制给开发者
}

func New(code Code, message string) Detail { return Detail{Code: code, Message: message} }

func (d Detail) WithHint(hint string) Detail {
	d.Hint = hint
	return d
}

func (d Detail) WithTech(tech string) Detail {
	d.Technical = tech
	return d
}

// DocURL 指向排查文档，页面上按错误码搜索。
func (d Detail) DocURL() string { return "/docs/troubleshooting.md" }

func (d Detail) JSON() map[string]any {
	out := map[string]any{
		"ok":    false,
		"error": d.Message,
		"code":  string(d.Code),
		"doc":   d.DocURL(),
	}
	if d.Hint != "" {
		out["hint"] = d.Hint
	}
	if d.Technical != "" {
		out["technical"] = d.Technical
	}
	return out
}

// String 用于日志。
func (d Detail) String() string {
	var b strings.Builder
	b.WriteString(string(d.Code))
	b.WriteString(" ")
	b.WriteString(d.Message)
	if d.Technical != "" {
		b.WriteString(" | ")
		b.WriteString(d.Technical)
	}
	return b.String()
}
