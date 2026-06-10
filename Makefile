.PHONY: build run start check-deps setup

# Minimum required versions (keep in sync with go.mod and package.json)
MIN_GO_MAJOR  := 1
MIN_GO_MINOR  := 26
MIN_NODE_MAJOR := 25

check-deps:
	@echo "Checking Go version..."
	@if ! command -v go >/dev/null 2>&1; then \
		echo "  ERROR: Go not found. Run: make setup"; exit 1; \
	fi
	@go_ver=$$(go version | awk '{print $$3}' | sed 's/go//'); \
	go_major=$$(echo $$go_ver | cut -d. -f1); \
	go_minor=$$(echo $$go_ver | cut -d. -f2); \
	if [ "$$go_major" -lt $(MIN_GO_MAJOR) ] || \
	   ([ "$$go_major" -eq $(MIN_GO_MAJOR) ] && [ "$$go_minor" -lt $(MIN_GO_MINOR) ]); then \
		echo "  ERROR: Go $(MIN_GO_MAJOR).$(MIN_GO_MINOR)+ required (found $$go_ver). Run: make setup"; exit 1; \
	fi
	@echo "  Go OK: $$(go version | awk '{print $$3}')"
	@echo "Checking Node version..."
	@if ! command -v node >/dev/null 2>&1; then \
		echo "  ERROR: Node not found. Run: make setup"; exit 1; \
	fi
	@node_major=$$(node --version | sed 's/v//' | cut -d. -f1); \
	if [ "$$node_major" -lt $(MIN_NODE_MAJOR) ]; then \
		echo "  ERROR: Node $(MIN_NODE_MAJOR)+ required (found $$(node --version)). Run: make setup"; exit 1; \
	fi
	@echo "  Node OK: $$(node --version)"

setup:
	@echo "Installing/upgrading Go and Node via brew..."
	brew install go node || brew upgrade go node
	@echo "Done. Run 'make start' to build and launch."

build: check-deps
	cd frontend && npm install && npm run build

run: check-deps
	cd backend && go run .

start: build run
