DB_PATH ?= $(CURDIR)/demo.db
PORT ?= 18086

.PHONY: start api web test test-race test-export

start: web
	$(MAKE) api WEB_ROOT="$(CURDIR)/frontend/dist"

frontend/node_modules/.installed: frontend/package.json frontend/package-lock.json
	npm --prefix frontend ci --prefer-offline --no-fund --no-audit
	touch $@

web: frontend/node_modules/.installed
	npm --prefix frontend run build

api:
	@if [ ! -e "$(abspath $(DB_PATH))" ]; then cp -n demo.db.example "$(abspath $(DB_PATH))"; fi
	cd backend && WEB_ROOT="$(WEB_ROOT)" DB_PATH="$(abspath $(DB_PATH))" PORT="$(PORT)" go run ./cmd/server

test: frontend/node_modules/.installed
	cd backend && go test ./...
	npm --prefix frontend run typecheck

test-race:
	cd backend && go test -race ./...

test-export:
	cd backend && OCEAN_TEST_EXPORT=1 go test -count=1 -v ./internal/console -run '^TestExportGrowth$$'
