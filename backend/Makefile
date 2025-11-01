-include .env
export

ent-generate:
	go tool ent generate ./repository/ent/schema

wire-generate:
	go tool wire ./cmd/api/wire.go
