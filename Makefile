VERSION   = 0.1.0
PREFIX    ?= ~/.local
DESTDIR   =
GO        ?= go
MAN1      = man/daylight.1 man/daylightd.1
MANPREFIX = $(PREFIX)/share/man/man1
BINDIR    = $(PREFIX)/bin

all: daylight daylightd $(MAN1)

man/daylight.1: man/daylight.1.in Makefile
	sed -e 's/@VERSION@/$(VERSION)/g' man/daylight.1.in > man/daylight.1

man/daylightd.1: man/daylightd.1.in Makefile
	sed -e 's/@VERSION@/$(VERSION)/g' man/daylightd.1.in > man/daylightd.1

daylight:
	$(GO) build -ldflags "-X daylight/internal/version.Version=$(VERSION)" -o daylight ./cmd/daylight

daylightd:
	$(GO) build -ldflags "-X daylight/internal/version.Version=$(VERSION)" -o daylightd ./cmd/daylightd

install: all
	mkdir -p $(DESTDIR)$(BINDIR)
	mkdir -p $(DESTDIR)$(MANPREFIX)
	cp daylight $(DESTDIR)$(BINDIR)/daylight
	cp daylightd $(DESTDIR)$(BINDIR)/daylightd
	cp man/daylight.1 $(DESTDIR)$(MANPREFIX)/daylight.1
	cp man/daylightd.1 $(DESTDIR)$(MANPREFIX)/daylightd.1
	chmod 755 $(DESTDIR)$(BINDIR)/daylight
	chmod 755 $(DESTDIR)$(BINDIR)/daylightd
	chmod 644 $(DESTDIR)$(MANPREFIX)/daylight.1
	chmod 644 $(DESTDIR)$(MANPREFIX)/daylightd.1

uninstall: clean
	rm -f $(DESTDIR)$(BINDIR)/daylight
	rm -f $(DESTDIR)$(BINDIR)/daylightd
	rm -f $(DESTDIR)$(MANPREFIX)/daylight.1
	rm -f $(DESTDIR)$(MANPREFIX)/daylightd.1

clean:
	rm -f daylight daylightd
	rm -f man/daylight.1 man/daylightd.1
