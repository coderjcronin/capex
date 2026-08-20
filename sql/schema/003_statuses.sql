-- +goose Up
CREATE TABLE statuses (
    id int PRIMARY KEY,
    displayName TEXT UNIQUE NOT NULL,
    shortName TEXT UNIQUE NOT NULL,
    description TEXT
);

-- +goose Down
DROP TABLE statuses;