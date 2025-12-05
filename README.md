# Farm API

This project provides a sample backend for a farm shop, exposing categories, products, and farm information via REST APIs built with Go and Chi.

## Requirements

- Go 1.24+

## Setup

```bash
# Install dependencies
go mod tidy

# Run tests
go test ./...

# Start the server
go run ./cmd/server
```

By default the server stores data in `./farm.db`. Set the `DB_PATH` environment variable to point to a different SQLite database file.

## API Endpoints

| Method | Path              | Description                                                      |
| ------ | ----------------- | ---------------------------------------------------------------- |
| GET    | `/categories`     | Returns all product categories. `includeCount=true` adds counts. |
| GET    | `/products`       | Lists products with optional `categoryId`, `page`, `pageSize`.   |
| GET    | `/products/{id}`  | Returns full details for a single product.                       |
| GET    | `/farm`           | Returns farm introduction data.                                  |

All responses are JSON. Errors are returned as `{ "error": "message" }`.
