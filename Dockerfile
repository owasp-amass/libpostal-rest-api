# The versions are named, so an image built later differs in no more than the
# fixes Alpine Linux makes to its packages: one release of it in every stage,
# and a release of libpostal.
#
# There are three stages. The first builds libpostal and fetches its data,
# the second builds the server against that build, and the last is the image
# that runs: the server, the library and its data, and none of the compilers,
# the build tools or the source they were used on.
FROM alpine:3.25 AS libpostal
RUN apk --no-cache add bash ca-certificates
RUN apk --no-cache add build-base autoconf automake curl
RUN apk --no-cache add libtool pkgconfig git musl-dev

# The release is named by its tag and held to its commit: a tag can be
# moved, and what is built here parses text someone else wrote.
RUN git clone --depth 1 --branch v1.1.4 https://github.com/openvenues/libpostal.git /code/libpostal && \
  [ "$(git -C /code/libpostal rev-parse HEAD)" = "ffafa3fcd687631955453df70906c53d5677ce9a" ]
WORKDIR /code/libpostal
RUN ./bootstrap.sh && \
  ./configure --datadir=/usr/share/libpostal $([ "$TARGETARCH" = "arm64" ] && echo "--disable-sse2" || echo "") && \
  make -j4 && make check && make install && \
  ldconfig
# What the image that runs needs of the library: the shared object and the
# names that point at it, without the static library and the build's notes.
RUN mkdir -p /runtime/usr/local/lib && \
  cp -a /usr/local/lib/libpostal.so* /runtime/usr/local/lib/

FROM golang:1.27.5-alpine3.24 AS build
RUN apk --no-cache add build-base pkgconfig git
# The server is built against the libpostal it will run with.
COPY --from=libpostal /usr/local/include/libpostal /usr/local/include/libpostal
COPY --from=libpostal /usr/local/lib /usr/local/lib
ENV PKG_CONFIG_PATH=/usr/local/lib/pkgconfig
WORKDIR /go/src/github.com/owasp-amass/libpostal-rest-api
COPY . .
RUN CGO_ENABLED=1 go install -v ./...

FROM alpine:3.25
RUN apk --no-cache add ca-certificates
RUN apk --no-cache --update upgrade
COPY --from=libpostal /runtime/ /
COPY --from=libpostal /usr/share/libpostal /usr/share/libpostal
COPY --from=build /go/bin/post_serv /bin/post_serv
# The server starts only if it finds the library, so an image that lost it
# fails here and not when it is first run.
RUN ldd /bin/post_serv | grep -q 'libpostal.so.* => /usr/local/lib/'

ENV HOME=/
RUN addgroup user \
    && adduser user -D -G user \
    && mkdir /server \
    && chown user:user /server
USER user
EXPOSE 8000
WORKDIR /server
STOPSIGNAL SIGINT
ENTRYPOINT ["/bin/post_serv"]
