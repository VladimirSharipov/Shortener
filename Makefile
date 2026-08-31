.PHONY: proto run-gateway run-shortener test

proto:
	protoc --go_out=. --go_opt=module=github.com/VladimirSharipov/shortener \
		--go-grpc_out=. --go-grpc_opt=module=github.com/VladimirSharipov/shortener \
		proto/shortener/shortener.proto

run-shortener:
	go run ./cmd/shortener

run-gateway:
	go run ./cmd/gateway

test:
	go test ./...
