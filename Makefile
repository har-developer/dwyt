PROTO_XML := /usr/share/wayland-protocols/staging/ext-session-lock/ext-session-lock-v1.xml
LOCKER_DIR := internal/locker

.PHONY: all wayland-gen build install-bin clean

all: wayland-gen build

wayland-gen:
	wayland-scanner client-header $(PROTO_XML) $(LOCKER_DIR)/ext-session-lock-v1-client-protocol.h
	wayland-scanner private-code $(PROTO_XML) $(LOCKER_DIR)/ext-session-lock-v1-protocol.c

build: wayland-gen
	go mod tidy
	go build -ldflags="-s -w" -o dwyt .

install-bin: build
	sudo install -Dm755 dwyt /usr/local/bin/dwyt

clean:
	rm -f dwyt $(LOCKER_DIR)/ext-session-lock-v1-client-protocol.h $(LOCKER_DIR)/ext-session-lock-v1-protocol.c
