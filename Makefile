ifeq ($(OS),Windows_NT)
EXE := .exe
else
EXE :=
endif

GO      ?= go
BIN     := bin/tetr-sensor$(EXE)
SOURCES := $(wildcard *.go) go.mod

.PHONY: all build sensor test clean

all: build

build: $(BIN)

$(BIN): $(SOURCES)
	@mkdir -p $(dir $@)
	$(GO) build -o $@ .

sensor: $(BIN)
	$(BIN)

test:
	$(GO) test ./...

clean:
	rm -rf bin
