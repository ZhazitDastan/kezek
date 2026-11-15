-- +goose Up
ALTER TABLE staff
    ADD COLUMN user_id BIGINT REFERENCES users(id) ON DELETE SET NULL;

CREATE UNIQUE INDEX staff_business_user_uniq
    ON staff (business_id, user_id)
    WHERE user_id IS NOT NULL;

CREATE INDEX staff_user_id_idx ON staff (user_id);

-- +goose Down
DROP INDEX IF EXISTS staff_user_id_idx;
DROP INDEX IF EXISTS staff_business_user_uniq;
ALTER TABLE staff DROP COLUMN IF EXISTS user_id;

