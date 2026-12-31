# Morse trainer build and local CI.

BINARY  := morse
MODULE  := $(shell go list -m)
# VERSION is the tag at HEAD of a clean tree. Elsewhere it stays empty and
# Go's stamp from the repository names the build: a pseudo-version, which
# sorts after the last tag where the update check compares them.
VERSION ?= $(shell git diff --quiet HEAD 2>/dev/null && git describe --tags --exact-match 2>/dev/null)
LDFLAGS := -s -w $(if $(VERSION),-X main.version=$(VERSION))

GOTEST_VERSION        := v0.0.7
GOLANGCI_LINT_VERSION := v2.16.0
GOVULNCHECK_VERSION   := v1.11.0
GORELEASER_VERSION    := v2.20.6
GO_LICENSES_VERSION   := v2.0.1
GO_WINRES_VERSION     := v0.3.3
ICNS_VERSION          := v2.2.7

GOTEST      := go run github.com/rakyll/gotest@$(GOTEST_VERSION)
GOVULNCHECK := go run golang.org/x/vuln/cmd/govulncheck@$(GOVULNCHECK_VERSION)
GORELEASER  := go run github.com/goreleaser/goreleaser/v2@$(GORELEASER_VERSION)

# .golangci.yml chooses the linters and their settings.
GOLANGCI_LINT_FLAGS := run --verbose --color always --timeout=5m

# The name carries the Go version, so a Go upgrade rebuilds the linter:
# golangci-lint refuses a module whose go line names a newer Go language
# version than the Go that built it.
GOLANGCI_LINT := bin/golangci-lint-$(GOLANGCI_LINT_VERSION)-$(shell go env GOVERSION)

# lint runs once for each GOOS the release builds. Each goos list in
# .goreleaser.yaml must sit on one line, as in [linux, darwin]: sed finds no
# other form, and lint stops when it finds no list.
LINT_GOOS := $(sort $(shell sed -n 's/^[ -]*goos: *\[\([^]]*\)].*/\1/p' .goreleaser.yaml | tr -d ','))

# go-licenses reads GOOS and GOARCH to pick the dependency graph.
GO_LICENSES := bin/go-licenses-$(GO_LICENSES_VERSION)

# GoReleaser's build pre-hook sets these for each target.
LICENSE_OS   ?= $(shell go env GOOS)
LICENSE_ARCH ?= $(shell go env GOARCH)

# GoReleaser's build post-hook sets these for each binary.
STATIC_OS ?= $(shell go env GOOS)

# The image holds VHS and the terminal, browser and encoder it runs.
VHS_IMAGE := ghcr.io/charmbracelet/vhs@sha256:fa3ee7d3a83ff04336b62cb9071ba81ad6a8ef3f55942d15b3d3cc40252b961c

SHELLCHECK_IMAGE := koalaman/shellcheck@sha256:c9a9cafadb136460fb5a362f6d111427486be1762adb3493d80a56a53c1cc00f

# coverage-report reads PROFILE, or what test-coverage writes when PROFILE is
# empty.
COVERAGE_PROFILE := coverage/project.coverprofile
REPORT_PROFILE    = $(or $(PROFILE),$(COVERAGE_PROFILE))

