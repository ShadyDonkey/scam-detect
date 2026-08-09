-- +goose Up
CREATE table if not exists hashes (
    id integer primary key AUTOINCREMENT,
    hash blob not null,
    note text,
    created_by text not null,
    created_at timestamp not null default CURRENT_TIMESTAMP
);

create unique index if not exists hashes_hash_idx on hashes (hash);

-- +goose Down
drop table IF EXISTS hashes;