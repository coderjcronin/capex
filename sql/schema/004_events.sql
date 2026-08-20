-- +goose Up
CREATE TABLE events (
    id int PRIMARY KEY,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    eventName TEXT UNIQUE NOT NULL,
    eventDate TIMESTAMP NOT NULL,
    eventLocation TEXT NOT NULL,
    eventDescription TEXT,
    educators INT[],
    vendors INT[],
    attendanceDemo INT[],
    attendancePlay INT[],
    attendanceFull INT[],
    volunteer INT[],
    adminNote TEXT
);
-- +goose Down
DROP TABLE events;