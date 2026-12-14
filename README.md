# ocean_ai_demo

I started this assessment at **10:19 AM Beijing time (UTC+8) on December 14, 2026**.

## 启动后端

需要 Go 1.26 和 Make。在项目根目录运行以下命令，首次构建会下载 Go 依赖。后端使用纯 Go SQLite 驱动。

```sh
make start
```

服务仅监听本机。打开 [演示管理员列表](http://127.0.0.1:18086/api/v1/actors) 可检查启动结果。当前提供 API，前端尚未接入。另开终端可查询 East 租户的证书。

```sh
curl -H 'X-Actor: alice@east.test' 'http://127.0.0.1:18086/api/v1/certificates?q=Alex'
```

使用 `Ctrl+C` 停止。可通过 `make start PORT=18087 DB_PATH=/tmp/ocean-local.db` 使用其他端口和独立数据库。

## 初始化 SQLite 数据库

`make start` 仅在数据库不存在时复制模板，保留已有本地数据。如需手动初始化，请先在项目根目录将 `demo.db.example` 复制为 `demo.db`。

```sh
cp -n demo.db.example demo.db
```

`-n` 会保留已有的 `demo.db`。后续读写请使用 `demo.db`，保留原始模板以便重新初始化。本地数据库及其日志文件已加入 Git 忽略规则。

## 演示数据

| 租户 | 管理员 | 时区 | Safety 101 课程 ID |
| --- | --- | --- | --- |
| East | `alice@east.test` | `Australia/Sydney` | 101 |
| West | `bob@west.test` | `Australia/Perth` | 201 |

两个租户的 `Safety 101` 均包含四种情况。Taylor Wu 已完课待发证，Jordan Chen 尚未完课，Alex Lee 已持证，Ivy Lin 的证书已撤销。

时间均以 UTC 保存。可用 Alex Lee 的颁发时间 `2026-01-10T13:30:00Z` 核对时区转换。悉尼当地时间为 1 月 11 日 00:30，珀斯为 1 月 10 日 21:30。

安装了 SQLite 命令行工具后，可用以下命令检查副本，预期返回 `ok` 和 7 张业务表的名称。

```sh
sqlite3 -readonly demo.db 'PRAGMA integrity_check;' '.tables'
```

## API 设计

[OpenAPI 3.0.3 规范](docs/openapi.yaml) · [GoLand 请求示例](docs/api.http) · [数据库与接口设计](docs/database-api-v1.md)

可将 `docs/openapi.yaml` 导入支持 OpenAPI 的工具预览。接口统一使用 `/api/v1` 前缀。

| 方法 | 路径 | 用途 |
| --- | --- | --- |
| GET | `/actors` | 选择演示管理员 |
| GET | `/courses` | 查询课程、完课人数和可发证人数 |
| GET | `/certificates` | 搜索、排序和分页查看证书 |
| GET | `/certificates/{id}` | 查看证书详情 |
| POST | `/certificates/bulk-issue` | 批量颁发并返回逐人结果 |
| POST | `/certificates/{id}/revoke` | 撤销证书，重复调用保留首次撤销时间 |
| GET | `/certificates/export` | 按当前搜索与排序导出全部匹配记录 |

除 `GET /actors` 外，请求均需携带 `X-Actor`，例如 `alice@east.test`。服务端根据该身份确定租户。批量颁发还需传入 `Idempotency-Key`，重试时复用原键。幂等结果仅保存在当前服务进程内。

在 GoLand 中打开 `docs/api.http` 即可逐个执行示例。若更换端口，请同步修改 `baseUrl`。其中的 POST 请求会修改本地数据，请使用 `demo.db` 副本。


## 后端验收

在仓库根目录执行。测试均使用临时数据库，不修改 `demo.db` 或模板。

| 命令 | 覆盖内容 |
| --- | --- |
| `make test` | 租户隔离、输入校验、并发颁发、时区、撤销及审计回滚 |
| `make test-race` | 使用 Go 竞态检测器执行常规测试，需要本机 C 工具链 |
| `make test-export` | 生成 10 万条数据，导出两次，逐行检查结果及同值排序，并在首次导出期间查询列表 |

### 复现 A1 至 A7

以新数据库副本为起点。可以用 `docs/api.http` 执行请求，或用上表中的自动化测试复现。

| 场景 | 操作与预期结果 |
| --- | --- |
| A1 | Bob 搜索 Alex、导出 CSV，只能看到 West。读取或撤销证书 501、用新键颁发课程 101 均返回 404，证书及审计数量不变。 |
| A2 | Alice 对课程 101 并发及串行提交同一幂等键，响应相同，只有一次颁发和一条颁发审计。两个浏览器独立使用不同键时，只有先取得写锁的请求可为符合条件的学员发证。 |
| A3 | 复用上一步的键将课程改为 102，返回 409。再次使用课程 101 和原键，仍返回首次结果。 |
| A4 | 查看首次颁发结果，应有 1 人获证、3 人跳过，原因依次为未完课、已持证、曾撤销。 |
| A5 | 两个租户分别搜索并导出 Alex，核对上文的悉尼和珀斯日期。JSON 返回 UTC 和租户时区，CSV 直接返回当地日期。 |
| A6 | 运行 `make test-export`，两次均应在 60 秒内完成，内容相同，列表查询成功。 |
| A7 | Alice 连续撤销 501 两次，首次撤销时间不变且仅一条撤销审计。用新键再次颁发课程 101，Alex 仍应跳过。 |

如需手动生成大数据，使用下列命令在独立副本中添加 10 万条 East 证书及审计。需要 sqlite3 命令行工具。新服务启动后访问 `/api/v1/certificates/export?q=Load-&sort=learner_name&order=asc`，请求头使用 Alice，结果恰好匹配新增的 10 万行。

```sh
workdir=$(mktemp -d)
cp demo.db.example "$workdir/load.db"
sqlite3 -bail "$workdir/load.db" < scripts/seed-100k.sql
make start PORT=18087 DB_PATH="$workdir/load.db"
```

### 使用边界

- `X-Actor` 仅模拟演示身份，不提供生产认证。
- 成功批次的响应保存在单个进程的内存中，随批次数增加。重启后无法重放旧响应或识别旧键冲突。数据库唯一约束仍能防止重复颁发。
- 同租户、同学员、同课程最多一张证书，撤销为终态。CSV 按租户当地日期排序时，同日记录按证书 ID 同向排序。
