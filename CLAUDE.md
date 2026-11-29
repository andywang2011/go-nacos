# go-nacos AI 开发上下文

> 单一事实源（中文）。`AGENTS.md` 是指向本文件的符号链接。
> monorepo 规则见 [../AGENTS.md](../AGENTS.md)；建库/发布规范见 [../docs/GO_LIBS.md](../docs/GO_LIBS.md)；职责索引见 [../GO_MODULES.md](../GO_MODULES.md)。

## 定位

- 独立 module `github.com/andywang2011/go-nacos`：Nacos 配置下载与监听，落盘本地 YAML + MD5 校验。
- 不依赖其他 go-*；消费方：go-app-kit（bootstrap）、全部 demo-* 启动链路。
- 已发布 v0.2.0。

## Commands

```bash
go build ./... && go test ./...
go doc .
```

## API 概览（详见 doc.go / README）

| 入口 | 说明 |
|---|---|
| `NewClient(cfg) (*Client, error)` / `NewClientWithAPI(cfg, api)` | 后者注入 configAPI 供单测 |
| `Download` / Watch | 拉取配置 + 监听变更，落盘 YAML + MD5 校验 |
| `LoadConfigFromEnvAndMeta(metaPath, namespace)` / `LoadMetaFromYAML` | meta 加载 |
| `NamespaceFromEnv` / `ShouldSkip` | 环境判定（**本库是文档化例外：可读 `NACOS_*` 环境变量**，K8s sidecar / 本地 skip） |
| `write*.go` | 落盘写锁（write_lock / write_nolock） |

## 设计约束（doc.go 为事实源）

- **例外声明**：可读 `NACOS_*` 环境变量（仅 meta/skip 场景）；其余遵守无 viper / 无 `Fatal` / 无包级单例。
- 落盘原子写 + 权限校验（write_perm_test）；MD5 防重复写。
- `NewClientWithAPI` 是测试契约，勿删。

## 改库规则

- 下载/监听/落盘行为是 demo 启动链路契约，变更 = 高风险 → CHANGELOG + 提醒人打 tag；破坏性 → major。
- 不碰应用侧 go.mod、不加 replace。
- 测试：注入 configAPI（NewClientWithAPI）覆盖下载/监听/落盘/权限/MD5，不连真实 Nacos。
- README 仅四段；Quick start 与 `example_test.go` 逐字一致；导出标识符英文 godoc。

## 文档索引

[doc.go](doc.go) · [README.md](README.md) · [CHANGELOG.md](CHANGELOG.md) · [examples/](examples/) · [../docs/GO_LIBS.md](../docs/GO_LIBS.md)
