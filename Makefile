# ==================================================
# Constants
# ==================================================

# Meta
SHELL := /bin/bash
MAINTAINER := https://github.com/pouriyajamshidi
DESCRIPTION := Ping TCP ports using tcping. Inspired by Linux's ping utility. Written in Go

# Read from the version package, which is the one place the version is
# written down. Only the Linux packages and the build messages need it here,
# the binary picks it up from the package itself.
VERSION_FILE := internal/version/version.go
VERSION := $(shell sed -n 's/^var Current = "\(.*\)"/\1/p' $(VERSION_FILE))

GO_LDFLAGS := -ldflags "-s -w"
GO_MAIN_PATH := ./cmd/tcping

# tcping has no cgo code, and it resolves names with Go's own resolver
# rather than the one in libc, so a cgo build buys nothing and only ties the
# binary to the glibc it was built against. Every build is static, including
# the local one, so what you test is what gets released.
export CGO_ENABLED := 0

# The pinned versions below are watched by the pinned-versions workflow,
# which opens a pull request when a newer release is out. Dependabot does
# not read a Makefile, so it cannot bump them itself.

# Linters. Pinned so a local run and a CI run report the same thing.
# Bumping revive is what pulls in newly added revive rules, see revive.toml.
REVIVE_VERSION := v1.18.0
STATICCHECK_VERSION := 2026.2.2

# Builds the Linux packages from nfpm.yaml. Pinned for the same reason.
NFPM_VERSION := v2.49.2

# The Nix targets run "nix" directly. On a machine that does not have Nix
# installed, "make nix CONTAINER=1" and "make nix-update CONTAINER=1" run the
# very same commands inside the image below. The named volume keeps the Nix
# store between runs, so only the first build pays for the downloads.
NIX_IMAGE := nixos/nix:2.36.1
NIX_STORE_VOLUME := tcping-nix-store

ifdef CONTAINER
# The sh -c is only there to write a git config first: Nix reads the repository
# through git, which refuses a tree owned by another user. Everything after
# $(NIX) lands in "$$@" and is passed on to nix.
NIX := docker run --rm \
	-v "$(CURDIR)":/src -w /src \
	-v $(NIX_STORE_VOLUME):/nix \
	$(NIX_IMAGE) \
	sh -c 'printf "[safe]\n\tdirectory = *\n" > /root/.gitconfig; \
		exec nix --extra-experimental-features "nix-command flakes" "$$@"' nix
else
NIX := nix
endif

# IO directories
BUILD_DIR := build
RELEASE_DIR := release
TAPES_DIR := docs/Images/tapes
GIFS_DIR := docs/Images/gifs
COMPLETIONS_DIR := internal/completions

# Installed by the Linux packages. The archives do not carry them, since
# "tcping --completions <shell>" prints the same scripts.
UNIX_COMPLETIONS := \
	$(COMPLETIONS_DIR)/tcping.bash \
	$(COMPLETIONS_DIR)/_tcping \
	$(COMPLETIONS_DIR)/tcping.fish

# File lists
# One list per platform so a single platform can be built on its own,
# for example "make windows" instead of the full "make release".
FREEBSD_ARTIFACTS := \
	$(RELEASE_DIR)/tcping-freebsd-amd64.tar.gz \
	$(RELEASE_DIR)/tcping-freebsd-arm64.tar.gz
LINUX_ARTIFACTS := \
	$(RELEASE_DIR)/tcping-linux-amd64.tar.gz \
	$(RELEASE_DIR)/tcping-linux-arm64.tar.gz \
	$(RELEASE_DIR)/tcping-amd64.deb \
	$(RELEASE_DIR)/tcping-arm64.deb \
	$(RELEASE_DIR)/tcping-amd64.rpm \
	$(RELEASE_DIR)/tcping-arm64.rpm \
	$(RELEASE_DIR)/tcping-amd64.apk \
	$(RELEASE_DIR)/tcping-arm64.apk \
	$(RELEASE_DIR)/tcping-amd64.pkg.tar.zst \
	$(RELEASE_DIR)/tcping-arm64.pkg.tar.zst
DARWIN_ARTIFACTS := \
	$(RELEASE_DIR)/tcping-darwin-amd64.tar.gz \
	$(RELEASE_DIR)/tcping-darwin-arm64.tar.gz
WINDOWS_ARTIFACTS := \
	$(RELEASE_DIR)/tcping-windows-amd64.zip \
	$(RELEASE_DIR)/tcping-windows-arm64.zip

RELEASE_ARTIFACTS := \
	$(FREEBSD_ARTIFACTS) \
	$(LINUX_ARTIFACTS) \
	$(DARWIN_ARTIFACTS) \
	$(WINDOWS_ARTIFACTS)
