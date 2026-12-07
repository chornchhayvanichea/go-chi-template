-- db/queries/products.sql

-- name: CreateProduct :one
INSERT INTO products (
    name,
    quantity,
    description,
    status,
    price
)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetAllProducts :many
SELECT * FROM products ORDER BY created_at;

-- name: GetOneProduct :one
SELECT * FROM products WHERE id = $1;

-- name: UpdateProduct :one
UPDATE products
SET
    name = $2,
    quantity = $3,
    description = $4,
    status = $5,
    price = $6
WHERE id = $1
RETURNING *;

-- name: DeleteProduct :exec
DELETE FROM products WHERE id = $1;
