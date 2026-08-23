# BENZHI 评测说明 — task193-tactilegraph

触觉图形纹理语义可达性复核台：登记区域/纹理/凸线/标签/图例 -> 触摸可达图检查
（纹理区分度、边界连续性、标签间距、图例覆盖）-> 复核决定 -> 规范包发布 -> 版本化。

## 命令

```bash
CGO_ENABLED=0 GOTOOLCHAIN=local go build ./...
CGO_ENABLED=0 GOTOOLCHAIN=local go vet   ./...
CGO_ENABLED=0 GOTOOLCHAIN=local go test  ./...
go run ./cmd/tactilegraph --smoke-test --db smoke.db
```

## API（/api 前缀，JSON）

浏览器复核页：启动服务后访问 `GET /` 或 `http://localhost:8080/`；页面可创建项目并查看空间元素、纹理/图例映射、检查结果和冲突。

- 项目：POST/GET `/api/projects`，GET `/api/projects/{id}`，POST `/api/projects/{id}/fork`
- 区域：POST/GET `/api/projects/{id}/regions`，PATCH `/api/regions/{rid}`
- 纹理：POST/GET `/api/projects/{id}/textures`
- 凸线：POST/GET `/api/projects/{id}/lines`
- 标签：POST/GET `/api/projects/{id}/labels`
- 图例：POST/GET `/api/projects/{id}/legends`
- 检查：POST `/api/projects/{id}/check`，GET `/api/projects/{id}/checks`
- 冲突：GET `/api/projects/{id}/conflicts`，POST `/api/conflicts/{cid}/resolve`
- 报告：POST/GET `/api/projects/{id}/reports`，GET `/api/reports/{rid}`，
  GET `/api/reports/{rid}/decisions`，POST `/api/reports/{rid}/decide`，POST `/api/reports/{rid}/freeze`
- 发布：POST `/api/projects/{id}/publish`，GET `/api/projects/{id}/packages`，
  GET `/api/projects/{id}/packages/{ver}`，GET `/api/projects/{id}/compare?base=1&head=2`
- 自检：GET `/api/stats`，GET `/api/health`

## --smoke-test 契约

不启动长驻服务；真实创建项目/区域/纹理/凸线/标签/图例 -> 检查（预期先失败）-> 修复 ->
复核通过并冻结 -> 发布规范包 -> 验证已发布不可编辑 -> 关闭并重开数据库验证恢复，退出码 0。

## Docker 双架构

```bash
bash build_benzhi_docker.sh <镜像名> linux/amd64
bash build_benzhi_docker.sh <镜像名> linux/arm64
docker run --rm <镜像名> --smoke-test   # 判据：exit 0
```