GIF_ARTIFACTS := \
	$(GIFS_DIR)/tcping.gif \
	$(GIFS_DIR)/tcping_timestamp.gif \
	$(GIFS_DIR)/tcping_resolve.gif \
	$(GIFS_DIR)/tcping_json_pretty.gif \
	$(GIFS_DIR)/tcping_json_stream.gif \
	$(GIFS_DIR)/tcping_plain.gif \
	$(GIFS_DIR)/tcping_failures_only.gif \
	$(GIFS_DIR)/tcping_dns_timing.gif \
	$(GIFS_DIR)/tcping_interface.gif \
	$(GIFS_DIR)/tcping_http.gif \
	$(GIFS_DIR)/tcping_http_verbose.gif \
	$(GIFS_DIR)/tcping_skip_tls.gif \
	$(GIFS_DIR)/tcping_proxy.gif \
	$(GIFS_DIR)/tcping_udp.gif

# Conditionals
ifeq ($(OS),Windows_NT)
BIN_NAME := tcping.exe
else
BIN_NAME := tcping
endif

# ==================================================
# Phony targets
# ==================================================

.PHONY: all build release freebsd linux darwin windows check check-format check-fix clean update format fix vet lint staticcheck test container nix nix-update gifs

all: build

# Build for current platform
build: $(BUILD_DIR)/$(BIN_NAME)

# Build all release artifacts
release: $(RELEASE_ARTIFACTS)
	@echo "[+] Checksums for the release page"
	@echo
	@sha256sum $(RELEASE_ARTIFACTS) | awk '{sub(".*/", "", $$2); print $$2 ": " $$1}'

# Build the release artifacts of a single platform
freebsd: $(FREEBSD_ARTIFACTS)
	@echo "[+] Checksums for the release page"
	@echo
	@sha256sum $(FREEBSD_ARTIFACTS) | awk '{sub(".*/", "", $$2); print $$2 ": " $$1}'

linux: $(LINUX_ARTIFACTS)
	@echo "[+] Checksums for the release page"
	@echo
	@sha256sum $(LINUX_ARTIFACTS) | awk '{sub(".*/", "", $$2); print $$2 ": " $$1}'

darwin: $(DARWIN_ARTIFACTS)
	@echo "[+] Checksums for the release page"
	@echo
	@sha256sum $(DARWIN_ARTIFACTS) | awk '{sub(".*/", "", $$2); print $$2 ": " $$1}'

windows: $(WINDOWS_ARTIFACTS)
	@echo "[+] Checksums for the release page"
	@echo
	@sha256sum $(WINDOWS_ARTIFACTS) | awk '{sub(".*/", "", $$2); print $$2 ": " $$1}'

# The one gate to run before pushing. The CI workflows run the same steps,
# so a clean "make check" means a green pull request.
#
# Nothing here rewrites your files. When check-format or check-fix complains,
# "make format" and "make fix" are what apply the changes it asked for.
check: check-format check-fix vet lint staticcheck test

# Remove all build artifacts
clean:
	rm -rf $(BUILD_DIR)/ $(RELEASE_DIR)/

update:
	@echo "[+] Updating Go dependencies"
	@go get -u -v ./...
	@go mod tidy
	@echo "[+] Done"

format:
	@echo "[+] Formatting files"
	@gofmt -l -w .

# The Go fixes, vet and the linters run a second time as if on Windows.
# Otherwise Go skips the _windows.go files and nothing in them is checked.
fix:
	@echo "[+] Applying Go fixes"
	@go fix ./...
	@echo "[+] Applying Go fixes for Windows"
	@GOOS=windows go fix ./...

# The two report-only halves of the above, which is what the gate runs so a
# check never edits your files behind your back.
check-format:
	@echo "[+] Checking formatting"
	@files=$$(gofmt -l .); \
	if [ -n "$$files" ]; then \
		echo "[-] These files need formatting, run 'make format':"; \
		echo "$$files"; \
		exit 1; \
	fi

check-fix:
	@echo "[+] Checking for outdated constructs"
	@go fix -diff ./... || \
		(echo "[-] Outdated constructs found, run 'make fix'"; exit 1)
	@echo "[+] Checking for outdated constructs for Windows"
	@GOOS=windows go fix -diff ./... || \
		(echo "[-] Outdated constructs found, run 'make fix'"; exit 1)

vet:
	@echo "[+] Running Go vet"
	@go vet ./...
	@echo "[+] Running Go vet for Windows"
	@GOOS=windows go vet ./...

