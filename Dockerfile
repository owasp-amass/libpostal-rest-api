# The versions are named, so an image built later differs in no more than the
# fixes Alpine Linux makes to its packages: one release of it in both stages,
# and a release of libpostal.
FROM golang:1.27.5-alpine3.24 AS build
RUN apk --no-cache add build-base autoconf automake curl libtool
RUN apk --no-cache add pkgconfig git musl-dev libpostal-dev
WORKDIR /go/src/github.com/owasp-amass/libpostal-rest-api
COPY . .
RUN CGO_ENABLED=1 go install -v ./...

FROM alpine:3.24
RUN apk --no-cache add bash ca-certificates
RUN apk --no-cache add build-base autoconf automake curl
RUN apk --no-cache add libtool pkgconfig git musl-dev
RUN apk --no-cache --update upgrade
COPY --from=build /go/bin/post_serv /bin/post_serv

# The release is named by its tag and held to its commit: a tag can be
# moved, and what is built here parses text someone else wrote.
RUN git clone --depth 1 --branch v1.1.4 https://github.com/openvenues/libpostal.git /code/libpostal && \
  [ "$(git -C /code/libpostal rev-parse HEAD)" = "ffafa3fcd687631955453df70906c53d5677ce9a" ]
WORKDIR /code/libpostal
RUN ./bootstrap.sh && \
  ./configure --datadir=/usr/share/libpostal $([ "$TARGETARCH" = "arm64" ] && echo "--disable-sse2" || echo "") && \
  make -j4 && make check && make install && \
  ldconfig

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