.PHONY: run test upmigrate downmigrate statusm versionm sqlc
run:
	go run ./cmd/server/

sqlc:
	sqlc generate

test:
	go test ./...

upmigrate:
	goose -dir "sql/schema" postgres "postgres://owner:password@localhost:5432/minibank?sslmode=disable" up

downmigrate:
	goose -dir "sql/schema" postgres "postgres://owner:password@localhost:5432/minibank?sslmode=disable" down

statusm:
	goose -dir "sql/schema" postgres "postgres://owner:password@localhost:5432/minibank?sslmode=disable" status

versionm:
	goose -dir "sql/schema" postgres "postgres://owner:password@localhost:5432/minibank?sslmode=disable" version