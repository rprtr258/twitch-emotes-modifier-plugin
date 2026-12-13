APP := go run cmd/twemod/main.go

# list available targets
.PHONY: help
help:
	@echo 'Available targets:'
	@awk '/^# / { c = substr($$0, 3); next } /^[a-zA-Z][a-zA-Z0-9_-]*:/ { n = $$1; sub(/:$$/, "", n); printf "  \033[36m%-17s\033[0m %s\n", n, c; c = "" }' $(MAKEFILE_LIST)

# bump dependencies
.PHONY: bump
bump:
	@go get -u ./...
	@go mod tidy

# run tests
.PHONY: test
test:
	@go test ./...

# run linters
.PHONY: lint
lint:
	@golangci-lint run

# apply formatters
.PHONY: format
format:
	@golangci-lint fmt

# run ci checks: lint and that fmt makes no changes
.PHONY: ci
ci: lint
	@golangci-lint fmt --diff

# run reflex/api
.PHONY: watch-api
watch-api:
	@reflex -sr '\.go$$' go run cmd/twemod-api/main.go

# run trollDespair(static),cage(static) sample
.PHONY: run-despair-cage
run-despair-cage:
	@$(APP) 'TrollDespair,JailTime>over'

# run trollDespair(static),snowTime(animated) sample
.PHONY: run-despair-snow
run-despair-snow:
	@$(APP) 'TrollDespair,SnowTime>over'

# run peepoClap(animated),snowTime(animated) sample
.PHONY: run-peepo-snow
run-peepo-snow:
	@$(APP) 'peepoClap,SnowTime>over'

# run reverseTime(diesfromcringe) sample
.PHONY: run-revt
run-revt:
	@$(APP) 'DIESOFCRINGE>revt'

# run reverseX(diesfromcringe) sample
.PHONY: run-revx
run-revx:
	@$(APP) 'DIESOFCRINGE>revx'

# run reverseY(diesfromcringe) sample
.PHONY: run-revy
run-revy:
	@$(APP) 'DIESOFCRINGE>revy'

# run concat(diesfromcringe, reverseTime(diesofcringe)) sample
.PHONY: run-stackt
run-stackt:
	@$(APP) 'DIESOFCRINGE,DIESOFCRINGE>revt>stackt'

# run stackx(diesfromcringe, reverseTime(diesofcringe)) sample
.PHONY: run-stackx
run-stackx:
	@$(APP) 'DIESOFCRINGE,DIESOFCRINGE>revt>stackx'

# run stacky(diesfromcringe, reverseTime(diesofcringe)) sample
.PHONY: run-stacky
run-stacky:
	@$(APP) 'DIESOFCRINGE,DIESOFCRINGE>revt>stacky'
