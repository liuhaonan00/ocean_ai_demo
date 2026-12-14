# 证书管理后台 · SQLite 与 HTTP API 设计 v1

后端已实现以下接口。服务使用 Go + Gin 和本地 SQLite，启动与验收步骤见 [README](../README.md)。

## 1. 业务规则与边界

| 问题 | v1 方案 | 影响 |
| --- | --- | --- |
| 撤销后能否重新颁发？ | 不允许。每位学员在同一租户的同一课程终身最多获证一次。 | 撤销是终态，保留原证书和审计记录。新批次遇到已撤销证书也跳过。 |
| 如何处理两个浏览器同时提交？ | 单实例 Go 服务在内存中按键协调请求，SQLite 事务和唯一约束保护业务数据。不引入 Redis。 | 同键同请求共享结果。不同键独立执行，不能重复颁发。进程重启后不再保留原响应和键冲突记录。 |
| 如何显示和排序日期？ | 时间只存 UTC，租户保存 IANA 时区名。前端按租户时区格式化，后端使用同一时区计算列表排序和 CSV 日期。 | 东部使用 Australia/Sydney，西部使用 Australia/Perth。按日期排序时，同日按证书 ID 排序。 |

## 2. 数据模型（7 张表）

| 表 | 职责 | 关键约束 |
| --- | --- | --- |
| tenants | 租户和 IANA 时区 | 租户代码唯一 |
| admins | 演示管理员 | 邮箱唯一，每名管理员归属一个租户 |
| courses | 课程 | 不同租户允许同名 |
| learners | 学员 | 姓名仅用于展示、搜索 |
| enrollments | 学员选课和完成情况 | 同租户、同课程、同学员一条记录 |
| certificates | 证书及撤销状态 | 序列号全局唯一，每条选课最多一张证书，包含已撤销记录 |
| audit_logs | 颁发和撤销事件 | 同一证书、同一事件最多一条，应用只追加 |

每张业务表使用全局数字 ID，跨表关联时同时检查 tenant_id。这样 Bob 传入 East 的课程 ID 不会误选 West 的同号课程。各父表的 UNIQUE(tenant_id, id) 用于复合外键。选课表是课程与学员的关联表，证书引用选课记录，避免再次写入可能不一致的课程和学员 ID。

### 示例库表结构

所有 UTC 字段统一使用 RFC 3339 秒精度，例如 2026-01-10T13:30:00Z。当地日期在查询或展示时生成，不持久化。每个 SQLite 连接均应启用外键检查。

```sql
PRAGMA foreign_keys = ON;

CREATE TABLE tenants (
    id INTEGER PRIMARY KEY,
    code TEXT NOT NULL UNIQUE,
    timezone TEXT NOT NULL
);

CREATE TABLE admins (
    id INTEGER PRIMARY KEY,
    tenant_id INTEGER NOT NULL REFERENCES tenants(id),
    email TEXT NOT NULL UNIQUE,
    UNIQUE (tenant_id, id)
);

CREATE TABLE courses (
    id INTEGER PRIMARY KEY,
    tenant_id INTEGER NOT NULL REFERENCES tenants(id),
    title TEXT NOT NULL,
    UNIQUE (tenant_id, id)
);

CREATE TABLE learners (
    id INTEGER PRIMARY KEY,
    tenant_id INTEGER NOT NULL REFERENCES tenants(id),
    name TEXT NOT NULL,
    UNIQUE (tenant_id, id)
);

CREATE TABLE enrollments (
    id INTEGER PRIMARY KEY,
    tenant_id INTEGER NOT NULL,
    course_id INTEGER NOT NULL,
    learner_id INTEGER NOT NULL,
    completed_at TEXT,
    UNIQUE (tenant_id, id),
    UNIQUE (tenant_id, course_id, learner_id),
    FOREIGN KEY (tenant_id, course_id) REFERENCES courses(tenant_id, id),
    FOREIGN KEY (tenant_id, learner_id) REFERENCES learners(tenant_id, id)
);

CREATE TABLE certificates (
    id INTEGER PRIMARY KEY,
    tenant_id INTEGER NOT NULL,
    enrollment_id INTEGER NOT NULL,
    serial_number TEXT NOT NULL UNIQUE,
    issued_at TEXT NOT NULL,
    status TEXT NOT NULL CHECK (status IN ('ACTIVE', 'REVOKED')),
    revoked_at TEXT,
    UNIQUE (tenant_id, id),
    UNIQUE (tenant_id, enrollment_id),
    FOREIGN KEY (tenant_id, enrollment_id) REFERENCES enrollments(tenant_id, id),
    CHECK ((status = 'ACTIVE' AND revoked_at IS NULL)
        OR (status = 'REVOKED' AND revoked_at IS NOT NULL))
);

CREATE INDEX certificates_by_time
    ON certificates(tenant_id, issued_at DESC, id DESC);

CREATE TABLE audit_logs (
    id INTEGER PRIMARY KEY,
    tenant_id INTEGER NOT NULL,
    certificate_id INTEGER NOT NULL,
    admin_id INTEGER NOT NULL,
    event TEXT NOT NULL CHECK (event IN ('ISSUED', 'REVOKED')),
    occurred_at TEXT NOT NULL,
    UNIQUE (tenant_id, certificate_id, event),
    FOREIGN KEY (tenant_id, certificate_id) REFERENCES certificates(tenant_id, id),
    FOREIGN KEY (tenant_id, admin_id) REFERENCES admins(tenant_id, id)
);
```

