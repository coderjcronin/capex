-- +goose Up
CREATE TABLE contributors (
    id int PRIMARY KEY,
    cStatus int NOT NULL,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    name TEXT UNIQUE NOT NULL,
    email TEXT UNIQUE NOT NULL,
    fetname TEXT UNIQUE,
    scenename TEXT UNIQUE,
    streetAddress TEXT,
    phone TEXT,
    joinDate TIMESTAMP,
    idVerified BOOLEAN,
    ndaSigned TIMESTAMP,
    adminNote TEXT
);

-- +goose Down
DROP TABLE contributors;