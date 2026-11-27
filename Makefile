.PHONY: run build fmt test check

run:
	go run ./cmd/controller

build:
	go build ./...

fmt:
	go fmt ./...

test:
	go test ./...

check:
	@files=$$(gofmt -l .) || exit 1; \
	if [ -n "$$files" ]; then printf 'Run make fmt to format:\n%s\n' "$$files"; exit 1; fi
	go vet ./...
	go test ./...
