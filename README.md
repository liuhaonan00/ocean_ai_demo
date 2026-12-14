# ocean_ai_demo

I started this assessment at **10:19 AM Beijing time (UTC+8) on December 14, 2026**.

## 初始化 SQLite 数据库

首次使用前，请在项目根目录将示例库 `demo.db.example` 复制为本地数据库 `demo.db`。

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

当前提供接口定义，后端尚未实现。可将 `docs/openapi.yaml` 导入支持 OpenAPI 的工具预览。接口统一使用 `/api/v1` 前缀。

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

后端实现后，按实际地址修改 `docs/api.http` 中的 `baseUrl`。其中的 POST 请求会修改本地数据，请使用 `demo.db` 副本。
