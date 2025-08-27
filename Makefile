# Adding a '@' so that it doesn't print in the terminal
build:
	@go build -o bin/fs

run: build
	@./bin/fs

test:
	@go test ./... -v