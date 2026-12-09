NAME:=goaoc
BIN_DIR:=./bin
PROG:=$(BIN_DIR)/$(NAME)
IMAGE:=goaoc:latest
IMAGE_STAMP:=$(BIN_DIR)/.image-stamp

GOFILES:=$(shell find src/ -type f -name "*.go")

CURYEAR:=$(shell TZ="UTC+6" date +%Y)
NOWDATE:=$(shell TZ="UTC+6" date +%Y%m%d)
NOWDAY:=$(shell TZ="UTC+6" date '+%e' | sed 's/^\s\+//')

DOCKERRUN=docker run --rm -i --env AOC_SESSION --env DEBUG --env ELAPSED --env PROFILE --env ELAPSED_WARN --env ELAPSED_UNIT ${AOC_RUNOPTS} $(IMAGE)

EXAMPLE ?= day$(DAY).txt

.PHONY: all build build-run clean check-year check-day \
        run run-bare run-all example example-bare diy-run diy-run-bare \
        today today-example today-all

all: build

build: $(PROG)

$(PROG): $(GOFILES)
	DOCKER_BUILDKIT=1 docker build --target bin --output $(BIN_DIR)/ .
	touch $(PROG)

build-run: $(IMAGE_STAMP)

$(IMAGE_STAMP): $(PROG) Dockerfile.run
	@docker build -f Dockerfile.run -t $(IMAGE) .
	@touch $@

clean:
	rm -f $(PROG) $(IMAGE_STAMP)

# --- argument checks -------------------------------------------------------
check-year:
	@test -n "$(YEAR)" || { echo "YEAR is required, e.g. make $(MAKECMDGOALS) YEAR=2024 DAY=3"; exit 1; }

check-day:
	@test -n "$(DAY)" || { echo "DAY is required, e.g. make $(MAKECMDGOALS) YEAR=2024 DAY=3"; exit 1; }

# --- explicit year + day ---------------------------------------------------
run: check-year check-day build-run $(PROG)
	@$(PROG) input $(YEAR) $(DAY) | $(DOCKERRUN) $(YEAR) $(DAY)

run-bare: check-year check-day $(PROG)
	@$(PROG) input $(YEAR) $(DAY) | $(PROG) run ${AOC_RUNOPTS} $(ELAPSEDOPTS) $(YEAR) $(DAY)

example: check-year check-day build-run $(PROG)
	@cat examples/$(YEAR)/$(EXAMPLE) | $(DOCKERRUN) $(YEAR) $(DAY)

example-bare: check-year check-day $(PROG)
	@cat examples/$(YEAR)/$(EXAMPLE) | $(PROG) run ${AOC_RUNOPTS} $(ELAPSEDOPTS) $(YEAR) $(DAY)

diy-run: check-year check-day build-run $(PROG)
	@$(DOCKERRUN) $(YEAR) $(DAY)

diy-run-bare: check-year check-day $(PROG)
	@$(PROG) run ${AOC_RUNOPTS} $(ELAPSEDOPTS) $(YEAR) $(DAY)

# --- explicit year, all days -----------------------------------------------
run-all: check-year build-run $(PROG)
	@if test "$(YEAR)" -ge 2025; then last=12; else last=25; fi; \
	if test "$(NOWDATE)" -ge "$(YEAR)1201" && test "$(NOWDATE)" -le "$(YEAR)12$$last" && test "$(NOWDAY)" -lt "$$last"; then \
		last=$(NOWDAY); \
	fi; \
	for day in `seq $$last`; do \
		$(PROG) input $(YEAR) $$day | $(DOCKERRUN) $(YEAR) $$day; \
	done

# --- current year + current day --------------------------------------------
today: build-run $(PROG)
	@$(PROG) input $(CURYEAR) $(NOWDAY) | $(DOCKERRUN) $(CURYEAR) $(NOWDAY)

today-example: build-run $(PROG)
	@cat examples/$(CURYEAR)/day$(NOWDAY).txt | $(DOCKERRUN) $(CURYEAR) $(NOWDAY)

today-all: today-example today