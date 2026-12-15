# syntax=docker/dockerfile:1

FROM golang:1.27.4-alpine AS build

WORKDIR /src

COPY go.mod ./
RUN go mod download

COPY . .

ARG VERSION=dev
RUN CGO_ENABLED=0 GOOS=linux go build \
    -trimpath \
    -ldflags "-s -w -X cloud-storage-exp/internal/config.Version=${VERSION}" \
    -o /out/cloud-storage-exp \
    ./cmd/server \
    && mkdir -p /out/data

FROM scratch

COPY --from=build /out/cloud-storage-exp /cloud-storage-exp
COPY --from=build --chown=65532:65532 /out/data /data

ENV ADDR=:8080 \
    STORAGE_DIR=/data \
    MAX_UPLOAD_BYTES=33554432

EXPOSE 8080
VOLUME ["/data"]
USER 65532:65532

ENTRYPOINT ["/cloud-storage-exp"]
