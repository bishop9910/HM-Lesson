package version

// Version 是当前发布版本，随每次上线递增。
// 可在构建时覆盖：-ldflags "-X .../internal/version.Version=1.5.1"
//
// 版本规则（2026-11-29 起）：
//
//	1.5.1 = 1.5 系列第 2 个版本；小程序 versionCode 对应 151
var Version = "1.5.1"
