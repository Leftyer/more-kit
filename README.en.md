<div align="center">

# more-kit

**Go infrastructure for the more family — Less can be more.**

*Device, file, JSON, GOB, encryption, date utilities, generic repository, mapper and the cross-repo sync gate.*

<br>

![go](https://img.shields.io/badge/Go-1.27-00add8)
![module](https://img.shields.io/badge/module-github.com%2FLeftyer%2Fmore--kit-00add8)
![license](https://img.shields.io/badge/license-MIT-green)

</div>

---

## 1. What this is

`more-kit` is the Go foundation every repository in the family depends on: machine and file helpers, encryption, date utilities, the generic repository, the mapper and the cross-repo gate all live here; no business code ever does.

One line: **more-kit — kernel foundation — Tower-Bearing Arhat (Suvinda): holding one tower that carries every floor above.**

- **One main module, several packages**: `github.com/Leftyer/more-kit`, with `shell` and `http` tagged independently
- **No business concepts**: only reusable capability; nothing `more*`-specific sinks down here
- **Provable from the CLI**: every capability domain has a `morekit` subcommand you can run right after a change

## 2. Install

```bash
go install github.com/Leftyer/more-kit@latest
morekit -v
```

Library usage:

```go
import "github.com/Leftyer/more-kit/pkg/morekit"
```

## 3. Subpackages

| Package | Purpose |
| --- | --- |
| `morekit` | Device, folder, file, JSON, GOB, encryption, utility and date helpers |
| `kitrepository` | Generic `BaseRepo` covering `GetSingle` / `GetList` / `GetCount` / `GetPage` with sort field and sort type |
| `kitexport` | Export helpers shared by plugins |
| `kitllm` | Model provider clients and streaming |
| `shell` (submodule) | Shared Wails shell: `moreshell.Run`, `StandardServices`, stores and layouts |
| `http` (submodule) | Shared HTTP layer for the web side |
| `tools/check-sync.ps1` | The gate: single database, comments, dates, versions, naming |

## 4. CLI

| Command | Description |
| --- | --- |
| `version` | show version (`-v` / `-version`) |
| `device` | platform, CPU, memory, disk, IP and MAC helpers |
| `folder` | copy, clear and existence checks |
| `file` | read, write, copy, stream read, safe names, upload |
| `json` / `gob` | JSON and GOB read/write |
| `encryption` | MD5 / SHA / HMAC, AES-GCM, AES-CBC, DES, Base64, URL, RSA, Argon2id, Bcrypt |
| `utility` | MD5 digest, AppData path, version compare |
| `date` | day formatting |
| `mapper` | DTO ↔ DB struct mapping demo (`-single` / `-batch`) |
| `repository` | generic `BaseRepo` full-CRUD demo on a temp SQLite |
| `kitrepo` | built-in repository demo over the sys and approval tables |

```bash
morekit -h
morekit repository
morekit kitrepo
morekit mapper -batch
```

## 5. Gate

```powershell
pwsh -File more-kit\tools\check-sync.ps1                # default scope
pwsh -File more-kit\tools\check-sync.ps1 -IncludeLibs   # include L2 / L3 repositories
```

It asserts: single database per host with `DBManager` as the only handle, one `InitConfig` per repository, comment style (no `//` outside legal directives), date sentinels, `latest` dependency specs, `@leftyer/ui` version parity with `more-ui`, and naming of `ProductName` / `UniqueID`.

## 6. Conventions

- `/** */` only; `//` limited to `//go:embed`, `//go:build`, `// indirect`
- No author/date suffix in comments: a comment ends with the responsibility text, never `by:... dt:...`
- Comments never repeat the identifier name; `=====` section comments carry no signature
- Every public API is documented, or it does not ship
- SQL must run identically on PostgreSQL and SQLite: no `NOW()`, no default-value constraints

## 7. Known pitfalls

- **`shell` and `http` are separate modules**: tag them as `shell/vX.Y.Z` and `http/vX.Y.Z`, or `go get` fails
- **Release order is fixed**: kit → api → web → ui → hosts; skipping breaks `go.sum`
- **Do not run `swag init`** downstream: generated CRUD routes get wiped

## Naming and release

| Item | Value |
| --- | --- |
| Module | `github.com/Leftyer/more-kit` (a library, no exe; sample entries live in `cmd\`) |
| Submodules | `github.com/Leftyer/more-kit/http`, `github.com/Leftyer/more-kit/shell` |
| Tags | main module `vX.Y.Z`; submodules carry their directory prefix: `http/vX.Y.Z`, `shell/vX.Y.Z` |

```bash
go build ./... && go vet ./... && gofmt -l .      # build and format gate
set CGO_ENABLED=1 & go test ./...                 # full test suite
GOWORK=off go build ./http/... ./shell/...        # build the submodules alone

git tag -a v0.3.0 -m "Release v0.3.0"             # tag a release
git push origin v0.3.0                            # push the tag: origin fans out to GitHub and Gitee
git tag -a http/v0.3.0 -m "Release http v0.3.0"   # submodule tags always carry the directory prefix
git push origin http/v0.3.0
```