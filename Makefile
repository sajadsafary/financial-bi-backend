# Change these variables as necessary.
main_package_path = ./cmd/server
binary_name = server.exe

# ==================================================================================== #
# HELPERS
# ==================================================================================== #

## help: print this help message
.PHONY: help
help:
	@echo 'Usage:'
	@sed -n 's/^##//p' ${MAKEFILE_LIST} | column -t -s ':' |  sed -e 's/^/ /'

.PHONY: confirm
confirm:
	@echo -n 'Are you sure? [y/N] ' && read ans && [ $${ans:-N} = y ]

.PHONY: no-dirty
no-dirty:
	@test -z "$(shell git status --porcelain)"

.PHONY: clean
clean:
	@rm -rf internal/query docs ${binary_name} pkg/logic/generated_mocks pkg/store/generated_mocks

# ==================================================================================== #
# QUALITY CONTROL
# ==================================================================================== #

## audit: run quality control checks
.PHONY: audit
audit: test
	go mod verify
	test -z "$(shell gofmt -l .)"
	go vet ./...
	go run honnef.co/go/tools/cmd/staticcheck@latest -checks=all,-ST1000,-U1000 ./...
	go run golang.org/x/vuln/cmd/govulncheck@latest -db=https://nexus.astrasoftware.ir/repository/vuln.go.dev/ ./...

## test: run all tests
.PHONY: test
test: gen
	go test -v -race -buildvcs ./...

## test/cover: run all tests and display coverage
.PHONY: test/cover
test/cover: gen
	go test -v -race -buildvcs -coverprofile=/tmp/coverage.out -coverpkg=silver/pkg/logic/impl,silver/pkg/store/impl ./...
	go tool cover -html=/tmp/coverage.out

## upgradeable: list direct dependencies that have upgrades available
.PHONY: upgradeable
upgradeable:
	@go list -u -f '{{if (and (not (or .Main .Indirect)) .Update)}}{{.Path}}: {{.Version}} -> {{.Update.Version}}{{end}}' -m all


# ==================================================================================== #
# DEVELOPMENT
# ==================================================================================== #

## check dependencies
.PHONY: check-deps
check-deps:
	@which swag >/dev/null || (echo "swag not found, installing..." && go install github.com/swaggo/swag/cmd/swag@latest)
	@which mockgen >/dev/null || (echo "mockgen not found, installing..." && go install go.uber.org/mock/mockgen@latest)

## generate migrations
.PHONY: migration
migration:
	@which atlas >/dev/null || (echo "atlas not found, installing..." && curl -sSf https://atlasgo.sh | sh)
	atlas migrate hash --env gorm
	@read -p "Enter diff name: " NAME && atlas migrate diff --env gorm $$NAME

## gen: generate auto files
.PHONY: download
download: check-deps
	go mod download

## gen: generate auto files
.PHONY: gen
gen: check-deps
	go generate ./...

## tidy: tidy modfiles
.PHONY: tidy
tidy:
	go mod tidy -v

## format: format .go files
.PHONY: fmt
fmt: migration tidy gen
	go fmt ./...
	swag fmt

## build: build the application
.PHONY: build
build: gen
	# Include additional build steps, like TypeScript, SCSS or Tailwind compilation here...
	GOOS=linux go build -o=${binary_name} ${main_package_path}

## run: run the  application
.PHONY: run
run: build
	./${binary_name}

## run/live: run the application with reloading on file changes
.PHONY: run/live
run/live: gen
	go run github.com/cosmtrek/air@v1.43.0 \
		--build.cmd "make build" --build.bin "./${binary_name}" --build.delay "100" \
		--build.exclude_dir "docs,internal/query" \
		--build.include_ext "go, tpl, tmpl, html, css, scss, js, ts, sql, jpeg, jpg, gif, png, bmp, svg, webp, ico" \
        	--misc.clean_on_exit "true"