lint:
	@echo "[+] Running Revive"
	@go run github.com/mgechev/revive@$(REVIVE_VERSION) -config revive.toml -set_exit_status ./...
	@echo "[+] Running Revive for Windows"
	@go run -exec "env GOOS=windows" github.com/mgechev/revive@$(REVIVE_VERSION) -config revive.toml -set_exit_status ./...

# "all" turns on the stylecheck and quickfix checks that are off by default.
staticcheck:
	@echo "[+] Running Staticcheck"
	@go run honnef.co/go/tools/cmd/staticcheck@$(STATICCHECK_VERSION) -checks=all ./...
	@echo "[+] Running Staticcheck for Windows"
	@go run -exec "env GOOS=windows" honnef.co/go/tools/cmd/staticcheck@$(STATICCHECK_VERSION) -checks=all ./...

# The race detector needs cgo, so it is turned back on for the tests only.
# The builds stay static. This needs a C compiler, such as gcc, on the machine.
test:
	@echo "[+] Running tests"
	@CGO_ENABLED=1 go test -race ./...

container:
	@echo "[+] Building container image"
	@docker build -t tcping:$(VERSION) .

# Build the flake, which is what a Nix user gets from "nix build" or
# "nix run github:pouriyajamshidi/tcping". Nix only sees files that git knows
# about, so a brand new file has to be "git add"ed before it will build.
nix:
	@echo "[+] Building the flake"
	@$(NIX) build --no-link --print-out-paths .#default

