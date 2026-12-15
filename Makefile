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

# PostgreSQL и Redis в Docker Compose
storage_services = postgres redis
storage_actions = up stop down restart status logs
storage_targets = $(foreach service,storage $(storage_services),$(addprefix $(service)-,$(storage_actions)))
.PHONY: $(storage_targets)
$(storage_targets): services = $(if $(filter storage-%,$@),$(storage_services),$(firstword $(subst -, ,$@)))
storage-up postgres-up redis-up:
	docker compose up -d --wait $(services)
storage-stop storage-down postgres-stop postgres-down redis-stop redis-down:
	docker compose stop $(services)
storage-restart postgres-restart redis-restart:
	docker compose restart $(services)
storage-status postgres-status redis-status:
	docker compose ps -a $(services)
storage-logs postgres-logs redis-logs:
	docker compose logs --tail=100 -f $(services)

pg = docker compose exec -T postgres
psql = $(pg) psql -X -U postgres -d postgres -v ON_ERROR_STOP=1
redis = docker compose exec -T redis redis-cli -e
DUMP ?= build/postgres.dump
PATTERN ?= *
export KEY PATTERN DUMP CONFIRM

.PHONY: storage-check postgres-check postgres-cli postgres-init postgres-tables postgres-query
.PHONY: postgres-accounts postgres-operations postgres-rounds postgres-dump postgres-restore postgres-reset
storage-check: postgres-check redis-check
postgres-check:
	$(pg) pg_isready -U postgres
postgres-cli:
	docker compose exec postgres psql -U postgres -d postgres
postgres-init:
	$(psql) -1 -f - < internal/storage/pgstorage/bank.sql
	$(psql) -1 -f - < internal/storage/pgstorage/game.sql
postgres-tables:
	$(psql) -c '\dt'
postgres-query: export SQL := $(value SQL)
postgres-query:
	$(psql) -c "$${SQL:?Укажите SQL}"
postgres-accounts:
	$(psql) -c 'SELECT * FROM accounts ORDER BY owner LIMIT 50'
postgres-operations postgres-rounds:
	$(psql) -c 'SELECT * FROM $(patsubst postgres-%,%,$@) ORDER BY created DESC LIMIT 50'
postgres-dump:
	@mkdir -p "$$(dirname "$$DUMP")"
	@set -e; tmp=$$(mktemp "$$DUMP.XXXXXX"); trap 'rm -f "$$tmp"' EXIT; \
		$(pg) pg_dump -U postgres -Fc postgres > "$$tmp"; \
		mv "$$tmp" "$$DUMP"; echo "$$DUMP"

.PHONY: confirm-data-change
confirm-data-change:
	@test "$$CONFIRM" = yes || { echo 'Для изменения данных укажите CONFIRM=yes'; exit 1; }
postgres-restore: confirm-data-change
	$(pg) pg_restore -U postgres -d postgres --clean --if-exists --single-transaction < "$$DUMP"
postgres-reset: confirm-data-change
	$(psql) -c 'TRUNCATE rounds, operations, accounts'

.PHONY: redis-check redis-cli redis-info redis-size redis-keys redis-get redis-set redis-ttl redis-del redis-flush
redis-check:
	$(redis) PING
redis-cli:
	docker compose exec redis redis-cli
redis-info:
	$(redis) INFO
redis-size:
	$(redis) DBSIZE
redis-keys:
	$(redis) --scan --pattern "$$PATTERN"
redis-get:
	$(redis) GET "$${KEY:?Укажите KEY}"
redis-set: export VALUE := $(value VALUE)
redis-set: export TTL ?= 60
redis-set:
	$(redis) SET "$${KEY:?Укажите KEY}" "$${VALUE:?Укажите VALUE}" EX "$$TTL"
redis-ttl:
	$(redis) TTL "$${KEY:?Укажите KEY}"
redis-del:
	$(redis) DEL "$${KEY:?Укажите KEY}"
redis-flush: confirm-data-change
	$(redis) FLUSHDB
