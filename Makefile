test:
	go test -cover -race -v ./...

benchmark:
	go test -v ./... -bench=. -run=xxx -benchmem

run:
	go run ./cmd/main.go

wire:
	cd cmd/app && go run github.com/google/wire/cmd/wire

.PHONY: test benchmark run wire
