DB_PATH ?= $(CURDIR)/demo.db
PORT ?= 18086

.PHONY: start test test-race test-export

start:
	@if [ ! -e "$(abspath $(DB_PATH))" ]; then cp -n demo.db.example "$(abspath $(DB_PATH))"; fi
	cd backend && DB_PATH="$(abspath $(DB_PATH))" PORT="$(PORT)" go run ./cmd/server

test:
	cd backend && go test ./...

test-race:
	cd backend && go test -race ./...

test-export:
	cd backend && OCEAN_TEST_EXPORT=1 go test -count=1 -v ./internal/console -run '^TestExportGrowth$$'
