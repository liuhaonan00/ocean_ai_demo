-- Run on a separate copy of demo.db.example. Search for Load- to match exactly 100,000 rows.
PRAGMA foreign_keys = ON;
BEGIN IMMEDIATE;
CREATE TEMP TABLE seq(n INTEGER PRIMARY KEY);
WITH RECURSIVE numbers(x) AS (
  VALUES(1) UNION ALL SELECT x+1 FROM numbers WHERE x<100000
) INSERT INTO seq SELECT x FROM numbers;

INSERT INTO learners(id, tenant_id, name)
SELECT 1000000+n, 1, printf('Load-%04d', n%1000) FROM seq;
INSERT INTO enrollments(id,tenant_id,course_id,learner_id,completed_at)
SELECT 1000000+n, 1, 101, 1000000+n, '2026-01-01T00:00:00Z' FROM seq;
INSERT INTO certificates(id,tenant_id,enrollment_id,serial_number,issued_at,status)
SELECT 1000000+n, 1, 1000000+n, printf('E-LOAD-%06d',n),
       printf('2026-01-%02dT13:30:00Z',1+n%28), 'ACTIVE' FROM seq;
INSERT INTO audit_logs(tenant_id,certificate_id,admin_id,event,occurred_at)
SELECT 1, c.id, 1, 'ISSUED', c.issued_at FROM certificates c
JOIN seq ON c.id=1000000+seq.n WHERE c.tenant_id=1;
DROP TABLE seq;
COMMIT;
