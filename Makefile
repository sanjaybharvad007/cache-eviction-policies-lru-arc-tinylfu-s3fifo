.PHONY: all test vet experiments report
all: vet test experiments report

test:
	go test ./...

vet:
	test -z "$$(gofmt -l .)"
	go vet ./...

experiments:
	go run ./cmd/cache-bench

report:
	python3 scripts/report.py
