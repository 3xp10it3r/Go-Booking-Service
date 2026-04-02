test:
	@go test ./... -v -count=1 -race

run:
	@go run cmd/main.go