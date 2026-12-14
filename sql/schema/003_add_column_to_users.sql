-- +goose up
ALTER TABLE users
ADD COLUMN hash_password VARCHAR(255) DEFAULT 'unset' NOT NULL;

-- +goose down
ALTER TABLE users DROP COLUMN hash_password;
