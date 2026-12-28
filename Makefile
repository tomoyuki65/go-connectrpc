.PHONY: \
	test test-unit test-integration test-e2e

test: test-unit test-integration test-e2e

test-unit:
	@PKGS=$$(docker compose exec -T api env ENV=testing go list -f '{{if or .TestGoFiles .XTestGoFiles}}{{.ImportPath}}{{end}}' -tags=unit ./...); \
	if [ -z "$$PKGS" ]; then \
		echo "No Unit tests found. Skipping."; \
	else \
		docker compose exec -T api env ENV=testing go test -v -cover -tags=unit $$PKGS; \
	fi

test-integration:
	@PKGS=$$(docker compose exec -T api env ENV=testing go list -f '{{if or .TestGoFiles .XTestGoFiles}}{{.ImportPath}}{{end}}' -tags=integration ./...); \
	if [ -z "$$PKGS" ]; then \
		echo "No Integration tests found. Skipping."; \
	else \
		docker compose exec -T api env ENV=testing go test -v -tags=integration $$PKGS; \
	fi

test-e2e:
	@PKGS=$$(docker compose exec -T api env ENV=testing go list -f '{{if or .TestGoFiles .XTestGoFiles}}{{.ImportPath}}{{end}}' -tags=e2e ./... 2>/dev/null); \
	if [ -z "$$PKGS" ]; then \
		echo "No E2E tests found. Skipping."; \
	else \
		docker compose exec -T api env ENV=testing go test -v -tags=e2e $$PKGS; \
	fi
