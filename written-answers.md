Question 1
The RC for rolling update failed is due to the new dev will drop `display_name` column, while the old dev are still reading the column, thus deployment failed and we cannot rollback

To Fix this, we need mul:
- Add new column `full_name` in DB
- Deploy a new build, double write `display_name` and `full_name`
- If everything looks good, deploy a new build, switch read from `display_name` to `full_name`
- If everything looks good, deploy a new build, only write `full_name`
- If everything looks good, deploy a new build, deprecate the `display_name` in the service
- If everything looks good, drop the `display_name` in DB

Question 2
The timeline is:
- A reads the cache. but missed
- A reads from DB, value is ACTIVE
- B writes the DB to REVOKED
- B deletes Cache
- A writes the ACTIVE to CACHE
  
Shorter TTL cannot guarantee the value is always update

To fix this, we should use optimistic lock
- Add version column into DB
- When A gets the certificate value, it iss the cache, then read `ACTIVE` and version from DB
- B updates DB to `REVOKE`, and new version
- B updates cache with `REVKOE` and new version
- When A is trying to update cache, the lua script will check the current version is newer then existing version in Cache, and get rejected
- Then A will retry the whole reading flow, read the cache again, and gets REVOKE states

Question 3
The RC is:
- Since B's latency has increased to 2 second. Req A -> B will timeout
- Initially, A->B's QPS is 1000, with up to three times retry, we can have up to 4000 QPS now
- To handle these request, we need about 1000 * 0.4 = 400 worker, but service A only have 50 workers~ 
- Therefore, service A will use up all workers, and cannot handler rest of requesrts
  
To Fix this
- We should use circuit broker, if A->B got issue to a threshold, we should prevent the request for some time, after cooldown, we can retry
- Isolate the /report endpoint, eg, it can only take up to 20 works
- Can use service discovery, if service B is unhealthy, we can just return 409
