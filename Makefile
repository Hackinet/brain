.PHONY: build clean release

VERSION := 0.1.0
BINARY := brain

build:
	go build -o $(BINARY)

clean:
	rm -f $(BINARY) $(BINARY)-*

# Build for all platforms
release: clean
	GOOS=darwin GOARCH=arm64 go build -o $(BINARY)-darwin-arm64
	GOOS=darwin GOARCH=amd64 go build -o $(BINARY)-darwin-amd64
	GOOS=linux GOARCH=amd64 go build -o $(BINARY)-linux-amd64
	GOOS=linux GOARCH=arm64 go build -o $(BINARY)-linux-arm64
	@echo "Built binaries:"
	@ls -lh $(BINARY)-*

install: build
	mkdir -p $(HOME)/.local/bin
	cp $(BINARY) $(HOME)/.local/bin/$(BINARY)
	@echo "Installed to $(HOME)/.local/bin/$(BINARY)"
