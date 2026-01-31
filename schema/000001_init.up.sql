CREATE TABLE users (
    id              serial NOT NULL UNIQUE,
    username        VARCHAR(50) NOT NULL UNIQUE,
    email           VARCHAR(100) NOT NULL UNIQUE,
    password_hash   TEXT NOT NULL,
    created_at      TIMESTAMP WITH TIME ZONE DEFAULT now(),
    updated_at      TIMESTAMP WITH TIME ZONE DEFAULT now()
);

CREATE TABLE lists (
    id      serial NOT NULL UNIQUE,
    title   varchar(255) NOT NULL,
    description   varchar(255) 
);

CREATE TABLE tasks (
    id      serial NOT NULL UNIQUE,
    title   varchar(255) NOT NULL,
    description   varchar(255),
    completed_at TIMESTAMP WITH TIME ZONE
);

CREATE TABLE users_lists (
    id      serial NOT NULL UNIQUE,
    user_id int NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    list_id int NOT NULL REFERENCES lists (id) ON DELETE CASCADE
);

CREATE TABLE lists_tasks (
    id      serial NOT NULL UNIQUE,
    user_id int NOT NULL REFERENCES lists (id) ON DELETE CASCADE,
    list_id int NOT NULL REFERENCES tasks (id) ON DELETE CASCADE
);