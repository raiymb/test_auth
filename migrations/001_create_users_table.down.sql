DROP INDEX IF EXISTS idx_users_username;
DROP INDEX IF EXISTS idx_users_created_at;

DROP TABLE IF EXISTS users;

-- Drop UUID extension (if not needed by other tables)
-- DROP EXTENSION IF EXISTS "uuid-ossp";