选课唯一约束加上证书唯一约束，保证同一学员同一课程只有一张证书。服务不提供物理删除、恢复有效或更换所属选课的入口。数据库阻止跨租户关联及重复记录。服务层还须验证课程完成条件，并保证每次实际状态变更都写入一条审计。仅靠唯一索引无法保证审计一定存在。

## 3. HTTP 接口

详见 [OpenAPI 3.0.3 规范](openapi.yaml) 和 [GoLand 请求示例](api.http)。管理员和课程列表直接返回 JSON 数组，证书列表使用分页对象。

统一前缀 `/api/v1`。除演示身份列表外，均要求 `X-Actor: alice@east.test` 或 `X-Actor: bob@west.test`。中间件查询 admins 和 tenants，得到管理员 ID、租户 ID 和时区。前端不能指定 tenant_id。所有业务查询和更新都按当前租户过滤，包括关联查询、计数、详情及导出。

| 方法 | 路径 | 成功结果 |
| --- | --- | --- |
| GET | /actors | 200，演示管理员列表，仅返回 email、tenant_code、timezone |
| GET | /learners | 200，去重分页的学生、全部已选课程名称及租户总计 |
| GET | /learners/:id/enrollments | 200，学生各门课的完成时间和证书状态 |
| GET | /courses | 200，本租户课程列表，每项包含 id、title、enrolled_count、completed_count、eligible_count |
| GET | /audit-logs | 200，按操作时间及事件 ID 倒序返回本租户的审计记录 |
| GET | /certificates | 200，证书分页列表 |
| GET | /certificates/:id | 200，单张证书，另含 revoked_at，可为空 |
| POST | /certificates/bulk-issue | 200，逐人结果，必须携带 Idempotency-Key |
| POST | /certificates/:id/revoke | 200，撤销后的证书详情，重复调用返回现有状态 |
| GET | /certificates/export | 200，按列表条件导出 CSV 文件 |

演示身份选择不提供真实身份认证。GET /actors 是唯一允许列出两个租户演示身份的入口。课程 completed_count 包括已获证的完课者，eligible_count 仅统计完课且从未获证的学员。使用 LEFT JOIN 检查该租户该选课是否存在任意证书，不按状态过滤。提交时重新判断资格。

### 学生和审计查询

学生列表支持 q、course_id 和 status。选择课程时，ALL 查询已选该课的学生，NOT_ENROLLED 查询未选该课的学生。未指定课程时，ALL 查询所有学生，NOT_ENROLLED 查询没有选课的学生。COMPLETED 和 INCOMPLETE 分别匹配至少一条已完成或未完成的相关记录。同一学生可同时符合两种筛选。summary 始终为租户全量统计，total 为过滤后的学生数，列表进度为学生全部课程的进度。启动时在运行库为 enrollments(tenant_id, learner_id, course_id) 创建索引。

审计查询支持 q（学生姓名或证书编号）、event（ISSUED 或 REVOKED）、from 和 to（当地日期，含首尾两天）。服务端将日期转换为 UTC 起点和结束日期次日零点，采用左闭右开范围。两个列表均支持 page 和 page_size。

### 列表和详情

`GET /api/v1/certificates?q=Alex&page=1&page_size=20&sort=issue_date&order=desc`

- q 去除前后空白后，对姓名或序列号做字面子串匹配，英文忽略大小写。空串匹配全部。使用参数绑定，百分号和下划线按普通字符处理。
- page 从 1 开始，page_size 默认 20，范围 1 到 100。超出最后一页返回空数组。
- sort 仅接受 issue_date、learner_name、course_title、serial_number。order 仅接受 asc、desc。默认按 issue_date 降序。服务端将字段映射到固定 SQL 表达式，主排序值相同则按证书 ID 同向排序。
- 列表顶层返回 timezone。详情返回与列表单项相同的字段，另含 timezone 和可空的 revoked_at。issued_at 和 revoked_at 统一为 UTC 字符串。

