-- +goose Up
ALTER TABLE users ADD COLUMN phone text CONSTRAINT users_phone_digits CHECK (phone ~ '^[0-9]+$');

-- +goose Down
ALTER TABLE users DROP COLUMN phone;
