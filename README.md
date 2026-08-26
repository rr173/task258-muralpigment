# task258-muralpigment · 古壁画颜料层覆盖关系复核台

面向文物科学研究者的材料层位关系复核后端服务：导入壁画显微截面区域与颜料层边界，
登记元素特征，验证层间覆盖偏序（成环/自环/冲突/z_order 一致性），裁决原始/修补/污染，
并发布不可变解释版本。SQLite 持久化，`--smoke-test` 验证关闭重开后的恢复。

## 标准命令

```bash
GOTOOLCHAIN=local CGO_ENABLED=0 /opt/homebrew/bin/go build ./...
GOTOOLCHAIN=local CGO_ENABLED=0 /opt/homebrew/bin/go vet   ./...
GOTOOLCHAIN=local CGO_ENABLED=0 /opt/homebrew/bin/go test  ./...
/opt/homebrew/bin/go run ./cmd/muralpigment --smoke-test          # 自检
/opt/homebrew/bin/go run ./cmd/muralpigment --addr :8080 --db muralpigment.db   # 服务
```

## 业务闭环

创建项目 → 幂等导入区域（内容哈希去重）→ 录入颜料层 → 登记特征与接触关系 →
验证覆盖偏序 → 裁决 → 冻结版本 → 封存。状态机见 `项目设计文档.md` §2。

## API 入口（前缀 /api）

| 能力 | 入口 |
|---|---|
| 项目 | `POST/GET /api/projects` · `POST /api/projects/{id}/advance` |
| 区域 | `POST/GET /api/projects/{id}/regions` · `POST /api/regions/{id}/reviewed` |
| 层 | `POST/GET /api/regions/{id}/strata` |
| 特征 | `POST/GET /api/strata/{id}/features` |
| 接触/偏序 | `POST/GET /api/regions/{id}/contacts` · `POST /api/regions/{id}/verify-order` |
| 裁决/版本 | `POST /api/strata/{id}/adjudicate` · `POST /api/versions/{id}/freeze` |
| 自检/侧栏 | `GET /api/selfcheck` · `GET /ui` |

## 目录结构

```
cmd/muralpigment/           入口：--addr / --db / --smoke-test
internal/model/             领域实体、错误、ID/哈希
internal/store/             SQLite 建表迁移 + CRUD
internal/region|stratum|element|contact|adjudicate|version|evidence   业务算法包
internal/service/           编排层（状态机/幂等/冻结校验）
internal/httpapi/           HTTP 层（/api 前缀 + 极简侧栏）
```
