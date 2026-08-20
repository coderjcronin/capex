-- +goose Up
create table banlist (
    id int primary key,
    created_at timestamp not null,
    updated_at timestamp not null,
    effective_at timestamp not null,
    contributor_id int references contributors(id) on delete cascade,
    name text not null,
    reason text not null,
    expires_at timestamp,
    admin_note text
);