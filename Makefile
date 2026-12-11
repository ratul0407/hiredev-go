
.PHONY: run up down sqlc

run:
	air

up:
	migrate -source file://internal/infra/db/postgres/migrations -database "postgresql://postgres:postgres@localhost:5432/hiredev_go?sslmode=disable" -verbose up

down:
	migrate -source file://internal/infra/db/postgres/migrations -database "postgresql://postgres:postgres@localhost:5432/hiredev_go?sslmode=disable" -verbose down

sqlc:
	sqlc generate
