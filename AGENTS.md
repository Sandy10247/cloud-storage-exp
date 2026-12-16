# cloud-storage-exp

Stdlib Go HTTP server that stores and returns files on local disk.
Module path: `cloud-storage-exp`. No third-party dependencies.

## Layout

- `cmd/server` — process entry, signal shutdown
- `internal/config` — `ADDR`, `STORAGE_DIR`, `MAX_UPLOAD_BYTES`; build version via ldflags
- `internal/server` — route table and request log
- `internal/handler` — HTTP status and JSON errors
- `internal/storage` — flat directory store; the only package that touches the filesystem
- `api/openapi.yaml` and `bruno/` — the public contract

## Run and verify

```sh
make run      # needs .env: ADDR, STORAGE_DIR, MAX_UPLOAD_BYTES
make check    # gofmt -l, go vet, go test
make test
```

Do not add a framework, router, or logging library. Keep the module on the standard library.

`config.Load` returns an error when any of those three variables is empty. Do not invent in-code defaults. The container sets them in the Dockerfile; local runs get them from `.env` through the Makefile.

Set the version with `-X cloud-storage-exp/internal/config.Version=...` (see the Makefile `LDFLAGS`). Leave the `Version` variable in `config.go` as `dev`.

## Storage rules

Objects are base names inside `STORAGE_DIR`. `Save` writes to `.incoming`, then renames into the root.

Reject names that `cleanName` already rejects: empty, longer than 255, `.` or `..`, any `..`, `/` or `\`, a leading dot, quotes, and non-printable runes. Map `storage.ErrInvalidName` to 400 and `storage.ErrNotFound` to 404. Do not let a new endpoint join a caller-supplied path onto the root.

`GET /Heath` is an alias of `GET /health`. Keep it if you touch routes.

## When the API changes

Update the handler, `api/openapi.yaml`, and the matching Bruno request together. Cover the new behavior in `internal/server/server_test.go` or `internal/storage/disk_test.go` using `httptest` and `t.TempDir()`. Run `make check` before finishing.

JSON errors stay `{"error":"<message>"}`. Upload success stays `201` with `{"name","size"}`.
