ALTER TABLE users
ADD COLUMN full_name VARCHAR(200);

ALTER TABLE users
ADD CONSTRAINT chk_users_full_name_length
CHECK (full_name IS NULL OR (LENGTH(BTRIM(full_name)) BETWEEN 1 AND 200));
