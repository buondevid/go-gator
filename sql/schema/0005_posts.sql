-- +goose Up
CREATE TABLE posts (
    id UUID PRIMARY KEY,
    title TEXT,
    url TEXT UNIQUE,
    description TEXT,
    feed_id UUID,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    published_at TIMESTAMP,
    FOREIGN KEY (feed_id) REFERENCES feeds(id) ON DELETE CASCADE
);

-- +goose Down
DROP TABLE posts;