package version

// Version 是当前发布版本，随每次上线递增。
// 可在构建时覆盖：-ldflags "-X .../internal/version.Version=2.1.0"
//
// 版本规则（2026-11-29 起）：
//
//	2.1.0 = 第二阶段 M1～M6，versionCode 210
var Version = "2.1.0"
