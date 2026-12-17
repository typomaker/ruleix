GOLANGCI_LINT_VERSION := v2.12.2

.PHONY: test lint lint-install check

test:
	go test ./...

lint:
	golangci-lint run

lint-install:
	go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)

check: lint test docs

.PHONY: docs test-production

docs:
	python3 -B -m unittest discover -s scripts -p "test_*.py"
	python3 scripts/check_docs.py

test-production:
	@test -f "$$RULEIX_PRODUCTION_DUMP" && test -r "$$RULEIX_PRODUCTION_DUMP" || \
		{ echo "Set RULEIX_PRODUCTION_DUMP to a readable fixture" >&2; exit 1; }
	go test -count=1 -run '^Test(Production|House)' .
