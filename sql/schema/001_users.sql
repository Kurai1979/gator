-- +goose Up
create table users (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    created_at timestamp default current_timestamp not null,
    updated_at timestamp default current_timestamp not null,
    name varchar(255)  not null unique
);

-- +goose Down
drop table users;