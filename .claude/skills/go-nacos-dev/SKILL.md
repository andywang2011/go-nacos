---
name: go-nacos-dev
description: >-
  Modify, extend, or fix the go-nacos library (config download/watch, local YAML
  persistence, meta/env skip). Use when the user asks to change go-nacos itself
  or a defect is found in config loading paths. Not for app-side config schema
  work.
---

# go-nacos 库开发

事实以 [CLAUDE.md](../../../CLAUDE.md) 为单一事实源；通用规范见 [docs/GO_LIBS.md](../../../../docs/GO_LIBS.md)。

## Hard rules

- 本库是"可读环境变量"的**文档化例外**，但仅限 `NACOS_*`（meta/skip）；扩大读取范围须先改 doc.go 声明。
- 下载/监听/落盘（原子写 + 回读校验 + 权限）是 demo 启动契约；`NewClientWithAPI` 注入点勿删。
- 提醒人打 tag；不碰应用侧 go.mod。

## 流程

1. 读 [doc.go](../../../doc.go) + `go doc .`。
2. 实现 + 测试（configAPI 注入：下载/变更通知/落盘权限/MD5 去重）。
3. 同步 doc.go / example_test.go / CHANGELOG.md。
4. `go build ./... && go test ./...`。
5. 提醒打 tag。

## Done checklist

- [ ] env 读取范围未越界
- [ ] 落盘原子性与权限有测试
- [ ] CHANGELOG / example 已同步；已提醒打 tag
