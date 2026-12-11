BINARY_NAME=task-logger$(shell go env GOEXE)
DIST_DIR=dist

# Recipes run in a POSIX shell, except on Windows when make finds no sh.exe
# on PATH (mingw make then leaves SHELL as the bare "sh.exe" and uses cmd.exe).
ifeq ($(OS)$(SHELL),Windows_NTsh.exe)
RMDIR=if exist $(DIST_DIR) rmdir /s /q $(DIST_DIR)
else
RMDIR=rm -rf "$(DIST_DIR)"
endif

.PHONY: all build clean test run

all: build

build:
	go build -o $(DIST_DIR)/$(BINARY_NAME) main.go

clean:
	$(RMDIR)

test:
	go test ./...

run:
	go run main.go
