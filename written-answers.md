1 Question 1
The RC for rolling update failed is due to the new dev will drop `display_name` column, while the old dev are still reading the column, thus deployment failed and we cannot rollback

To Fix this, we need mul:
- Add new 