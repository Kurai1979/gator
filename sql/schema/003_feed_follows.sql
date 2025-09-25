-- +goose Up
create table feed_follows
(
    id         SERIAL PRIMARY KEY,
    user_id    UUID references users (id) on delete cascade not null,
    feed_id    UUID references feeds (id) on delete cascade not null,
    created_at timestamp       default current_timestamp    not null,
    updated_at timestamp       default current_timestamp    not null,
    unique (user_id, feed_id)
);

-- +goose Down
drop table feed_follows;