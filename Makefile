.PHONY: check test verify run

check:
	test -z "$$(gofmt -l .)" || { echo "These files need 'gofmt -w':"; gofmt -l .; exit 1; }
	go vet ./...
	golangci-lint run

test:
	go test -race ./...

verify: check test
	go run golang.org/x/vuln/cmd/govulncheck@v1.1.4 ./...

# kindly develops with the kindly in this repository rather than an installed release.
run:
	@go run ./cli/kindly $(ARGS)
