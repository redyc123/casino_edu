.PHONY: up build test down generate
up: build
	docker compose up -d --build
build:
	mkdir -p build
	CGO_ENABLED=0 GOOS=linux go build -o build/ ./cmd/...
	test -f build/key.pem && test -f build/cert.pem || openssl req -x509 -newkey rsa:2048 -nodes -days 90 -subj /CN=localhost -addext "subjectAltName=DNS:localhost" -keyout build/key.pem -out build/cert.pem
test:
	go test ./...
down:
	docker compose down
generate:
	sh scripts/generate.sh

.PHONY: coverage
coverage:
	mkdir -p build
	go test -coverprofile=build/coverage.out ./...
	go tool cover -html=build/coverage.out -o build/coverage.html
	go tool cover -func=build/coverage.out | tail -1
	@awk 'NR > 1 { total += $$2; if ($$3 > 0) hit += $$2 } END { if (!total || hit * 2 < total) { print "Coverage below 50%"; exit 1 } }' build/coverage.out
