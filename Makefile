VERSION ?= $(shell cat VERSION)
GO ?= go
DESKTOP_GO ?=
LDFLAGS := -s -w -X weeco/internal/commands.Version=$(VERSION)

DESKTOP_SCRIPT := ./scripts/desktop-build.sh

.PHONY: build test vet clean \
	desktop-stage desktop-check desktop-dev desktop-build desktop-dist desktop-verify desktop-clean

build:
	$(GO) build -trimpath -ldflags '$(LDFLAGS)' -o bin/weeco ./cmd/weeco

test:
	$(GO) test ./...

vet:
	$(GO) vet ./...

clean:
	rm -rf bin

# Desktop app: Go 1.27.3 and MyGo v1.0.0-beta.9, see docs/desktop-app/packaging.md.
# The script stages the platform's weeco CLI and skill into desktop/resources,
# checks the three versions agree, then runs go tool mygo.

desktop-stage:
	$(DESKTOP_SCRIPT) stage

desktop-check:
	$(DESKTOP_SCRIPT) check

desktop-dev:
	$(DESKTOP_SCRIPT) dev

desktop-build:
	$(DESKTOP_SCRIPT) build

desktop-dist:
	$(DESKTOP_SCRIPT) dist

desktop-verify:
	$(DESKTOP_SCRIPT) verify

desktop-clean:
	rm -rf desktop/build desktop/.mygo desktop/.pack
	rm -rf desktop/resources/weeco desktop/resources/version.json \
		desktop/resources/darwin-* desktop/resources/windows-* desktop/resources/linux-*
	rm -rf desktop/resources/skills/weeco
