.PHONY: server init-npay test-mq build tidy vendor kitex-gen test smoke e2e

kitex-gen:
	kitex -module gowork -service npay ./idl/npay.thrift
	kitex -module gowork -service user ./idl/user.thrift

build:
	go build -o bin/server ./cmd/server
	go build -o bin/init_npay ./cmd/init_npay

server:
	go run ./cmd/server

init-npay:
	go run ./cmd/init_npay

test-mq:
	go run ./cmd/test_mq

tidy:
	go mod tidy

vendor:
	go mod vendor

test:
	go test ./...

smoke:
	bash scripts/smoke.sh

e2e:
	bash scripts/e2e.sh
