# signal-headless build.
#
# The Signal protocol lives in Rust libsignal; signalmeow binds it via cgo and
# expects a static libsignal_ffi.a. LIBSIGNAL_REV must match the libsignal
# submodule commit of the go.mau.fi/mautrix-signal version in go.mod.

LIBSIGNAL_REPO := https://github.com/signalapp/libsignal.git
LIBSIGNAL_REV  := 904c8dc8216073b078a5f2f5090e3da8382e6a92
LIBSIGNAL_DIR  := third_party/libsignal
LIBSIGNAL_LIB  := $(LIBSIGNAL_DIR)/target/release/libsignal_ffi.a
LIBSIGNAL_STAMP := third_party/.libsignal-rev-$(LIBSIGNAL_REV)

BIN     := bin/signal-headless
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
PREFIX  ?= $(HOME)/.local

export PATH := $(HOME)/.cargo/bin:$(PATH)
export CGO_ENABLED := 1
LIBSIGNAL_LIBDIR := $(abspath $(dir $(LIBSIGNAL_LIB)))
ifeq ($(OS),Windows_NT)
# MSYS2 (MINGW64): the native Go and gcc need D:/… paths.
LIBSIGNAL_LIBDIR := $(shell cygpath -m $(LIBSIGNAL_LIBDIR))
endif
export CGO_LDFLAGS := -L$(LIBSIGNAL_LIBDIR)

# macOS: signalmeow's cgo flags ask for -lstdc++, which Xcode no longer ships.
# An empty libstdc++.a next to libsignal_ffi.a satisfies the flag, and libc++
# plus the system frameworks Rust's TLS and networking crates use do the work.
# MACOSX_DEPLOYMENT_TARGET is honoured by both cargo and cgo's clang.
ifeq ($(shell uname -s),Darwin)
export MACOSX_DEPLOYMENT_TARGET ?= 11.0
CGO_LDFLAGS += -lc++ -framework Security -framework CoreFoundation -framework SystemConfiguration
STDCXX_STUB := $(dir $(LIBSIGNAL_LIB))libstdc++.a
endif

# Linux: a position-independent executable with full RELRO, as distributions
# expect (Arch's namcap checks both). libsignal_ffi.a is already PIC.
ifeq ($(shell uname -s),Linux)
GO_BUILDMODE := -buildmode=pie
GO_EXTLDFLAGS := -extldflags '-Wl,-z,relro,-z,now'
endif

# Windows, built with MSYS2 MINGW64 gcc and Rust's x86_64-pc-windows-gnu
# target (see docs/portability.md): the system libraries Rust's std, tokio
# and BoringSSL use; -ldl comes from the mingw-w64 dlfcn package.
ifeq ($(OS),Windows_NT)
BIN := bin/signal-headless.exe
# -static: the mingw runtime (libstdc++, winpthread, libgcc) goes into the
# .exe; Windows' own DLLs stay dynamic (mingw's lib*.a for them are import
# libraries).
CGO_LDFLAGS += -static -lws2_32 -luserenv -lbcrypt -lntdll -ladvapi32 -lcrypt32 -lsecur32 -lncrypt -lole32 -loleaut32 -liphlpapi -lpsapi -lshell32 -luser32 -lsynchronization -lkernel32
endif

GO_SRC := $(shell find . -name '*.go' -not -path './third_party/*') go.mod go.sum

.PHONY: all build libsignal test vet install clean release-local

all: build

build: $(BIN)

$(BIN): $(LIBSIGNAL_LIB) $(STDCXX_STUB) $(GO_SRC)
	go build -trimpath $(GO_BUILDMODE) -ldflags "-s -w -X main.version=$(VERSION) $(GO_EXTLDFLAGS)" -o $@ .

libsignal: $(LIBSIGNAL_LIB)

# The stamp names the wanted revision, so changing LIBSIGNAL_REV rebuilds an
# existing checkout (fetching the new commit if needed). A checkout already at
# the revision, as restored from CI's cache, is only re-stamped.
$(LIBSIGNAL_STAMP):
	@mkdir -p $(@D)
	@rm -f $(@D)/.libsignal-rev-*
	@touch $@

$(LIBSIGNAL_LIB): $(LIBSIGNAL_STAMP)
	@if [ ! -d $(LIBSIGNAL_DIR)/.git ]; then \
		git clone --filter=blob:none $(LIBSIGNAL_REPO) $(LIBSIGNAL_DIR); \
	fi
	@if [ -f $@ ] && [ "$$(git -C $(LIBSIGNAL_DIR) rev-parse HEAD)" = "$(LIBSIGNAL_REV)" ]; then \
		touch $@; \
	else \
		cd $(LIBSIGNAL_DIR) && \
		{ git checkout -q $(LIBSIGNAL_REV) 2>/dev/null || { git fetch -q origin && git checkout -q $(LIBSIGNAL_REV); }; } && \
		RUSTFLAGS="-Ctarget-feature=-crt-static" RUSTC_WRAPPER="" \
			cargo build -p libsignal-ffi --profile=release && \
		touch $(abspath $@); \
	fi

$(STDCXX_STUB): $(LIBSIGNAL_LIB)
	printf '' | cc -x c -c -o $(@D)/stdcxx-stub.o -
	ar rcs $@ $(@D)/stdcxx-stub.o

test: $(LIBSIGNAL_LIB) $(STDCXX_STUB)
	go test ./...

vet: $(LIBSIGNAL_LIB) $(STDCXX_STUB)
	go vet ./...

install: $(BIN)
	install -Dm755 $(BIN) $(PREFIX)/bin/signal-headless

clean:
	rm -rf bin

# release-local: the release assets without CI (portable build in Docker).
release-local:
	build/dist.sh
	build/package.sh dist/linux-x64/signal-headless linux-x64 dist/release

