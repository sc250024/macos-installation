ROOT_DIR := $(shell dirname $(realpath $(firstword $(MAKEFILE_LIST))))

# Set default target to 'help' if no target is specified
.DEFAULT_GOAL := help

.PHONY: build
build: ## Build the macos-install CLI tool
	@echo "Building macos-install..."
	go build -o $(ROOT_DIR)/bin/macos-install $(ROOT_DIR)

.PHONY: build-and-move
build-and-move: build ## Build macos-install CLI tool and move it to $(brew --prefix)/bin
	$(eval BREW_PREFIX := $(shell brew --prefix))
	@echo "Moving binary to $(BREW_PREFIX)/bin..."
	@mv $(ROOT_DIR)/bin/macos-install "$(BREW_PREFIX)/bin/macos-install"

.PHONY: clean
clean: ## Cleanup all build artifacts and project Docker images
	@echo "Cleaning directories..."
	rm -f $(ROOT_DIR)/macos-install
	rm -rf $(ROOT_DIR)/bin/
	rm -rf $(ROOT_DIR)/completions/
	rm -rf $(ROOT_DIR)/dist/

.PHONY: docs
# Generate CLI documentation
docs: ## Generate CLI documentation using Cobra's GenMarkdownTree
	@$(ROOT_DIR)/scripts/gen-docs.sh

.PHONY: verify-docs
# Generate and verify CLI documentation
verify-docs: docs ## Generate CLI documentation and verify it's up to date
	@$(ROOT_DIR)/scripts/verify-docs.sh

.PHONY: verify-action-pinning
# Verify all GitHub Actions references are pinned to commit SHAs
verify-action-pinning: ## Verify all GitHub Actions references are pinned to commit SHAs
	@$(ROOT_DIR)/scripts/verify-action-pinning.sh

.PHONY: secret-scan
# Scan the working tree for committed credentials
secret-scan: ## Scan the working tree for credentials that should never be committed
	@echo "Scanning for secrets..."
	@command -v gitleaks >/dev/null 2>&1 || { \
		echo "gitleaks is not installed. Please install it from Homebrew using 'brew install gitleaks'"; \
		exit 1; \
	}
	@# Scanned from the root as a relative path, so that a finding is reported
	@# under the path the allowlist in .gitleaks.toml is written against.
	cd $(ROOT_DIR) && gitleaks dir . --config .gitleaks.toml --redact --no-banner

.PHONY: golangci-lint
# Run GolangCI-Lint to check for code quality issues
golangci-lint: ## Run GolangCI-Lint to check for code quality issues
	@echo "Running GolangCI-Lint..."
	GOOS=darwin golangci-lint run --max-issues-per-linter=0 --max-same-issues=0 --verbose
	GOOS=linux golangci-lint run --max-issues-per-linter=0 --max-same-issues=0 --verbose


.PHONY: goreleaser-snapshot
# Run GoReleaser in snapshot mode
goreleaser-snapshot: ## Run GoReleaser in dev mode (intended for local development)
	@echo "Running GoReleaser snapshot (dev)..."
	goreleaser release --config $(ROOT_DIR)/.goreleaser.yaml --clean --snapshot --verbose

.PHONY: gotestsum
# Run tests with gotestsum for better output
gotestsum: ## Run tests with gotestsum for better output
	@echo "Running tests with gotestsum..."
	gotestsum --format github-actions -- -race -count=1 -parallel=10 ./...

.PHONY: test
test: ## Run all tests
	@echo "Running tests..."
	go test -race -count=1 -parallel=10 ./...

.PHONY: test-integration
# Run the end-to-end tests, which are kept behind the 'integration' build tag
test-integration: ## Run the end-to-end tests against a freshly built binary
	@echo "Running integration tests..."
	go test -tags=integration -count=1 $(ROOT_DIR)/tests/integration/...

.PHONY: update-brewfile
# Record the Homebrew packages installed on this machine
update-brewfile: ## Rewrite brew/Brewfile from the Homebrew packages installed on this machine
	@echo "Updating Brewfile..."
	@# The Brewfile only holds taps, formulae and casks. Naming them keeps brew bundle
	@# from also querying npm, Go, Cargo and the other package managers it dumps by
	@# default, any of which can fail on a machine and abort the whole dump.
	brew bundle dump --force --taps --formulae --casks --file $(ROOT_DIR)/brew/Brewfile

.PHONY: help
# Display help information about available targets
help: ## Show this help message
	@echo "Available targets:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-34s\033[0m %s\n", $$1, $$2}'
