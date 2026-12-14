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
