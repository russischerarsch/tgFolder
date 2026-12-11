CREATE TABLE users (
    id BIGSERIAL PRIMARY KEY,
    telegram_id BIGINT NOT NULL UNIQUE,
    name VARCHAR(100) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL
);
CREATE TABLE folders (
    id BIGSERIAL PRIMARY KEY, 
    user_id BIGINT NOT NULL REFERENCES users(telegram_id) ON DELETE CASCADE,
    name VARCHAR(25) NOT NULL,
    UNIQUE (user_id, name)
);
CREATE TABLE items (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL,         
    folder_name VARCHAR(25) NOT NULL,
    chat_id BIGINT NOT NULL,
    message_id BIGINT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (chat_id, message_id),
    FOREIGN KEY (user_id, folder_name)
        REFERENCES folders(user_id, name)
        ON DELETE CASCADE
        ON UPDATE CASCADE
);