BINARY := bin/daily-media-platform
BACKFILL_DIR ?= $(HOME)/.hermes/data
DB_PATH ?= $(HOME)/.hermes/data/daily-media-platform/daily-media.db

.PHONY: web-install build-web build test backfill clean

web-install:
	cd web && npm install

build-web:
	cd web && npm run build
	@touch internal/webui/dist/.gitkeep

build: build-web
	mkdir -p bin
	go build -o $(BINARY) ./cmd/server

test:
	go vet ./...
	go test -race ./...
	cd web && npx tsc --noEmit

backfill: build
	./$(BINARY) -db-path "$(DB_PATH)" -backfill-dir "$(BACKFILL_DIR)"

clean:
	rm -rf bin
	find internal/webui/dist -mindepth 1 ! -name '.gitkeep' -delete
