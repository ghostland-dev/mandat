.PHONY: test demo docs

test:
	go test ./...

demo:
	go run ./cmd/mandat-demo

docs:
	go run ./cmd/docsite -o site
	@echo "Documentation written to site/index.html"
