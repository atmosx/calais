# Version variables
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
COMMIT ?= $(shell git rev-parse HEAD 2>/dev/null || echo "unknown")
DATE ?= $(shell date -u +"%Y-%m-%dT%H:%M:%SZ")

# LDFLAGS for version injection
LDFLAGS = -ldflags="-X 'main.version=$(VERSION)' -X 'main.commit=$(COMMIT)' -X 'main.date=$(DATE)' -w -s"

# Platform variables
PLATFORMS = linux/amd64 linux/arm64 darwin/amd64 darwin/arm64
DIST_DIR = ./dist

# SemVer regex: vMAJOR.MINOR.PATCH with optional pre-release / build metadata
SEMVER_REGEX = ^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(-([0-9A-Za-z-]+(\.[0-9A-Za-z-]+)*))?(\+([0-9A-Za-z-]+(\.[0-9A-Za-z-]+)*))?$$

help:
	@echo "Please use 'make <target>' where <target> is one of the following:"
	@echo "  test                 to run unit tests."
	@echo "  build                to build the app as a binary."
	@echo "  build-all            to build the app for multiple platforms."
	@echo "  package              to build release archives and checksums in ./dist."
	@echo "  release TAG=vX.Y.Z   to create and validate an annotated SemVer git tag."
	@echo "  clean                to remove build and release artifacts."
	@echo "  run                  to run the app with go."
	@echo "  version              to show version information."

run:
	go run $(LDFLAGS) ./cmd/calais

test:
	go test -v -coverpkg=./... -coverprofile=profile.cov ./...
	go tool cover -func profile.cov
	rm profile.cov

build:
	@mkdir -p ./bin
	CGO_ENABLED=0 go build -mod=readonly $(LDFLAGS) -o ./bin/calais ./cmd/calais

build-all:
	@mkdir -p ./bin
	@for platform in $(PLATFORMS); do \
		GOOS=$$(echo $$platform | cut -d'/' -f1); \
		GOARCH=$$(echo $$platform | cut -d'/' -f2); \
		echo "Building for $$GOOS/$$GOARCH..."; \
		CGO_ENABLED=0 GOOS=$$GOOS GOARCH=$$GOARCH go build -mod=readonly -trimpath $(LDFLAGS) -o ./bin/calais-$$GOOS-$$GOARCH ./cmd/calais; \
		done

package:
	@rm -rf $(DIST_DIR)
	@mkdir -p $(DIST_DIR)
	@for platform in $(PLATFORMS); do \
		GOOS=$$(echo $$platform | cut -d'/' -f1); \
		GOARCH=$$(echo $$platform | cut -d'/' -f2); \
		STAGE=$$(mktemp -d); \
		ARCHIVE="calais_$(VERSION)_$${GOOS}_$${GOARCH}.tar.gz"; \
		echo "Packaging $$ARCHIVE..."; \
		CGO_ENABLED=0 GOOS=$$GOOS GOARCH=$$GOARCH go build -mod=readonly -trimpath $(LDFLAGS) -o "$$STAGE/calais" ./cmd/calais; \
		cp LICENSE README.md "$$STAGE/"; \
		cp -R examples "$$STAGE/examples"; \
		tar -czf "$(DIST_DIR)/$$ARCHIVE" -C "$$STAGE" calais LICENSE README.md examples; \
		rm -rf "$$STAGE"; \
	done
	@cd $(DIST_DIR) && (shasum -a 256 *.tar.gz 2>/dev/null || sha256sum *.tar.gz) > checksums.txt
	@echo "Release artifacts written to $(DIST_DIR):"
	@cat $(DIST_DIR)/checksums.txt

release:
	@if [ -z "$(TAG)" ]; then \
		echo "Error: TAG is required (e.g. make release TAG=v0.1.0)"; \
		exit 1; \
	fi
	@if ! printf '%s\n' "$(TAG)" | grep -Eq '$(SEMVER_REGEX)'; then \
		echo "Error: TAG '$(TAG)' is not a valid semantic version (expected vMAJOR.MINOR.PATCH[-PRERELEASE])"; \
		exit 1; \
	fi
	@if [ -n "$$(git status --porcelain)" ]; then \
		echo "Error: working tree is not clean; commit or stash changes before tagging"; \
		exit 1; \
	fi
	@if git rev-parse "$(TAG)" >/dev/null 2>&1; then \
		echo "Error: tag '$(TAG)' already exists"; \
		exit 1; \
	fi
	git tag -a "$(TAG)" -m "Release $(TAG)"
	@echo "Created tag $(TAG). Push with: git push origin $(TAG)"

clean:
	rm -rf ./bin $(DIST_DIR) profile.cov

version:
	@echo "Version: $(VERSION)"
	@echo "Commit:  $(COMMIT)"
	@echo "Date:    $(DATE)"


.PHONY: help run test build build-all package release clean version
