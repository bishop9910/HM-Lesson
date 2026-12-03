package version

// Version 是当前发布版本，随每次上线递增。
// 可在构建时覆盖：-ldflags "-X .../internal/version.Version=1.9.1"
//
// 版本规则（2026-11-29 起）：
//
//	1.9.1 = 1.9 系列第 2 个版本（1.9.x 属第一版）；小程序 versionCode 对应 191
var Version = "1.9.1"
