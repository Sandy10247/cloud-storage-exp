# cloud-storage-exp

Stdlib Go HTTP server that stores and returns files on local disk.

An exploration of how to store files and retrieve them.

## Project Layout

- `cmd/server` — process entry, signal shutdown
- `internal/config` — `ADDR`, `STORAGE_DIR`, `MAX_UPLOAD_BYTES`; build version via ldflags
- `internal/server` — route table and request log
- `internal/handler` — HTTP status and JSON errors
- `internal/storage` — flat directory store; the only package that touches the filesystem
- `api/openapi.yaml` and `bruno/` — the public contract
- `Makefile` — build, test, and Docker targets
- `Dockerfile` — scratch image
- `.github/workflows/daily-upgrade.yml` — daily dependency upgrade
- `AGENTS.md` — agent rules that consume this README

## Repo details

- Module path: `cloud-storage-exp`
- Go: `1.27.5`
- Dependencies: standard library only
- License: Apache 2.0
- GitHub: `Sandy10247/cloud-storage-exp`

## Configuration

`config.Load` requires these environment variables. Empty values are errors.

| Variable | Role | Local `.env` | Container |
| --- | --- | --- | --- |
| `ADDR` | Listen address | `:8080` | `:8080` |
| `STORAGE_DIR` | Object store directory | `data` | `/data` |
| `MAX_UPLOAD_BYTES` | Upload size cap | `33554432` | `33554432` |

Local runs get these from `.env` through the Makefile. The container sets them in the Dockerfile.

Build version is set with `-X cloud-storage-exp/internal/config.Version=...` (see the Makefile `LDFLAGS`). Unset builds report `dev`.

## API

| Method | Path | Purpose |
| --- | --- | --- |
| `POST` | `/upload-file` | Store the multipart field `file` |
| `GET` | `/download-file?name=` | Stream a stored object |
| `GET` | `/health` | Process health |
| `GET` | `/Heath` | Alias of `/health` |
| `GET` | `/version` | Build version |

The contract lives in [`api/openapi.yaml`](api/openapi.yaml). Open the [`bruno/`](bruno/) folder as a collection, or import the OpenAPI file in Bruno.

JSON errors are `{"error":"<message>"}`. A successful upload returns `201` with `{"name","size"}`.

## Run and verify

```sh
make run      # needs .env: ADDR, STORAGE_DIR, MAX_UPLOAD_BYTES
make check    # gofmt -l, go vet, go test
make test
```

Docker:

```sh
make docker-build
make docker-run
```

`make docker-run` publishes the container on `http://localhost:8080`.

## CI

On GitHub, the [Daily dependency upgrade](.github/workflows/daily-upgrade.yml) workflow runs at 09:41 UTC (`make upgrade`, `make test`, opens a PR when `go.mod` changes). Use **Actions → Run workflow** to trigger it manually.
