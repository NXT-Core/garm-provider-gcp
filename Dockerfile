FROM docker.io/golang:alpine

WORKDIR /root
# Root on purpose: upstream's local build container for the release binaries (make build-static), never
# deployed; build-static.sh hands its output to the caller's user.
# nosemgrep: dockerfile.security.last-user-is-root.last-user-is-root
USER root

RUN apk add musl-dev gcc libtool m4 autoconf g++ make libblkid util-linux-dev git linux-headers mingw-w64-gcc

RUN wget http://musl.cc/aarch64-linux-musl-cross.tgz -O /tmp/aarch64-linux-musl-cross.tgz && \
    tar --strip-components=1 -C /usr/local -xzf /tmp/aarch64-linux-musl-cross.tgz && \
    rm /tmp/aarch64-linux-musl-cross.tgz

ADD ./scripts/build-static.sh /build-static.sh
RUN chmod +x /build-static.sh

CMD ["/bin/sh"]
