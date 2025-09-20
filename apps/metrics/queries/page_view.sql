-- name: PageViewRecords :many
SELECT *
FROM page_view_record
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: PageViewRecordCount :one
SELECT count(*) FROM page_view_record;
