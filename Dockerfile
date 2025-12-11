# syntax=docker/dockerfile:1.19
FROM --platform=$BUILDPLATFORM golang:1.25.4-bookworm AS build

ARG TARGETOS TARGETARCH
ENV CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH

WORKDIR /src
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download

COPY . .
RUN --mount=type=cache,target=/go/pkg/mod \
    go build -o protoc-gen-easydoc -ldflags "-s -w" -trimpath ./cmd/protoc-gen-easydoc

FROM scratch
COPY --from=build --link /etc/passwd /etc/passwd
COPY --from=build --link --chown=root:root /src/protoc-gen-easydoc .
USER nobody
ENTRYPOINT [ "/protoc-gen-easydoc" ]
