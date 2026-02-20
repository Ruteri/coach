BINARY := coach
INSTALL_DIR := $(HOME)/.local/bin

.PHONY: build
build:
	go build -o $(BINARY) .

.PHONY: install
install: build
	mkdir -p $(INSTALL_DIR)
	cp $(BINARY) $(INSTALL_DIR)/$(BINARY)
	$(INSTALL_DIR)/$(BINARY) install

.PHONY: uninstall
uninstall:
	$(INSTALL_DIR)/$(BINARY) uninstall
	rm -f $(INSTALL_DIR)/$(BINARY)

.PHONY: clean
clean:
	rm -f $(BINARY)
