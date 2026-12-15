# ol1n.now — static app store
# Source of truth: apps/<slug>/meta.md (YAML front-matter + markdown body)

SHELL := /bin/bash
SCRIPTS := scripts
DIST := dist
PORT ?= 8099

.DEFAULT_GOAL := help

.PHONY: help build build-legacy test fetch screenshots import-skins import-visuals import-fleets import-decks wireframes og store-icons all deploy serve clean

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | \
		awk 'BEGIN{FS=":.*?## "}{printf "  \033[36m%-12s\033[0m %s\n", $$1, $$2}'

build: ## Generate the static site into dist/ (Go, cmd/build-site; a few seconds)
	@go run ./cmd/build-site

build-legacy: ## Old bash generator, kept one release to compare output with `make build` (~1 h)
	@$(SCRIPTS)/build-site.sh

test: ## go vet + unit tests of the Go generator
	@go vet ./... && go test ./...

fetch: ## Download latest GitHub release artifacts into dist/downloads/
	@$(SCRIPTS)/fetch-artifacts.sh

screenshots: ## Resize raw screenshots: gallery + full/ in dist/, store sizes in store-screenshots/
	@$(SCRIPTS)/resize-screenshots.sh

import-skins: ## (authoring) Re-encode skin galleries from a local Kiran checkout into apps/kirian/skins/
	@KIRAN_SRC=$${KIRAN_SRC:-$(CURDIR)/../Kiran} $(SCRIPTS)/import-skins.sh

import-visuals: ## (authoring) Re-encode one app's artwork gallery into apps/<slug>/visuals/ (APP=<slug>, default doodlebugs)
	@$(SCRIPTS)/import-visuals.sh $${APP:-doodlebugs}

import-fleets: ## (authoring) Re-encode OrbitronTactics fleets + maneuvers into apps/orbitrontactics/fleets/
	@ORBITRON_SRC=$${ORBITRON_SRC:-$(CURDIR)/../OrbitronTactics} $(SCRIPTS)/import-fleets.sh orbitrontactics

import-decks: ## (authoring) Re-encode Lexify deck samples (5+5 cards per deck) into apps/lexify/decks/
	@LEXIFY_SRC=$${LEXIFY_SRC:-$(CURDIR)/../DuolingoCards} $(SCRIPTS)/import-decks.sh

wireframes: ## (authoring) Render apps/<slug>/wireframes into its visuals gallery (APP=<slug>)
	@$(SCRIPTS)/render-wireframes.sh $(APP)

store-icons: ## (authoring) Export store icons (App Store 1024 no-alpha, Play 512) from meta.md icon_src into store-screenshots/<slug>/icons/ (APP=<slug>, UPDATE_SITE_ICON=1)
	@$(SCRIPTS)/store-icons.sh $(APP)

og: ## (authoring) Render Open Graph images of standalone pages into assets/img/og/ (needs Chrome)
	@$(SCRIPTS)/og-images.sh

all: fetch screenshots build ## fetch + screenshots + build

deploy: ## Trigger the Build & Deploy store workflow (builds from origin/main on CI)
	@$(SCRIPTS)/deploy.sh

serve: build ## Serve dist/ locally for preview
	@echo "Serving $(DIST) at http://localhost:$(PORT)"
	@cd $(DIST) && python3 -m http.server $(PORT)

clean: ## Remove generated site (keeps downloads/ and screenshots/)
	@rm -f $(DIST)/*.html && rm -rf $(DIST)/assets $(DIST)/icons $(DIST)/skins $(DIST)/visuals $(DIST)/fleets $(DIST)/decks
	@echo "cleaned generated html/assets"