```json
{
  "timezone": "Australia/Sydney",
  "items": [{
    "id": 501,
    "serial_number": "E-000501",
    "learner_name": "Alex Lee",
    "course_title": "Safety 101",
    "issued_at": "2026-01-10T13:30:00Z",
    "status": "ACTIVE"
  }],
  "page": 1,
  "page_size": 20,
  "total": 1
}
```

### 当地时间显示与日期排序

前端将 API 返回的 timezone 传给 `Intl.DateTimeFormat` 的 `timeZone` 选项，格式化 `new Date(issued_at)`。使用 24 小时制（hourCycle 为 h23）。避免读取浏览器默认时区，也不要写死 UTC 偏移。切换租户后丢弃上个租户未完成的请求结果。

| UTC 输入 | East · Australia/Sydney | West · Australia/Perth |
| --- | --- | --- |
| 2026-01-10T13:30:00Z | 2026-01-11 00:30 | 2026-01-10 21:30 |
| 2026-07-10T13:30:00Z | 2026-07-10 23:30 | 2026-07-10 21:30 |

后端使用 Go 的 time.LoadLocation 加载租户时区，按时区名缓存复用。为每个 SQLite 连接注册自定义函数 `local_day(issued_at, timezone)`，用 Go 将 UTC 转成 YYYY-MM-DD。该函数由应用提供，SQLite 默认没有它。默认排序示例为 `ORDER BY local_day(c.issued_at, ?) DESC, c.id DESC`，时区参数取自当前管理员所属租户。先排序再分页，CSV 复用同一日期函数。UTC 索引无法直接满足计算后按当地日期的排序，可在 A6 实测排序开销。

### 批量颁发

```http
POST /api/v1/certificates/bulk-issue
X-Actor: alice@east.test
Idempotency-Key: 896371ec-c60c-4da2-a26d-b693126fe708
Content-Type: application/json

{"course_id":101}
```

```json
{
  "course_id": 101,
  "summary": {"issued": 1, "skipped": 3, "failed": 0},
  "results": [
    {"learner_id": 11, "learner_name": "Taylor Wu", "outcome": "issued", "certificate_id": 604, "serial_number": "E-000604"},
    {"learner_id": 12, "learner_name": "Jordan Chen", "outcome": "skipped", "reason": "INCOMPLETE"},
    {"learner_id": 13, "learner_name": "Alex Lee", "outcome": "skipped", "reason": "ALREADY_CERTIFIED"},
    {"learner_id": 14, "learner_name": "Ivy Lin", "outcome": "skipped", "reason": "PREVIOUSLY_REVOKED"}
  ]
}
```

#### 两个浏览器的并发约定

一次主动提交生成一个新 UUID，提交期间禁用按钮。超时、断网、收到可重试错误时复用原键。两个浏览器各自点击通常生成不同键，前端不必跨浏览器同步。接口仅接受正整数 course_id，拒绝未知字段，因此可直接比较解析后的课程 ID，不受 JSON 空格影响。

| 同一管理员的操作 | 处理 | 预期结果 |
| --- | --- | --- |
| 同键、同课程，串行或并发 | 后到请求等待执行完成，或读取已完成响应 | 返回相同的原始批次结果，不追加审计 |
| 同键、不同课程 | 即使首个请求仍在进行也返回 409 | 不覆盖首次请求 |
| 不同键、同课程 | 各自进入 SQLite 写事务，获得写锁后重新检查资格 | 若只有一名符合条件的学员，先提交者返回 issued，另一个返回 skipped |
| 新键、课程下已有撤销记录 | 保留旧证书 | 对该学员返回 skipped，原因为 PREVIOUSLY_REVOKED |

#### 内存幂等与数据库事务

1. 校验身份、请求体和长度为 1 到 128 的非空 Idempotency-Key。在 Go 服务进程内维护仅用于批量颁发的共享表，以 `(tenant_id, admin_id, key)` 为键，记录课程 ID、完成信号和原始响应。不同租户或管理员互不影响。
2. 用互斥锁原子地查询或登记正在处理的请求。同键异课程立即返回 409。同键同课程等待完成信号或读取缓存。登记、查询后即释放互斥锁，等待和数据库操作均在锁外进行。等待方取消请求不取消首个任务。
3. 首个请求在同一 SQLite 连接上开启 BEGIN IMMEDIATE，取得写锁后按租户确认课程归属并查询选课记录。跨租户或不存在的课程返回 404，回滚且不写入审计。
4. 按选课 ID 处理。未完成返回 INCOMPLETE，已持证返回 ALREADY_CERTIFIED，已撤销返回 PREVIOUSLY_REVOKED，均为 skipped。仅为已完成且从未获证的学员插入证书并追加 ISSUED 审计。用 `ON CONFLICT(tenant_id, enrollment_id) DO NOTHING` 兜底，只为真正插入的证书写审计。序列号冲突需单独处理。
5. 可隔离的单人错误通过 SAVEPOINT 回滚该人的写入，例如 `{"learner_id":11,"learner_name":"Taylor Wu","outcome":"failed","reason":"SERIAL_CONFLICT"}`。审计写入失败或未知数据库故障整批回滚。先构造响应再提交，只有提交成功才发布成功结果、唤醒等待者并返回 200。回滚时也要唤醒等待者，传递本次错误并释放键供重试。
6. 演示版在单次服务进程生命周期保留已完成响应，不设置自动过期。原键重放返回历史批次结果，证书当前状态以详情接口为准。

