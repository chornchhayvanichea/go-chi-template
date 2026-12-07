chat-backend/
├── cmd/api/main.go
├── internal/
│ ├── auth/
│ │ ├── handler.go # /register, /login, /refresh
│ │ ├── service.go
│ │ ├── jwt.go
│ │ ├── password.go
│ │ └── middleware.go # RequireAuth, user ID in context
│ ├── user/
│ │ ├── handler.go
│ │ └── service.go
│ ├── conversation/
│ │ ├── handler.go
│ │ └── service.go
│ ├── message/
│ │ ├── handler.go
│ │ └── service.go
│ ├── ws/
│ │ ├── hub.go
│ │ └── client.go
│ ├── db/ # sqlc output, shared by all features
│ │ └── *.sql.go
│ ├── platform/
│ │ ├── config/config.go
│ │ ├── httpx/ # JSON helpers, error responses, logging/cors middleware
│ │ └── apperr/errors.go
│ └── server/
│ └── router.go # mounts each feature's routes
├── db/
│ ├── migrations/
│ └── queries/ # users.sql, conversations.sql, messages.sql
├── sqlc.yaml
├── docker-compose.yml
└── Makefile

postgres://USER:PASSWORD@HOST:PORT/DATABASE?sslmode=disable

migrate create -ext sql -dir db/migrations -seq create_products

migrate -database "$DATABASE_URL" -path db/migrations up        # apply all
migrate -database "$DATABASE_URL" -path db/migrations version # which version you're on (number)
migrate -path ./migrations -database "$DATABASE_URL" version
sqlic generate
