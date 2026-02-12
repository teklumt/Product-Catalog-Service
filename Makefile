.PHONY: proto test run migrate

proto:
	protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		proto/product/v1/product_service.proto

test:
	go test ./tests/e2e/... -v

run:
	go run cmd/server/main.go

migrate:
	@echo "Run migrations manually using gcloud spanner or emulator CLI"
	@echo "For emulator: Use spanner-cli or wrench tool"
