-- migrations/000001_create_users_table.up.sql
CREATE TABLE IF NOT EXISTS users (
    id         UUID         PRIMARY KEY,
    name       VARCHAR(100) NOT NULL,
    email      VARCHAR(150) NOT NULL UNIQUE,
    password   TEXT         NOT NULL,
    created_at TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);