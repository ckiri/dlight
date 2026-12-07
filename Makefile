VERSION   = 0.1.0
PREFIX    ?= ~/.local
DESTDIR   =
GO        ?= go
MAN1      = man/dlight.1 man/dlightd.1
MANPREFIX = $(PREFIX)/share/man/man1
BINDIR    = $(PREFIX)/bin

all: dlight dlightd $(MAN1)

man/dlight.1: man/dlight.1.in Makefile
	sed -e 's/@VERSION@/$(VERSION)/g' man/dlight.1.in > man/dlight.1

man/dlightd.1: man/dlightd.1.in Makefile
	sed -e 's/@VERSION@/$(VERSION)/g' man/dlightd.1.in > man/dlightd.1

dlight:
	$(GO) build -ldflags "-X dlight/internal/version.Version=$(VERSION)" -o dlight ./cmd/dlight

dlightd:
	$(GO) build -ldflags "-X dlight/internal/version.Version=$(VERSION)" -o dlightd ./cmd/dlightd

install: all
	mkdir -p $(DESTDIR)$(BINDIR)
	mkdir -p $(DESTDIR)$(MANPREFIX)
	cp dlight $(DESTDIR)$(BINDIR)/dlight
	cp dlightd $(DESTDIR)$(BINDIR)/dlightd
	cp man/dlight.1 $(DESTDIR)$(MANPREFIX)/dlight.1
	cp man/dlightd.1 $(DESTDIR)$(MANPREFIX)/dlightd.1
	chmod 755 $(DESTDIR)$(BINDIR)/dlight
	chmod 755 $(DESTDIR)$(BINDIR)/dlightd
	chmod 644 $(DESTDIR)$(MANPREFIX)/dlight.1
	chmod 644 $(DESTDIR)$(MANPREFIX)/dlightd.1

uninstall: clean
	rm -f $(DESTDIR)$(BINDIR)/dlight
	rm -f $(DESTDIR)$(BINDIR)/dlightd
	rm -f $(DESTDIR)$(MANPREFIX)/dlight.1
	rm -f $(DESTDIR)$(MANPREFIX)/dlightd.1

clean:
	rm -f dlight dlightd
	rm -f man/dlight.1 man/dlightd.1
