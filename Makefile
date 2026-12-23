DB_URL ?= postgresql://postgres:postgres@127.0.0.1:5455/postgres

db:
	container system start
	container run -d --name hoopagate-age -e POSTGRES_PASSWORD=postgres -p 127.0.0.1:5455:5432 -v "$(CURDIR)/sql:/docker-entrypoint-initdb.d:ro" apache/age:release_PG18_1.8.0
	@attempts=60; until container exec hoopagate-age pg_isready -q -h 127.0.0.1 -U postgres; do \
		attempts=$$((attempts - 1)); \
		if [ "$$attempts" -eq 0 ]; then echo "PostgreSQL не запустился. Проверьте container logs hoopagate-age" >&2; exit 1; fi; \
		sleep 1; \
	done

web:
	npm --prefix frontend ci
	npm --prefix frontend run build

run: web
	HOOPAGATE_DATABASE_URL="$(DB_URL)" go -C backend run ./cmd/server

deps:
	go -C backend mod tidy

test:
	go -C backend tool gotestsum --format testname -- ./internal/httpapi ./tests

test-db:
	HOOPAGATE_TEST_DATABASE_URL="$(DB_URL)" go -C backend tool gotestsum --format testname -- -count=1 -tags integration ./tests

REPORT = $(CURDIR)/backend/tests/report.txt

test-report:
	@: > "$(REPORT)"; \
	color=$(COLOR); if [ -t 1 ]; then color=1; fi; \
	HOOPAGATE_TEST_DATABASE_URL="$(DB_URL)" HOOPAGATE_REPORT_FILE="$(REPORT)" HOOPAGATE_REPORT_COLOR=$$color \
		go -C backend test -tags integration -count=1 -run 'TestIntegration$$' ./tests >"$(REPORT).log" 2>&1; status=$$?; \
	if [ -s "$(REPORT)" ]; then cat "$(REPORT)"; else cat "$(REPORT).log"; fi; exit $$status

stop:
	container rm -f hoopagate-age

drop:
	-container rm -f hoopagate-age
	rm -rf frontend/node_modules backend/internal/web/dist backend/bin

.PHONY: db web run deps test test-db test-report stop drop
