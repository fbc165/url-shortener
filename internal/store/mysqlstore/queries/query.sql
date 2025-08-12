-- name: GetUserUrlByCode :one
SELECT * FROM url_shortener
WHERE code = ? LIMIT 1;

-- name: ListShortenedUrls :many
SELECT * FROM url_shortener
ORDER BY user_url;

-- name: CreateUrlShortener :execresult
INSERT INTO url_shortener (
  user_url, code
) VALUES (
  ?, ?
);

-- name: DeleteShortenedUrl :exec
DELETE FROM url_shortener
WHERE id = ?;