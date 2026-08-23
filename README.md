# task193-tactilegraph 触觉图形纹理语义可达性复核台

无障碍制图师在网页中审查触觉图形的区域、纹理、标签和图例，确认每种纹理具有
唯一语义、关键边界可触知、标签不遮挡触摸路径，最终发布不可变的触觉图规范包。

## 业务闭环

1. **登记**：创建图形项目，登记区域（几何摘要、坐标、纹理绑定、语义、是否关键区域）、
   纹理（图案+语义）、凸线（区域间边界连线）、标签（文本+位置）、图例项（纹理<->语义）。
2. **可达性检查**：构建触摸可达图（区域=节点、凸线=边），执行四类检查：
   纹理区分度（一纹理不得映射多个互斥语义）、边界连续性（关键区域必须有连续边界凸线）、
   标签间距（标签不得越过触摸路径）、图例覆盖（使用中的纹理必须有唯一图例映射）。
3. **复核**：生成复核报告，复核者对触觉元素做出接受/拒绝/修订决定；全部接受后报告冻结。
4. **发布**：已冻结报告 + 无障碍状态的项目发布为规范包（绑定元素与图例版本快照）。
5. **版本化**：已发布项目不可直接编辑，修改只能 fork 出新版本。

## 状态机

- 图形项目：`draft -> pending_review -> publishable / blocked -> published`
- 触觉元素：`pending -> reachable / semantic_conflict / boundary_broken -> revised`
- 图例项：`draft -> mapped / duplicate_semantic / missing_reference`
- 复核报告：`generating -> pending -> passed / failed -> frozen`

## 标准命令

```bash
# 构建
CGO_ENABLED=0 GOTOOLCHAIN=local go build ./...

# 静态检查
CGO_ENABLED=0 GOTOOLCHAIN=local go vet ./...

# 测试
CGO_ENABLED=0 GOTOOLCHAIN=local go test ./...

# 端到端自检（真实建库 -> 检查 -> 复核 -> 发布 -> 关闭重开验证恢复）
go run ./cmd/tactilegraph --smoke-test --db smoke.db

# 启动 HTTP 服务
go run ./cmd/tactilegraph --addr :8080 --db tactilegraph.db
```

启动服务后访问 `http://localhost:8080/` 可打开浏览器复核页：页面支持创建图形项目，查看区域、纹理、图例、触摸路径检查结果和冲突详情；复杂登记与复核操作也可直接使用下方 JSON API。

## API 一览

浏览器入口：`GET /`

| 能力 | 方法/路径 |
|---|---|
| 图形项目 | `POST /api/projects`、`GET /api/projects`、`GET /api/projects/{id}`、`POST /api/projects/{id}/fork` |
| 区域 | `POST /api/projects/{id}/regions`、`GET /api/projects/{id}/regions`、`PATCH /api/regions/{rid}` |
| 纹理 | `POST /api/projects/{id}/textures`、`GET /api/projects/{id}/textures` |
| 凸线 | `POST /api/projects/{id}/lines`、`GET /api/projects/{id}/lines` |
| 标签 | `POST /api/projects/{id}/labels`、`GET /api/projects/{id}/labels` |
| 图例 | `POST /api/projects/{id}/legends`、`GET /api/projects/{id}/legends` |
| 可达性检查 | `POST /api/projects/{id}/check`、`GET /api/projects/{id}/checks` |
| 冲突 | `GET /api/projects/{id}/conflicts`、`POST /api/conflicts/{cid}/resolve` |
| 复核报告 | `POST /api/projects/{id}/reports`、`GET /api/projects/{id}/reports`、`GET /api/reports/{rid}`、`GET /api/reports/{rid}/decisions`、`POST /api/reports/{rid}/decide`、`POST /api/reports/{rid}/freeze` |
| 规范包 | `POST /api/projects/{id}/publish`、`GET /api/projects/{id}/packages`、`GET /api/projects/{id}/packages/{ver}`、`GET /api/projects/{id}/compare?base=1&head=2` |
| 自检 | `GET /api/stats`、`GET /api/health` |

## 技术栈

- Go 1.26.3（GOTOOLCHAIN=local），纯 Go SQLite 驱动 modernc.org/sqlite v1.52.0（无 CGO）。
- SQLite 持久化：项目/区域/纹理/凸线/标签/图例/元素/检查/冲突/报告/决定/规范包 12 张表。
- 实体指纹（SHA-256）幂等：相同内容重复提交返回既有实体。
- 双架构 Docker（linux/amd64、linux/arm64）基线验证。
