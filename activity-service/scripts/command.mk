.PHONY: generate-api
generate-api:
	@./scripts/generate.sh

.PHONY: cov
cov:
	go test -cover ./...

.PHONY: mock
mock:
	mockery

.PHONY: run
run:
	swaggerPath=./internal/pb/swagger/activity_api/activity.swagger.json configPath=./config.yaml go run ./cmd/app


