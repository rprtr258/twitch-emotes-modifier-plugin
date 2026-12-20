APP := go run .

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

# run reflex/api
.PHONY: watch-api
watch-api:
	@reflex -sr '\.go$$' go run . api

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

DEV_DIR ?= $(or $(XDG_CACHE_HOME),$(HOME)/.cache)/twemod

# build the static WebAssembly preview for GitHub Pages
.PHONY: site
site:
	@mkdir -p _site
	GOOS=js GOARCH=wasm go build -trimpath -ldflags="-s -w" -o _site/twemod.wasm ./cmd/wasm
	@install -m 644 "$$(go env GOROOT)/lib/wasm/wasm_exec.js" ffz/index.html ffz/preview.js ffz/worker.js _site/

# serve the local FFZ add-on and renderer over HTTPS
.PHONY: dev
dev: site
	@mkdir -p "$(DEV_DIR)"
	@if ! test -s "$(DEV_DIR)/localhost.key" || ! openssl x509 -checkend 86400 -noout -in "$(DEV_DIR)/localhost.crt" >/dev/null 2>&1; then \
		openssl req -x509 -newkey ec -pkeyopt ec_paramgen_curve:prime256v1 -nodes -days 90 \
			-subj "/CN=localhost" -addext "subjectAltName=DNS:localhost" \
			-keyout "$(DEV_DIR)/localhost.key" -out "$(DEV_DIR)/localhost.crt"; \
	fi
	@go run ./cmd/ffz "$(DEV_DIR)/localhost.crt" "$(DEV_DIR)/localhost.key"
