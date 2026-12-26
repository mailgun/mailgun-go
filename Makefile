.DEFAULT_GOAL := all

PACKAGE := github.com/mailgun/mailgun-go
GOPATH=$(shell go env GOPATH)
# TODO(vtopc): move into mtypes/internal/...?
TYPES_PATH=./internal/types

GOLANGCI_LINT_VERSION=2.16.0
GOLANGCI_LINT_VERSION_TAG=v$(GOLANGCI_LINT_VERSION)
GOLANGCI_LINT_PATH=./bin
GOLANGCI_LINT=$(GOLANGCI_LINT_PATH)/golangci-lint

OAPI_CODEGEN_VERSION=v2.9.0
OAPI_CODEGEN=$(GOPATH)/bin/oapi-codegen

NILAWAY = $(GOPATH)/bin/nilaway
$(NILAWAY):
	go install go.uber.org/nilaway/cmd/nilaway@latest

.PHONY: all
all: test

.PHONY: test
test:
	go test ./... -race -count=1

.PHONY: test-integration
test-integration:
	source .env && go test -v -tags integration -race -count=1 -run TestIntegration ./...

.PHONY: godoc
godoc:
	mkdir -p /tmp/tmpgoroot/doc
	-rm -rf /tmp/tmpgopath/src/${PACKAGE}
	mkdir -p /tmp/tmpgopath/src/${PACKAGE}
	tar -c --exclude='.git' --exclude='tmp' . | tar -x -C /tmp/tmpgopath/src/${PACKAGE}
	echo -e "open http://localhost:6060/pkg/${PACKAGE}\n"
	GOROOT=/tmp/tmpgoroot/ GOPATH=/tmp/tmpgopath/ godoc -http=localhost:6060

# TODO(vtopc): fix mocks and enable nilaway for them too?
.PHONY: nilaway
nilaway: $(NILAWAY)
	$(NILAWAY) -include-pkgs="$(PACKAGE)" -test=false -exclude-errors-in-files=mocks/ ./...

# linter:
.PHONY: lint
lint:
	@command -v $(GOLANGCI_LINT) >/dev/null 2>&1 || curl -sSfL https://golangci-lint.run/install.sh | sh -s -- -b $(GOLANGCI_LINT_PATH) $(GOLANGCI_LINT_VERSION_TAG)
	@installed_version=$$($(GOLANGCI_LINT) version 2>/dev/null | sed -n 's/.*version \([0-9][0-9.]*\).*/\1/p'); \
	if [ "$$installed_version" != "$(GOLANGCI_LINT_VERSION)" ]; then \
		curl -sSfL https://golangci-lint.run/install.sh | sh -s -- -b $(GOLANGCI_LINT_PATH) $(GOLANGCI_LINT_VERSION_TAG); \
	fi
	$(GOLANGCI_LINT) run

## Downloads OpenAPI 3.1 spec files and generate models
.PHONY: get-and-gen-models
get-and-gen-models: get-openapi gen-models

.PHONY: get-openapi
get-openapi:
	# https://documentation.mailgun.com/docs/mailgun/api-reference/send/mailgun
	curl -o $(TYPES_PATH)/mailgun/mailgun.yaml https://documentation.mailgun.com/_spec/docs/mailgun/api-reference/send/mailgun.yaml?download
	# https://documentation.mailgun.com/docs/inboxready/api-reference/optimize/inboxready
	curl -o $(TYPES_PATH)/inboxready/inboxready.yaml https://documentation.mailgun.com/_spec/docs/inboxready/api-reference/optimize/inboxready.yaml?download

$(OAPI_CODEGEN):
	go install github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@$(OAPI_CODEGEN_VERSION)

# TODO(v6): switch to https://github.com/doordash-oss/oapi-codegen-dd instead?
#
# ValidateEmailResponse is described here better, than in the OpenAPI documentation, so we are not generating it.
# TODO(v6?): call gen-mailgun-models
.PHONY: gen-models
gen-models: gen-inboxready-models

## Generate Mailgun Send models
.PHONY: gen-mailgun-models
gen-mailgun-models: $(OAPI_CODEGEN)
	$(OAPI_CODEGEN) -config $(TYPES_PATH)/mailgun/codegen_cfg.yaml $(TYPES_PATH)/mailgun/mailgun.yaml

## Generate Mailgun Optimize models
.PHONY: gen-inboxready-models
gen-inboxready-models: $(OAPI_CODEGEN)
	$(OAPI_CODEGEN) -config $(TYPES_PATH)/inboxready/codegen_cfg.yaml $(TYPES_PATH)/inboxready/inboxready.yaml
