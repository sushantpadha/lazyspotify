DAEMON := $(CURDIR)/target/lazyspotify-librespot
# Compile in the locally built daemon (scripts/dev-daemon.sh) when it exists.
LDFLAGS := $(if $(wildcard $(DAEMON)),-ldflags "-X github.com/dubeyKartikay/lazyspotify/buildinfo.PackagedDaemonPath=$(DAEMON)")

run:
	go run $(LDFLAGS) ./cmd/lazyspotify/main.go

build:
	mkdir -p target
	go build $(LDFLAGS) -o target/lazyspotify ./cmd/lazyspotify/main.go

daemon:
	scripts/dev-daemon.sh

.PHONY: run build daemon