**可靠性边界**：进程重启或提交后、写入内存前崩溃时，SQLite 仍能阻止重复发证和审计，但重试可能从 issued 变成 skipped，同键异课程也无法识别为 409。内存占用随批次数和响应大小增长。若要求跨重启或多实例保证相同响应，需将键、请求指纹和结果与证书放进同一 SQLite 事务，仍无需 Redis。

### 撤销

前端二次确认后调用 POST，无需请求体。在同一写事务内执行条件更新，条件为当前 tenant_id、证书 ID 和 ACTIVE 状态，同时设置 revoked_at。只有实际更新一行才追加 REVOKED 审计。未更新时按租户查详情，已撤销返回 200，查不到返回 404。审计写入失败则回滚状态变更。

### CSV 导出

`GET /api/v1/certificates/export?q=Alex&sort=issue_date&order=desc`

复用列表的搜索、租户过滤、排序和同值排序规则，去掉分页。响应类型为 text/csv，编码 UTF-8。按顺序输出 learner_name、course_title、serial_number、issue_date，日期按租户时区从 issued_at 动态计算，格式为 YYYY-MM-DD。使用 Go encoding/csv 正确转义逗号、双引号和换行。

使用独立读连接逐行读取并分批刷新响应，不将全部记录加载到内存。客户端断开时结束查询并关闭游标。开始发送响应后如遇读取错误，终止传输并记录错误，不在 CSV 中混入 JSON 错误内容。

### 错误约定

统一格式为 `{"error":{"code":"IDEMPOTENCY_CONFLICT","message":"该键已用于不同请求"}}`。

| HTTP | code | 条件 |
| --- | --- | --- |
| 400 | INVALID_REQUEST | 参数错误、未知排序字段、缺少幂等键 |
| 401 | INVALID_ACTOR | 缺少管理员身份或身份未知 |
| 404 | NOT_FOUND | 资源不存在或不属于当前租户 |
| 409 | IDEMPOTENCY_CONFLICT | 同一管理员复用幂等键且请求内容变化 |
| 503 | DATABASE_BUSY | 写锁等待超时。客户端按原键重试 |
| 500 | INTERNAL_ERROR | 未预期错误，响应不包含 SQL 或内部路径 |

## 4. SQLite 运行与验收计划

启动时启用 WAL。每个连接都配置 foreign_keys=ON 和 busy_timeout。建议单独使用一个写连接和至少两个读连接，避免导出占满整个连接池。写事务内只使用同一连接。普通并发重试应等待首个事务完成并复用结果，503 仅用于超过等待上限的异常情况。

| 场景 | 验证重点 |
| --- | --- |
| A1 | 两租户都有 Safety 101 和 Alex Lee。Bob 查询 East 详情或以新键颁发 East 课程应返回 404，列表、导出仅含 West，审计与证书数量不变。 |
| A2 | 单进程内同键串行重复及并发提交，逐份比较响应。另用两个浏览器不同键同时操作同一课程，核对每位符合条件者只有一张新证书、每张只有一条颁发审计。 |
| A3 | 同键换课程应返回 409，重放原请求仍返回原始结果。 |
| A4 | 同一课程混合未完成、已持证、已撤销、可颁发四类学员，逐人核对原因、汇总计数和 eligible_count。 |
| A5 | 同一 UTC 时刻 2026-01-10T13:30:00Z，悉尼显示次日 00:30，珀斯显示当日 21:30。再用七月样例检查夏令时差异。浏览器切换至其他时区后，核对列表、详情和 CSV 的日期及排序。 |
| A6 | 独立测试库生成 10 万张 East 证书，包含同名学员、同日记录及 West 对照数据。带搜索排序导出两次，核对行数、内容和顺序，每次不超过 60 秒。首次导出期间列表请求应成功。 |
| A7 | 连续和并发撤销同一张有效证书，核对最终状态、首次撤销时间不变且仅一条撤销审计。再用新键颁发，核对该学员仍只有原来那张已撤销证书。 |

使用 `make test-export` 在本机实测导出和并发读取。姓名或序列号的任意子串搜索可能扫描当前租户全部证书，应根据 A6 测量结果决定是否优化。
