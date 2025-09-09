CREATE TABLE IF NOT EXISTS users (
    id BIGSERIAL PRIMARY KEY,
    username VARCHAR(255)
);

CREATE TABLE IF NOT EXISTS user_passwords (
    of_user_id BIGINT NOT NULL,
    hashed VARCHAR(128) NOT NULL,
    valid_from TIMESTAMP NOT NULL,
    FOREIGN KEY (of_user_id) REFERENCES users(id)
);

-- Index for faster lookups by user
CREATE INDEX idx_user_passwords_user_id ON user_passwords(of_user_id);

CREATE TABLE IF NOT EXISTS download_tasks (
    id BIGSERIAL PRIMARY KEY,
    of_user_id BIGINT NOT NULL,
    download_type SMALLINT NOT NULL,
    url TEXT NOT NULL,
    download_status SMALLINT NOT NULL,
    metadata TEXT NOT NULL,
    is_deleted BOOLEAN,
    FOREIGN KEY (of_user_id) REFERENCES users(id)
);

-- Index for faster lookups by user
CREATE INDEX idx_download_tasks_user_id ON download_tasks(of_user_id);