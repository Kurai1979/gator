-- +goose Up
create table feeds
(
    id         UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id    UUID references users (id) on delete cascade not null,
    name       varchar(255)                               not null unique,
    url        varchar(2000)                              not null unique,
    created_at timestamp        default current_timestamp not null,
    updated_at timestamp        default current_timestamp not null
);

-- +goose Down
drop table feeds;