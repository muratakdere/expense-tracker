-- +goose Up
CREATE TABLE users (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    name VARCHAR(100) NOT NULL,
    email VARCHAR(255) NOT NULL,
    password VARCHAR(255) NOT NULL,
    age INTEGER NOT NULL,
    CONSTRAINT users_age_non_negative CHECK (age >= 0)
);

CREATE UNIQUE INDEX idx_users_email ON users (email);

-- +goose Down
DROP TABLE IF EXISTS users;
