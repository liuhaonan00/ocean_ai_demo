1 Question 1
The RC for rolling update failed is due to the new dev will drop `display_name` column, while the old dev are still reading the column, thus deployment failed and we cannot rollback

To Fix this, we need mul:
- Add new column `full_name` in DB
- Deploy a new build, double write `display_name` and `full_name`
- If everything looks good, deploy a new build, switch read from `display_name` to `full_name`
- If everything looks good, deploy a new build, only write `full_name`
- If everything looks good, deploy a new build, deprecate the `display_name` in the service
- If everything looks good, drop the `display_name` in DB

2 Question 2
The timeline is:
- A read the cache. but missed
- A read from DB, value is ACTIVE
- B write the DB to REVOKED
- B deletes Cache
- A write the ACTIVE to CACHE
  
Shorter TTL cannot guarantee the value is always update

To fix this, we should use optimistic lock
- Add version column into DB
- When A get's the certificate value, it iss the cache, then read `ACTIVE` and version from DB
- B