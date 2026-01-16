CREATE TABLE users (
    id BIGSERIAL PRIMARY KEY, 
    username TEXT NOT NULL UNIQUE
);

CREATE TABLE urls (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL FOREIGN KEY REFERENCES users(id),
    original_url TEXT NOT NULL,
    short_key VARCHAR UNIQUE,
    created_a TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
);

CREATE INDEX idx_user_id ON urls(user_id);