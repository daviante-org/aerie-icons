# syntax=docker/dockerfile:1

FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS builder
ARG TARGETOS=linux
ARG TARGETARCH=arm64
WORKDIR /src
COPY go.mod ./
COPY cmd/ ./cmd/
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -trimpath -ldflags="-s -w" -o /out/copy-icons ./cmd/copy-icons

# Zero-OS-CVE scratch data image (non-root UID/GID 65532)
FROM scratch
COPY --from=builder /out/copy-icons /copy-icons
COPY dist/svg/ /icons/
USER 65532:65532
ENTRYPOINT ["/copy-icons"]
CMD ["/dest"]
