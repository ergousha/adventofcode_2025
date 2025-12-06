# Makefile for Go project

# Binary name
BINARY_NAME=adventofcode

# Go related variables.
GOBASE=$(shell pwd)
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOGET=$(GOCMD) get
GORUN=$(GOCMD) run
GOFMT=$(GOCMD) fmt
GOVET=$(GOCMD) vet

# Main target
all: build

# Build the project
build:
	@echo "  >  Building binary..."
	$(GOBUILD) -o $(BINARY_NAME) -v

# Run the project
run:
	@echo "  >  Running application..."
	$(GORUN) main.go

# Clean build files
clean:
	@echo "  >  Cleaning build cache..."
	$(GOCLEAN)
	rm -f $(BINARY_NAME)

# Format code
fmt:
	@echo "  >  Formatting code..."
	$(GOFMT) ./...

# Vet code
vet:
	@echo "  >  Vetting code..."
	$(GOVET) ./...

# Run Day 1 solution
day1:
	@echo "  >  Running Day 1..."
	cd day1 && $(GORUN) part1.go && $(GORUN) part2.go

# Run Day 2 solution
day2:
	@echo "  >  Running Day 2..."
	cd day2 && $(GORUN) part1.go && $(GORUN) part2.go

# Run Day 3 solution
day3:
	@echo "  >  Running Day 3..."
	cd day3 && $(GORUN) part1.go && $(GORUN) part2.go

# Run Day 4 solution
day4:
	@echo "  >  Running Day 4..."
	cd day4 && $(GORUN) part1.go && $(GORUN) part2.go

.PHONY: all build run test clean fmt vet day1
