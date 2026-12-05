.PHONY: run build

run:
	go run ./cmd/workbench

build:
	go build -o bin/workbench ./cmd/workbench
