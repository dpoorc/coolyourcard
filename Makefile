BINDIR  := /usr/local/bin
CONFDIR := /etc
SERVICE_DIR := /etc/systemd/system

BINARY  := coolyourcard
SERVICE := coolyourcard.service
CONFEXAMPLE := coolyourcard.conf.example

.PHONY: build vet clean install install-config uninstall

build:
	go build -o $(BINARY) src/main.go

vet:
	go vet ./src/...

clean:
	rm -f $(BINARY)

install: build install-config
	install -d $(DESTDIR)$(BINDIR)
	install -m 755 $(BINARY) $(DESTDIR)$(BINDIR)/$(BINARY)
	install -d $(DESTDIR)$(SERVICE_DIR)
	install -m 644 $(SERVICE) $(DESTDIR)$(SERVICE_DIR)/$(SERVICE)
	@echo ""
	@echo "Installed $(BINARY) to $(DESTDIR)$(BINDIR)"
	@echo "Installed $(SERVICE) to $(DESTDIR)$(SERVICE_DIR)"
	@echo ""
	@echo "Edit the config at $(DESTDIR)$(CONFDIR)/coolyourcard.conf"
	@echo "Enable the service with:"
	@echo "  systemctl daemon-reload && systemctl enable --now $(SERVICE)"

install-config:
	install -d $(DESTDIR)$(CONFDIR)
	if [ ! -f $(DESTDIR)$(CONFDIR)/coolyourcard.conf ]; then \
		install -m 644 $(CONFEXAMPLE) $(DESTDIR)$(CONFDIR)/coolyourcard.conf && \
		echo "Created default config at $(DESTDIR)$(CONFDIR)/coolyourcard.conf"; \
	else \
		echo "Config already exists at $(DESTDIR)$(CONFDIR)/coolyourcard.conf, skipping"; \
	fi

uninstall:
	rm -f $(DESTDIR)$(BINDIR)/$(BINARY)
	rm -f $(DESTDIR)$(SERVICE_DIR)/$(SERVICE)
	@echo "Removed $(BINARY) and $(SERVICE)"
	@echo "Run: systemctl daemon-reload"
