-- +goose Up
ALTER TABLE users ADD COLUMN gender text CONSTRAINT users_gender_check CHECK (gender IN ('male', 'female'));

-- +goose Down
ALTER TABLE users DROP COLUMN gender;
