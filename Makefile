BIN_DIR := bin
COMMANDS := forwarder keydump manager observer

.PHONY: all clean test check $(COMMANDS)

all: $(COMMANDS)

test:
	go test ./...

check:
	go vet ./...
	go test -race ./...

$(COMMANDS): | $(BIN_DIR)
	go build -o $(BIN_DIR)/$@ ./cmd/$@

$(BIN_DIR):
	mkdir -p $@

clean:
	rm -f $(addprefix $(BIN_DIR)/,$(COMMANDS))
