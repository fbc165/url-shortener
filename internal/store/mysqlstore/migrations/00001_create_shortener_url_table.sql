-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS url_shortener (
    id INTEGER PRIMARY KEY AUTO_INCREMENT,
    user_url varchar(255) NOT NULL,
    code varchar(15) UNIQUE NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP NOT NULL
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS url_shortener;
-- +goose StatementEnd
