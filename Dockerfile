FROM --platform=$BUILDPLATFORM golang:1.27.4-alpine@sha256:70bd7ddea8b6cbe5d6943cde279d6b67feb10cc924fb9100d1d8757c1575b280 AS build
ARG TARGETOS
ARG TARGETARCH
WORKDIR /src
ENV CGO_ENABLED=0 GOTOOLCHAIN=local
COPY go.mod go.sum ./
COPY third_party/go-webdav ./third_party/go-webdav
RUN go mod download
COPY . .
RUN GOOS=$TARGETOS GOARCH=$TARGETARCH go build -mod=readonly -trimpath -ldflags="-s -w" -o /out/protoxide ./cmd/protoxide \
    && mkdir -p /out/data/protoxide

FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5
LABEL org.opencontainers.image.source="https://github.com/brentlopez/protoxide"
COPY --from=build /out/protoxide /usr/local/bin/protoxide
COPY --from=build --chown=65532:65532 /out/data /data
USER 65532:65532
WORKDIR /data
EXPOSE 8081
ENTRYPOINT ["/usr/local/bin/protoxide"]
CMD ["-config-home", "/data", "-caldav-host", "0.0.0.0", "-caldav-port", "8081", "caldav"]
