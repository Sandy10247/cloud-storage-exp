# cloud-storage-exp

Read [README.md](README.md) first for project layout, repo details, required env vars, the public API, and run/verify commands.

## Rules

Do not add a framework, router, or logging library. Keep the module on the standard library.

`config.Load` returns an error when any of `ADDR`, `STORAGE_DIR`, or `MAX_UPLOAD_BYTES` is empty. Do not invent in-code defaults. The container sets them in the Dockerfile; local runs get them from `.env` through the Makefile.

Set the version with `-X cloud-storage-exp/internal/config.Version=...` (see the Makefile `LDFLAGS`). Leave the `Version` variable in `config.go` as `dev`.

## Storage rules

Objects are base names inside `STORAGE_DIR`. `Save` writes to `.incoming`, then renames into the root.

Reject names that `cleanName` already rejects: empty, longer than 255, `.` or `..`, any `..`, `/` or `\`, a leading dot, quotes, and non-printable runes. Map `storage.ErrInvalidName` to 400 and `storage.ErrNotFound` to 404. Do not let a new endpoint join a caller-supplied path onto the root.

`GET /Heath` is an alias of `GET /health`. Keep it if you touch routes.

## When the API changes

Update the handler, `api/openapi.yaml`, and the matching Bruno request together. Cover the new behavior in `internal/server/server_test.go` or `internal/storage/disk_test.go` using `httptest` and `t.TempDir()`. Run `make check` before finishing.

JSON errors stay `{"error":"<message>"}`. Upload success stays `201` with `{"name","size"}`.
