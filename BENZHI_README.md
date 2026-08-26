# BENZHI 评测说明

基于 Go 实现的古壁画颜料层覆盖关系复核后端服务，一款后端服务，完成截面区域与颜料层边界导入、层间覆盖偏序验证、元素特征相容性裁决与不可变解释版本冻结。

## 启动

```bash
CGO_ENABLED=0 GOTOOLCHAIN=local go run ./cmd/muralpigment --addr :8080 --db muralpigment.db
```

## 自检（不启动长驻服务）

```bash
go run ./cmd/muralpigment --smoke-test
```

`--smoke-test` 会真实跑完创建项目、导入区域、录入两层颜料、验证覆盖偏序、裁决并冻结版本，然后关闭并重开同一数据库验证持久化，以 0 退出。

## 构建门禁

```bash
CGO_ENABLED=0 GOTOOLCHAIN=local go build ./...
CGO_ENABLED=0 GOTOOLCHAIN=local go vet ./...
CGO_ENABLED=0 GOTOOLCHAIN=local go test ./...
go run ./cmd/muralpigment --smoke-test
```

## HTTP API（前缀 /api）

- 项目：`POST/GET /api/projects`、`GET /api/projects/{id}`、`POST /api/projects/{id}/advance`
- 区域：`POST/GET /api/projects/{id}/regions`、`GET /api/regions/{id}`、`POST /api/regions/{id}/reviewed`
- 层：`POST/GET /api/regions/{id}/strata`、`GET /api/strata/{id}`
- 特征：`POST/GET /api/strata/{id}/features`、`GET /api/features/{stratumID}`
- 接触：`POST/GET /api/regions/{id}/contacts`、`GET /api/contacts/{id}`、`POST /api/contacts/{id}/verify`
- 偏序：`POST /api/regions/{id}/verify-order`
- 裁决：`POST /api/strata/{id}/adjudicate`
- 版本：`POST/GET /api/projects/{id}/versions`、`GET /api/versions/{id}`、`POST /api/versions/{id}/freeze`、`POST /api/versions/{id}/supersede`
- 证据：`POST/GET /api/strata/{id}/evidence`、`GET /api/evidence/{stratumID}`
- 自检：`GET /api/selfcheck`

## 持久化

SQLite（modernc.org/sqlite）持久化 projects、regions、strata、features、contacts、versions、evidence；内容哈希保证区域导入幂等，冻结版本快照保留全部层与接触关系。
