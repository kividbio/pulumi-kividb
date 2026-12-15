# Build the KiviDB Pulumi provider and its SDKs.
#
# Simplified from github.com/pulumi/pulumi-tf-provider-boilerplate (no mise,
# no ci-mgmt). Every recipe is a plain go/pulumi/node/python/dotnet command,
# so the same steps can be run by hand on any OS.

PACK            := kividb
PROJECT         := github.com/kividbio/pulumi-$(PACK)
PROVIDER        := pulumi-resource-$(PACK)
CODEGEN         := pulumi-tfgen-$(PACK)
VERSION_PATH    := provider/pkg/version.Version
WORKING_DIR     := $(shell pwd)
SCHEMA          := provider/cmd/$(PROVIDER)/schema.json

# Override with `make PROVIDER_VERSION=0.1.0 ...` (no leading "v").
PROVIDER_VERSION ?= 0.1.0-alpha.0+dev
LDFLAGS := -s -w -X $(PROJECT)/$(VERSION_PATH)=$(PROVIDER_VERSION)

# PULUMI_CONVERT=1 converts the upstream HCL examples with `pulumi convert`
# (needs the terraform converter plugin); 0 uses the bridge's built-in one.
PULUMI_CONVERT ?= 0
# Doc examples that use other providers' resources (aws, local, terraform) are
# converted with those plugins' mappings. Letting the converter download them
# mid-run made the output differ from run to run, so install these exact
# versions first (make converter_plugins) and never download during generation.
GEN_ENVS := PULUMI_CONVERT=$(PULUMI_CONVERT) PULUMI_MISSING_DOCS_ERROR=false \
	PULUMI_DISABLE_AUTOMATIC_PLUGIN_ACQUISITION=true

# SDKs are generated from the committed schema with `pulumi package gen-sdk`
# (the path the upstream boilerplate is migrating to). The bridge's own
# `pulumi-tfgen-kividb <lang>` emitter fails on Windows when writing into
# subdirectories, so it is not used here.
GEN_SDK := pulumi package gen-sdk $(SCHEMA) -o sdk --language

.PHONY: all converter_plugins tfgen schema provider generate_sdks build_sdks \
	generate_nodejs generate_python generate_go generate_dotnet \
	build_nodejs build_python build_go build_dotnet test_provider clean

all: schema provider generate_sdks build_sdks

bin/$(CODEGEN):
	cd provider && go build -o $(WORKING_DIR)/bin/$(CODEGEN) -ldflags "$(LDFLAGS)" ./cmd/$(CODEGEN)

converter_plugins:
	pulumi plugin install resource aws 7.58.0
	pulumi plugin install resource local 0.1.6
	pulumi plugin install resource terraform 6.2.0

tfgen: schema
schema: bin/$(CODEGEN) converter_plugins
	$(GEN_ENVS) ./bin/$(CODEGEN) schema --out provider/cmd/$(PROVIDER)

provider:
	cd provider && CGO_ENABLED=0 go build -o $(WORKING_DIR)/bin/$(PROVIDER) -ldflags "$(LDFLAGS)" ./cmd/$(PROVIDER)

generate_sdks: generate_nodejs generate_python generate_go generate_dotnet
build_sdks: build_nodejs build_python build_go build_dotnet

generate_nodejs:
	$(GEN_SDK) nodejs
	printf "module fake_nodejs_module // Exclude this directory from Go tools\n\ngo 1.17\n" > sdk/nodejs/go.mod
generate_python:
	$(GEN_SDK) python
	printf "module fake_python_module // Exclude this directory from Go tools\n\ngo 1.17\n" > sdk/python/go.mod
	cp README.md sdk/python/
generate_go:
	$(GEN_SDK) go
generate_dotnet:
	$(GEN_SDK) dotnet
	printf "module fake_dotnet_module // Exclude this directory from Go tools\n\ngo 1.17\n" > sdk/dotnet/go.mod

# Versions are stamped into copies under bin/, never into the committed SDKs.
build_nodejs:
	cd sdk/nodejs && npm install --no-audit --no-fund && npx tsc && \
		cp ../../README.md ../../LICENSE ./bin/ && \
		sed -e 's/[$$]{VERSION}/$(PROVIDER_VERSION)/' package.json > ./bin/package.json
build_python:
	cd sdk/python && mkdir -p bin && \
		cp -R README.md pulumi_kividb ./bin/ && \
		sed -e 's/^  version = "0.0.0"/  version = "$(PROVIDER_VERSION)"/' pyproject.toml > ./bin/pyproject.toml && \
		cd bin && python -m pip install --quiet build==1.2.1 && python -m build .
build_go:
	cd sdk && go build ./go/...
build_dotnet:
	cd sdk/dotnet && echo "$(PROVIDER_VERSION)" > version.txt && \
		dotnet build -p:Version=$(PROVIDER_VERSION)

test_provider:
	cd provider && go test -v -short ./...

clean:
	rm -rf bin sdk/nodejs/bin sdk/nodejs/node_modules sdk/python/bin sdk/dotnet/bin sdk/dotnet/obj