# go-install-tool installs the package at a version, $(1), as the target,
# built for the host. lint and licenses run their tools with GOOS set to the
# platform they check, and go run would build the tool itself for that
# platform. The install goes through a temporary directory whose binary it
# renames into place: GoReleaser runs the license hooks of its targets in
# parallel, and a rename never leaves a half-written tool.
define go-install-tool
@mkdir -p bin
@set -e; tmp=$$(mktemp -d bin/install.XXXXXX); \
echo "install: $(1)"; \
GOOS= GOARCH= GOBIN=$(CURDIR)/$$tmp go install $(1); \
mv $$tmp/* $@; \
rmdir $$tmp
endef

.DEFAULT_GOAL := help

##@ Help

## help: show available targets and variables
.PHONY: help
help:
	@awk ' \
		/^##@/ { \
			printf "\n\033[1m%s\033[0m\n", substr($$0, 5) \
		} \
		/^## [a-z][a-z0-9_-]*:/ { \
			colon = index($$0, ":"); \
			target = substr($$0, 4, colon - 4); \
			desc = substr($$0, colon + 2); \
			printf "  \033[36m%-30s\033[0m %s\n", target, desc \
		} \
	' $(MAKEFILE_LIST)
	@echo ""
	@echo "Variables:"
	@echo "  VERSION=<string>     version linked into install builds (default: the tag at HEAD of a clean tree)"
	@echo "  LICENSE_OS=<goos>    operating system whose license files licenses writes (default: the host's)"
	@echo "  LICENSE_ARCH=<arch>  architecture whose license files licenses writes (default: the host's)"
	@echo "  STATIC_PATH=<path>   binary static-check checks"
	@echo "  STATIC_OS=<goos>     operating system the binary was built for (default: the host's)"
	@echo "  SETUP_EXE=<path>     Windows binary that setup packs, with SETUP_ARCH, SETUP_VERSION and SETUP_NUMBER"
	@echo "  PROFILE=<path>       coverage profile for coverage-report (default: $(COVERAGE_PROFILE))"
	@echo ""

##@ CI

## ci: run verify, release-check and dist
.PHONY: ci
ci: verify release-check dist

## verify: run fmt-check, test, lint, vuln and deps-check
.PHONY: verify
verify: fmt-check test lint vuln deps-check

## deps-check: fail if the Linux dependency graph contains purego, which needs the dynamic loader
.PHONY: deps-check
deps-check:
	@deps=$$(CGO_ENABLED=0 GOOS=linux go list -deps ./...) || exit 1; \
	if printf '%s\n' "$$deps" | grep -q '^github.com/ebitengine/purego'; then \
		echo "deps-check: the Linux dependency graph contains purego, which needs the dynamic loader"; \
		exit 1; \
	fi

##@ Formatting

## fmt-check: fail if gofmt would change any Go file
.PHONY: fmt-check
fmt-check:
	@diff=$$(gofmt -d .); \
	if [ -n "$$diff" ]; then \
		printf '%s\n' "$$diff"; \
		echo "fmt-check: run make fmt"; \
		exit 1; \
	fi

## fmt: format every Go file with gofmt
.PHONY: fmt
fmt:
	gofmt -w .

##@ Testing

## test: run all tests with the race detector, which needs a C compiler
.PHONY: test
test:
	@CGO_ENABLED=1 GOTEST_SKIPNOTESTS=true $(GOTEST) -race -v ./...

##@ Linting

## lint: run golangci-lint once for each GOOS in .goreleaser.yaml, and lint-shell
.PHONY: lint
lint: $(GOLANGCI_LINT) lint-shell
	$(if $(LINT_GOOS),,$(error lint: .goreleaser.yaml has no goos list))
	@set -e; for os in $(LINT_GOOS); do \
		echo "lint: GOOS=$$os"; \
		GOOS=$$os $(GOLANGCI_LINT) $(GOLANGCI_LINT_FLAGS) ./...; \
	done

## lint-shell: run ShellCheck on the install script and the installer tests; needs Docker
.PHONY: lint-shell
lint-shell:
	docker run --rm -v "$(CURDIR)/packaging:/mnt:ro" $(SHELLCHECK_IMAGE) --severity warning install.sh $(patsubst packaging/%,%,$(wildcard packaging/test/*.sh))

$(GOLANGCI_LINT):
	$(call go-install-tool,github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION))

##@ Building

## build: build all packages for the host platform
.PHONY: build
build:
	go build ./...

## dist: build the release binaries and their license files as a snapshot into dist/, running static-check on each binary
.PHONY: dist
dist:
	$(GORELEASER) build --snapshot --clean

##@ Release

# The Linux packages take each license file's time from the disk, so licenses
# sets the commit's.

## licenses: copy the license files of the modules linked into one platform's binary, Go's, and the word list's notice to dist/licenses/OS_ARCH
.PHONY: licenses
licenses: $(GO_LICENSES)
	@set -e; dir=dist/licenses/$(LICENSE_OS)_$(LICENSE_ARCH); \
	echo "licenses: $$dir"; \
	rm -rf $$dir; \
	CGO_ENABLED=0 GOOS=$(LICENSE_OS) GOARCH=$(LICENSE_ARCH) $(GO_LICENSES) save ./cmd/$(BINARY) --ignore $(MODULE) --save_path $$dir; \
	mkdir -p $$dir/go $$dir/words; \
	cp "$$(go env GOROOT)/LICENSE" $$dir/go/LICENSE; \
	cp internal/content/NOTICE $$dir/words/NOTICE; \
	find $$dir -exec env TZ=UTC touch -t "$$(TZ=UTC git log -1 --date=format-local:%Y%m%d%H%M.%S --format=%cd)" {} +

$(GO_LICENSES):
	$(call go-install-tool,github.com/google/go-licenses/v2@$(GO_LICENSES_VERSION))

## static-check: fail unless the binary at STATIC_PATH records CGO_ENABLED=0 and, built for Linux, is statically linked
.PHONY: static-check
static-check:
	$(if $(STATIC_PATH),,$(error static-check: set STATIC_PATH to a binary))
	@if ! go version -m "$(STATIC_PATH)" | grep -qx '[[:space:]]*build[[:space:]]*CGO_ENABLED=0'; then \
		echo "static-check: $(STATIC_PATH): the build info records no CGO_ENABLED=0"; \
		exit 1; \
	fi
	@if [ "$(STATIC_OS)" = linux ]; then \
		if ! command -v file >/dev/null; then \
			echo "static-check: needs file, which is not installed"; \
			exit 1; \
		fi; \
		desc=$$(file -b "$(STATIC_PATH)") || exit 1; \
		case "$$desc" in \
		*"statically linked"*) ;; \
		*) echo "static-check: $(STATIC_PATH): $$desc"; exit 1 ;; \
		esac; \
	fi
	@echo "static-check: $(STATIC_PATH): ok"

## setup: build the Windows setup program for the binary at SETUP_EXE; needs NSIS
.PHONY: setup
setup:
	$(if $(SETUP_EXE),,$(error setup: set SETUP_EXE to a Windows binary))
	@if ! command -v makensis >/dev/null; then \
		echo "setup: needs makensis, from the package nsis"; \
		exit 1; \
	fi
	@mkdir -p dist/setup
	makensis -V2 -NOCD -DOUT="$(CURDIR)/dist/setup/morse_setup_$(SETUP_ARCH).exe" -DEXE="$(SETUP_EXE)" -DARCH=$(SETUP_ARCH) \
		-DICON=$(WINDOWS_ICON) -DLICENSE=LICENSE -DLICENSES=dist/licenses/windows_$(SETUP_ARCH) \
		-DVERSION=$(SETUP_VERSION) -DVERSION4=$(SETUP_NUMBER) packaging/windows/morse.nsi

## release-check: validate .goreleaser.yaml
.PHONY: release-check
release-check:
	$(GORELEASER) check

## release-snapshot: build the release archives for HEAD into dist/ without publishing
.PHONY: release-snapshot
release-snapshot:
	$(GORELEASER) release --snapshot --clean

## release: publish a GitHub release for the tag at HEAD; the release workflow runs this
.PHONY: release
release:
	$(GORELEASER) release --clean

##@ Installers

# Installing one release over another takes two. GoReleaser names a snapshot
# after the next patch version, so the old one is v0.0.2.
INSTALLER_FILES = packaging/install.sh dist/checksums.txt dist/*.tar.gz dist/*.deb dist/*.rpm dist/*.pkg.tar.zst dist/setup/*.exe

## installers: build two versions of what learners install, into installers/old and installers/new
.PHONY: installers
installers:
	@mkdir -p installers/old installers/new
	GORELEASER_CURRENT_TAG=v0.0.1 $(MAKE) release-snapshot
	cp $(INSTALLER_FILES) installers/old
	$(MAKE) release-snapshot
	cp $(INSTALLER_FILES) installers/new

## test-installers: test in containers what installers built; needs Docker
.PHONY: test-installers
test-installers:
	sh packaging/test/containers.sh installers/old installers/new

## reproducible: fail unless building the release twice gives the same files
.PHONY: reproducible
reproducible:
	$(MAKE) release-snapshot
	@mkdir -p installers
	cp dist/checksums.txt installers/checksums.txt
	$(MAKE) release-snapshot
	diff installers/checksums.txt dist/checksums.txt

##@ Vulnerability

## vuln: run govulncheck
.PHONY: vuln
vuln:
	@$(GOVULNCHECK) -show verbose,color ./...

##@ Module management

## upgrade: upgrade dependencies, test dependencies included, to their latest versions
.PHONY: upgrade
upgrade:
	go get -u -t ./...
	go mod tidy

## tidy: run go mod tidy
.PHONY: tidy
tidy:
	go mod tidy

##@ Installation

# go install writes to GOBIN, or to bin under the first GOPATH entry when
# GOBIN is unset.
INSTALL_DIR = $(or $(shell go env GOBIN),$(firstword $(subst :, ,$(shell go env GOPATH)))/bin)

## install: install morse to GOBIN, or GOPATH/bin when GOBIN is unset
.PHONY: install
install:
	CGO_ENABLED=0 go install -trimpath -ldflags '$(LDFLAGS)' ./cmd/$(BINARY)

## uninstall: remove morse from where install put it
.PHONY: uninstall
uninstall:
	rm -f $(INSTALL_DIR)/$(BINARY)

##@ Coverage

## test-coverage: run all tests with a coverage profile in coverage/
.PHONY: test-coverage
test-coverage:
	@mkdir -p $(dir $(COVERAGE_PROFILE))
	go test -covermode=atomic -coverprofile=$(COVERAGE_PROFILE) $$(go list ./... | grep -v '/internal/testutil$$')

## coverage-report: print per-package coverage from the most recent profile
.PHONY: coverage-report
coverage-report:
	@PROFILE="$(REPORT_PROFILE)"; \
	if [ ! -f "$$PROFILE" ]; then \
		echo "No coverage profile found at $$PROFILE"; \
		echo "Run 'make test-coverage' first, or set PROFILE= to point at an existing .coverprofile"; \
		exit 1; \
	fi; \
	awk -v module="$(MODULE)/" ' \
		NR == 1 { next } \
		{ \
			block = $$1; stmts = $$2 + 0; count = $$3 + 0; \
			if (!(block in seen)) { \
				seen[block] = 1; \
				file = block; \
				sub(/:.*$$/, "", file); \
				sub(/\/[^\/]+\.go$$/, "", file); \
				if (index(file, module) == 1) file = substr(file, length(module) + 1); \
				pkg[block] = file; \
				blkstmts[block] = stmts \
			} \
			if (count > 0) hit[block] = 1 \
		} \
		END { \
			for (b in blkstmts) { p = pkg[b]; total[p] += blkstmts[b]; if (b in hit) covered[p] += blkstmts[b] } \
			for (p in total) if (total[p] > 0) printf "%.1f %s\n", 100 * covered[p] / total[p], p \
		} \
	' "$$PROFILE" | sort -rn | awk ' \
		BEGIN { printf "\n%-38s  %5s  %s\n", "package", "cover", "bar"; \
		        printf "%-38s  %5s  %s\n", "-------", "-----", "---" } \
		{ \
			pct = $$1; pkg = $$2; \
			filled = int(pct / 5); empty = 20 - filled; \
			bar = ""; for (i=0; i<filled; i++) bar = bar "█"; \
			for (i=0; i<empty; i++) bar = bar "░"; \
			printf "%-38s  %4.1f%%  %s\n", pkg, pct, bar \
		} \
	'
	@echo ""
	@go tool cover -func="$(REPORT_PROFILE)" | grep '^total:'

##@ Documentation

## demo: record the README's GIFs from docs/demo/*.tape; needs Docker and a PulseAudio socket, and plays sound
.PHONY: demo
demo: $(patsubst docs/demo/%.tape,demo-%,$(wildcard docs/demo/*.tape))

# Each tape runs in a directory of its own, on a database of its own. The
# container has no network, and reaches the sound server through its socket.
demo-%: docs/demo/%.tape
	@set -e; tmp=$$(mktemp -d); trap 'rm -rf "$$tmp"' EXIT; \
	CGO_ENABLED=0 GOOS=linux go build -o "$$tmp/morse" ./cmd/morse; \
	go run ./docs/demo "$$tmp/demo.db"; \
	cp $< "$$tmp"; \
	docker run --rm --network none --user "$$(id -u):$$(id -g)" \
		-e HOME=/tmp -e PULSE_SERVER=unix:/tmp/pulse.sock \
		-v "$${XDG_RUNTIME_DIR:?}/pulse/native:/tmp/pulse.sock" \
		-v "$$tmp:/vhs" $(VHS_IMAGE) $*.tape; \
	cp "$$tmp/$*.gif" docs/$*.gif

ICON         := packaging/icon/morse.svg
ICON_NAME    := io.github.sss7526.morse
LINUX_ICONS  := packaging/desktop/linux/icons/hicolor
MACOS_ICON   := packaging/desktop/darwin/Morse.app/Contents/Resources/morse.icns
WINDOWS_ICON := packaging/icon/morse.ico

## icons: draw each system's icon files from packaging/icon/morse.svg; needs Inkscape and ImageMagick
.PHONY: icons
icons:
	@mkdir -p dist/icons $(LINUX_ICONS)/48x48/apps $(LINUX_ICONS)/256x256/apps $(LINUX_ICONS)/scalable/apps $(dir $(MACOS_ICON))
	@set -e; for size in 16 24 32 48 64 128 256 1024; do \
		inkscape $(ICON) -w $$size -h $$size -o dist/icons/$$size.png; \
	done
	cp dist/icons/48.png $(LINUX_ICONS)/48x48/apps/$(ICON_NAME).png
	cp dist/icons/256.png $(LINUX_ICONS)/256x256/apps/$(ICON_NAME).png
	cp $(ICON) $(LINUX_ICONS)/scalable/apps/$(ICON_NAME).svg
	convert $(foreach size,16 24 32 48 64 128 256,dist/icons/$(size).png) $(WINDOWS_ICON)
	go run github.com/jackmordaunt/icns/v2/cmd/icnsify@$(ICNS_VERSION) -i dist/icons/1024.png -o $(MACOS_ICON)
	go run github.com/tc-hib/go-winres@$(GO_WINRES_VERSION) simply --arch amd64,arm64 --manifest none --icon $(WINDOWS_ICON) --out cmd/morse/rsrc

##@ Cleanup

## clean: remove dist/, bin/ and coverage profiles
.PHONY: clean
clean:
	rm -rf dist bin
	rm -f coverage/*.coverprofile