# The flake pins a hash of the Go module downloads, which goes stale whenever
# go.sum changes. A stale hash makes the build fail and print the correct one,
# which is where this reads it from, so the hash never has to be typed by hand.
nix-update:
	@echo "[+] Checking the flake vendorHash"
	@log=$$($(NIX) build --no-link .#default 2>&1); \
	if [ $$? -eq 0 ]; then echo "[+] Already up to date"; exit 0; fi; \
	hash=$$(echo "$$log" | awk '/got:/ {print $$2}'); \
	if [ -z "$$hash" ]; then echo "$$log"; exit 1; fi; \
	sed -i 's|vendorHash = ".*";|vendorHash = "'"$$hash"'";|' flake.nix; \
	echo "[+] vendorHash updated to $$hash"

gifs: $(GIF_ARTIFACTS)

# ==================================================
# Raw binaries
# ==================================================

# Release directory
.PRECIOUS: $(BUILD_DIR)/
$(BUILD_DIR)/:
	@mkdir -p $@

# Binary for current platform
.PRECIOUS: $(BUILD_DIR)/$(BIN_NAME)
$(BUILD_DIR)/$(BIN_NAME): $(BUILD_DIR)/
	@echo "[+] Building binary for current platform: $@"
	@go build $(GO_LDFLAGS) -o $@ $(GO_MAIN_PATH);

# Per-platform build directory
.PRECIOUS: $(BUILD_DIR)/%/
$(BUILD_DIR)/%/:
	@mkdir -p $@

# Per-platform tcping binary
.PRECIOUS: $(BUILD_DIR)/%/tcping
$(BUILD_DIR)/%/tcping: $(BUILD_DIR)/%/
	@echo "[+] Building binary: $@"
	@export GOOS=$(word 1, $(subst -, ,$*)); \
	export GOARCH=$(word 2, $(subst -, ,$*)); \
	go build $(GO_LDFLAGS) -o $@ $(GO_MAIN_PATH);

# Per-platform tcping.exe binary (Windows)
.PRECIOUS: $(BUILD_DIR)/windows-%/tcping.exe
$(BUILD_DIR)/windows-%/tcping.exe: $(BUILD_DIR)/windows-%/
	@echo "[+] Building binary: $@"
	@export GOOS=windows; \
	export GOARCH=$*; \
	go build $(GO_LDFLAGS) -o $@ $(GO_MAIN_PATH);

# ==================================================
# Release outputs
# ==================================================

# Release directory
$(RELEASE_DIR)/:
	@mkdir -p $@

# .tar.gz archive
$(RELEASE_DIR)/tcping-%.tar.gz: $(BUILD_DIR)/%/tcping $(RELEASE_DIR)/
	@echo "[+] Compressing binary: $@"
	@tar -C $$(dirname $<) -czvf $@ tcping >/dev/null
	@sha256sum $@ | awk '{print "    sha256: " $$1}'
	@echo

# .zip archive (Windows)
$(RELEASE_DIR)/tcping-windows-%.zip: $(BUILD_DIR)/windows-%/tcping.exe $(RELEASE_DIR)/
	@echo "[+] Compressing binary: $@"
	@zip -j $@ $< >/dev/null
	@sha256sum $@ | awk '{print "    sha256: " $$1}'
	@echo

# Linux packages
#
# All four formats are built from nfpm.yaml, which is where the file list and
# the package metadata live. The rules only differ in the format they ask for.
$(RELEASE_DIR)/tcping-%.deb: $(BUILD_DIR)/linux-%/tcping $(UNIX_COMPLETIONS) LICENSE nfpm.yaml $(RELEASE_DIR)/
	@echo "[+] Creating Debian package: $@"
	@TCPING_ARCH=$* TCPING_VERSION=$(VERSION) TCPING_BIN=$< \
		go run github.com/goreleaser/nfpm/v2/cmd/nfpm@$(NFPM_VERSION) package --packager deb --target $@ >/dev/null
	@sha256sum $@ | awk '{print "    sha256: " $$1}'
	@echo

$(RELEASE_DIR)/tcping-%.rpm: $(BUILD_DIR)/linux-%/tcping $(UNIX_COMPLETIONS) LICENSE nfpm.yaml $(RELEASE_DIR)/
	@echo "[+] Creating RPM package: $@"
	@TCPING_ARCH=$* TCPING_VERSION=$(VERSION) TCPING_BIN=$< \
		go run github.com/goreleaser/nfpm/v2/cmd/nfpm@$(NFPM_VERSION) package --packager rpm --target $@ >/dev/null
	@sha256sum $@ | awk '{print "    sha256: " $$1}'
	@echo

$(RELEASE_DIR)/tcping-%.apk: $(BUILD_DIR)/linux-%/tcping $(UNIX_COMPLETIONS) LICENSE nfpm.yaml $(RELEASE_DIR)/
	@echo "[+] Creating Alpine package: $@"
	@TCPING_ARCH=$* TCPING_VERSION=$(VERSION) TCPING_BIN=$< \
		go run github.com/goreleaser/nfpm/v2/cmd/nfpm@$(NFPM_VERSION) package --packager apk --target $@ >/dev/null
	@sha256sum $@ | awk '{print "    sha256: " $$1}'
	@echo

# Arch reserves the hyphen for the package release number, so a version like
# 3.0.0-rc1 has to be spelled 3.0.0_rc1 here. nfpm drops the "rc1" instead of
# converting it, which would leave a release candidate claiming to be 3.0.0.
$(RELEASE_DIR)/tcping-%.pkg.tar.zst: $(BUILD_DIR)/linux-%/tcping $(UNIX_COMPLETIONS) LICENSE nfpm.yaml $(RELEASE_DIR)/
	@echo "[+] Creating Arch Linux package: $@"
	@TCPING_ARCH=$* TCPING_VERSION=$(subst -,_,$(VERSION)) TCPING_BIN=$< \
		go run github.com/goreleaser/nfpm/v2/cmd/nfpm@$(NFPM_VERSION) package --packager archlinux --target $@ >/dev/null
	@sha256sum $@ | awk '{print "    sha256: " $$1}'
	@echo

# ==================================================
# Miscellaneous outputs
# ==================================================

# GIF generation
#
# Built fresh from the current commit on every run (rather than relying on
# whatever "tcping" happens to already be on PATH, which could be an older
# system-installed build). The binary is still named "tcping" and its
# directory is only prepended to PATH for the vhs invocation, so the
# recorded command and its output are unaffected.
GIF_BIN_DIR := $(BUILD_DIR)/gif
GIF_BIN := $(GIF_BIN_DIR)/tcping

.PHONY: gif-binary
gif-binary:
	@echo "[+] Building tcping for GIF generation (version: $(VERSION))"
	@mkdir -p $(GIF_BIN_DIR)
	@go build $(GO_LDFLAGS) -o $(GIF_BIN) $(GO_MAIN_PATH)

# vhs can exit 0 without writing anything (it did so in v0.12.0, which cancels
# its context before calling ffmpeg), so the GIF is written next to the binary
# first and only moved into place once we know it exists.
#
# gif-binary is an order-only prerequisite, after the pipe. It always runs,
# because it is phony, but it no longer makes every GIF out of date, so
# "make gifs" only re-records the tapes that changed. Recording all of them
# again after an output change is "rm -rf $(GIFS_DIR)" followed by
# "make gifs", or "make gifs -B".
$(GIFS_DIR)/%.gif: $(TAPES_DIR)/%.tape | gif-binary
	@echo "[+] Generating GIF: $@"
	@PATH="$(abspath $(GIF_BIN_DIR)):$$PATH" vhs $< -o $(GIF_BIN_DIR)/$(@F)
	@test -s $(GIF_BIN_DIR)/$(@F) || { echo "[-] vhs wrote no GIF for $<"; exit 1; }
	@mv $(GIF_BIN_DIR)/$(@F) $@
