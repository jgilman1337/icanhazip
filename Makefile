### SIMPLE MAKEFILE TEMPLATE FOR GO PROJECTS ###

## Set your project-specific stuff here
BIN := icanhazip
BIN_DIR := ./bin
MAIN_DIR := ./cmd

## ----
## DO NOT EDIT BELOW THIS LINE ##
## ----

GO := go build -ldflags="-s -w"
TARGET  := $(BIN_DIR)/$(BIN)$(EXE)
BUILD_CMD = $(GO) -o $(TARGET) $(MAIN_DIR)/$(BIN).go

# Automatically append .exe if on Windows and pick the correct commands
ifeq ($(OS),Windows_NT)
	EXE := .exe
	RM := rmdir /S /Q
	MKDIR := if not exist $(BIN_DIR) mkdir $(BIN_DIR)
else
	EXE :=
	RM := rm -rf
	MKDIR := mkdir -p $(BIN_DIR)
endif

# Defines phony rules
.PHONY: build clean

# Builds the project
build:
	@$(MKDIR)
	CGO_ENABLED=0 $(BUILD_CMD)

# Builds the project with cgo support
build_cgo:
	@$(MKDIR)
	CGO_ENABLED=1 $(BUILD_CMD)

# Cleans up build directories
clean:
	@$(RM) $(BIN_DIR)
