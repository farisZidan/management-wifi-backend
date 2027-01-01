# Opsional. Di Windows jalankan dari Git Bash setelah install make.
DB ?= postgres://wifi:wifi@localhost:5432/wifi?sslmode=disable

.PHONY: run test lint fmt vet check migrate-up migrate-down migration swag

run:          ; go run ./cmd/api
test:         ; go test ./...
lint:         ; golangci-lint run ./...
fmt:          ; gofmt -w .
vet:          ; go vet ./...
check: fmt vet lint test
migrate-up:   ; migrate -path migrations -database "$(DB)" up
migrate-down: ; migrate -path migrations -database "$(DB)" down 1
migration:    ; migrate create -ext sql -dir migrations $(name)
swag:         ; swag init -g cmd/api/main.go -o api/docs
