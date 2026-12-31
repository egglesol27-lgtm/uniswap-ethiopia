ALTER TABLE users
DROP CONSTRAINT IF EXISTS chk_users_full_name_length;

ALTER TABLE users
DROP COLUMN IF EXISTS full_name;
