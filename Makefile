VERSION ?= ${shell git tag --sort=-version:refname | head -n 1}-${shell git log -n 1 | head -n 1 | cut -d' ' -f2 | cut -b 1-16}

GO ?= "go"
BIN ?= "lrcsnc"
CLIENT_BIN ?= "lrcsnc-client"
DESTDIR ?= 
PREFIX ?= "/usr/local"
PACKAGEDIR ?= "${BIN}_${VERSION}"
PACKAGENAME := "${PACKAGEDIR}.tar.gz"

LDFLAGS_VERSION := -X lrcsnc/internal/pkg/global.Version
LDFLAGS := \
	${LDFLAGS_VERSION}=${VERSION} \
	-s

default: build
all: build install clean

build:
	CGO_ENABLED=1 ${GO} build ./cmd/server -ldflags='${LDFLAGS}' -o ${BIN} -v
	CGO_ENABLED=1 ${GO} build ./cmd/client -ldflags='${LDFLAGS}' -o ${CLIENT_BIN} -v
build-dev:
	CGO_ENABLED=1 ${GO} build ./cmd/server -ldflags='${LDFLAGS_VERSION}=dev' -o lrcsnc-dev -v
	CGO_ENABLED=1 ${GO} build ./cmd/client -ldflags='${LDFLAGS_VERSION}=dev' -o lrcsnc-client-dev -v
install:
	install -Dm644 LICENSE "${DESTDIR}/usr/share/licenses/${BIN}/LICENSE"
	install -Dm755 ${BIN} "${DESTDIR}${PREFIX}/bin/${BIN}"
package:
	strip ${BIN}
	cp -t ${PACKAGEDIR} ${BIN}
	tar -czvf ${PACKAGE} ${PACKAGEDIR}
clean:
	rm -f lrcsnc
	rm -f lrcsnc-client