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
pwsh -File more-kit\tools\audit-usage.ps1               # five-source symbol audit -> report/more-kit-usage-audit.md
```

It asserts: single database per host with `DBManager` as the only handle, one `InitConfig` per repository, comment style (no `//` outside legal directives), date sentinels, `latest` dependency specs, `@leftyer/ui` version parity with `more-ui`, and naming of `ProductName` / `UniqueID`.

## 6. Conventions

- `/** */` only; `//` limited to `//go:embed`, `//go:build`, `// indirect`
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

GOWORK=off go get github.com/Leftyer/more-kit@v0.3.0   # after release: shell must track the current tag
GOWORK=off go mod tidy                                 # otherwise tidy -diff and check-sync go red
git -C shell commit -am "chore: shell align v0.3.0"
```

## Changelog

### v0.7.37

A pure structural pass. **No exported symbol removed, no comment form changed (`/** … by:Leftyer dt:… */`), no host call site touched**; shipped as five feature commits (G0–G4) plus two closing commits (style, docs), gates green after each.

| Location | Change | Host impact |
| ---- | ---- | ---- |
| `.gitattributes` | LF pinning extended from `*.go` to `go.mod`/`go.sum`/`yml`/`yaml`/`md`/`ps1`/`sh` plus the file itself, silencing cross-machine `LF will be replaced by CRLF` | None |
| `internal/kitrepository/crud.go` | Operator back-fill of six `EnrichInfo` functions moved into generic `enrichOperator[T]` (field getter + assign + tag); `dedupNonEmpty` forwarder deleted; the six exported functions become one-line forwarders | Exported signatures unchanged |
| Schema | The three hand-maintained DDL copies in `cmd` and `pkg/unitTest` (14 + 9 + 5 tables) removed in favour of `kitschema.SQL()` with `kitschema.ScopeSys`/`ScopeBiz`; `cmd`'s `kitRepo[T,D]` becomes a type alias of `kitrepository.IBaseRepository[T,D]` so the method set cannot drift | Internal only |
| Test seeding | `designer.sql` enforces stricter `NOT NULL`/`UNIQUE` than the old copies, so a `nextUserPhone()` allocator and seeded `accountpwd` were added instead of reverting; `TestEditSysUserKeepsUnsetFields` now compares against the seed value | Test-only |
| Dead code and syntax | Zero-reference constant `actCodeUpload` removed; `sort.Strings` replaced by `slices.Sort` in `morekit_seed.go`; `SqlQuote` comment corrected to "export-side literal escaping, never for WHERE building" (the old text claimed it was superseded, but `kitexport` still calls it) | None |
| Service boilerplate | 19 `func(items []*Dto) { XxxEnrichInfo(ctx, items) }` closures collapsed into `enrichItems(ctx, XxxEnrichInfo)`; 17 duplicate-check blocks collapsed into `dupGuard` (13 add/key-change sites) and `dupGuardSelf` (4 edit sites excluding self), every business message kept verbatim and `校验list失败：` now has a single source | Response text unchanged character for character |
| Result | `go build`/`go vet`/`gofmt -s -l`/`go test`/`golangci-lint`/`check-sync.ps1` all green; `go build ./...` regression across 19 host repos passes (`gdfkit/build/ios` has no `main` on Windows because of `//go:build ios` — a pre-existing platform difference, identical on both machines); totals **7 commits / 33 files +209 −479** (G0–G4 alone: 31 files +182 −480; `24f1810` style and `d990b08` docs are the closers) | No breaking change |

> Line-count basis (`9772f8d` tree): 25,271 physical lines = 20,860 code + 2,505 blank + 1,906 comment; 22,766 non-blank. State the basis when quoting size.

### v0.7.38

Continuation of the v0.7.37 pass. **No exported symbol, comment form or host call site touched**; three code commits plus one docs commit (four in total), gates green after each.

| Location | Change | Host impact |
| ---- | ---- | ---- |
| `pkg/morekit/morekit_sys_helper.go` | New generic `removeByQuery[T,D]`: list by query → collect primary keys → `BatchRemove`, skipping the delete on an empty list; the five inline copies in `clearRolePermisByActions`/`clearRolePermisByMenus`/`clearUserBindsByOrgs`/`clearUserBindsByUsers`/`clearRoleAssets` collapse to one call each (`clearRoleAssets` from five blocks to two calls) | Internal only |
| Service `else` cleanup | 9 `return`-then-`else`/`else if` sites flattened into sequential checks (`sys_category` 4, `sys_org` 2, `sys_user` 1, `kitfile.IsFolderExist` 1, `kitllm` pull-progress frame 1); `BatchRemoveSysUser` now fills `rootSet` and `found` in a single pass | Response messages unchanged |
| `shell/go.mod` | Main-module dependency aligned from `v0.7.34` to `v0.7.37` (two releases behind); `go build`/`go vet` pass with `GOWORK=off` | Submodule builds against the current main module |
| Result | `go build`/`go vet`/`gofmt -s -l`/`go test`/`golangci-lint`/`check-sync.ps1` all green; `go build ./...` regression across 19 host repos passes (`gdfkit/build/ios` same pre-existing platform difference); totals **three code commits plus one docs commit / 12 files +95 −109** (anchored at release point `c52bbd8`) | No breaking change |

> Post-release cleanup (after `c52bbd8`, tag `v0.7.38` untouched): `shell/go.mod` aligned to the current tag `v0.7.38`; `tools/check-sync.ps1` covers the `go mod tidy -diff` blind spot (five hosts + `more-stocker` + `http`/`shell`, always `GOWORK=off`) and fails fast on pwsh below 7; the `shell` step in `.workflow/ci.yml` now runs `gofmt` and `tidy -diff`; `more-stocker` gained `.gitattributes` forcing LF (it was the only CRLF repo in the ecosystem, so `tidy -diff` always went red).

### v0.7.36

RBAC engine moved down to `internal/kitauthz`: the decision logic and both caches now live in the internal package while `pkg/morekit` keeps same-name forwarders. **No exported symbol removed, no comment form changed**, hosts need no edits.

| Location | Change | Host impact |
| ---- | ---- | ---- |
| New `internal/kitauthz` | Single sources `PermisItem`, `AdminRoleCodes`, `RootAccountType` plus `IsAdminRole` (exact) / `IsProtectedRole` (trim + lower), `IsRootUser`, `IsRootRoles`, `PermisCacheTTL`/`InvalidatePermisCache`/`ItemsCached`, `PermisDictTTL`/`InvalidatePermisDict`/`LoadPermisDict`, `Items`, `ActCodeView`, `RequireRootOrSystem`, `PermisMatched`, `RequirePermis`, `HasPermis`, `RequireReadPermis`, `RequireActionCode` | Hosts never import internal packages, no visible change |
| Facade becomes forwarders | Engine block in `morekit_service_sys_role_permis.go` replaced by same-name forwarders; `PermisItem` becomes a type alias; `actCodeView` points at `kitauthz.ActCodeView` | Call sites untouched, `PermisItem` shape unchanged |
| Dependency decoupling | The internal package takes `kitauthz.Logger` and `kitauthz.RoleIDs` as injections wired in the facade `init`, so `internal` never depends on `pkg` | None |
| Set consolidation | Facade `rootRoleCodes` deleted; `isRoot` forwards to `kitauthz.IsRootRoles`, `isRootUser` to `kitauthz.IsRootUser`, `rootAccountType` becomes an alias of `kitauthz.RootAccountType`, `EnsureRoleMenuGrants` uses `kitauthz.IsProtectedRole` | Matching semantics (exact / trim+lower) preserved item by item |
| Gate sync | `tools/check-sync.ps1` short-circuit assertion now reads `internal/kitauthz/kitauthz.go` | None |
| Result | `go build`/`go vet`/`gofmt -s -l`/`go test` (`pkg/unitTest` 6.4s)/`golangci-lint` (0 issues)/`check-sync.ps1` (0 failures) all green; `go build ./...` regression across 19 host repos passes | No breaking change |

### v0.7.35

Structure and single-source cleanup only: **no exported symbol was removed and no comment form was changed** (`/** … by:Leftyer dt:… */` and every original `dt` value are preserved).

| Area | Change | Host impact |
| --- | --- | --- |
| `pkg/morekit` file layout | 20 mixed files split along their existing section comments into 32 single-module files (`sys_role` → `sys_role` + `sys_role_permis`, `sys_user` → `sys_user` + `sys_user_org_role`, `biz_approval` → `biz_approval` + `_task` + `_record`, `biz_approval_flow` → `flow` + `flow_node`, `bootstrap` → `bootstrap` + `approval_switch` + `seed`, `sys_category` → `sys_category` + `sys_org`, `file` → `file` + `device`, `global_service` → `global_service` + `sys_helper`, `morekit.go` → core + `api_reply` + `version`) | Package path and exported symbols unchanged; only file locations move |
| Constants | `kitrepository` now owns `MaxPageSize` / `MsgQueryOK` / `ColCTime` as the single source; facade constants and `categoryMaxPageSize` reference them | Values unchanged (`500` / `查询成功` / `ctime`) |
| Failure results | Inline `kitutility.APIResult{Code: 0, …}` in facades now go through `fail(…)`; `DBUpVersion` reuses `Now()` instead of repeating `time.Now().Format(TimeLayout)` | Behaviour identical |
| Dedupe | New generic `kitutility.UniqueNonEmpty[T comparable]`; `kitrepository.dedupNonEmpty` delegates to it with matching semantics (drop empty, keep first order, preallocate) | Internal only, no API change |
| Test file names | 19 camelCase files in `pkg/unitTest` renamed to lower snake case without the `morekit_` prefix (`morekit_DB_test.go` → `db_test.go`), file headers updated | File names only; test functions untouched |
| Usage audit | New `tools/audit-usage.ps1` counts all 1018 exported symbols across five sources (host Go, host TS bindings, `more-api` route registration, `cmd` samples, `pkg/unitTest`) and writes `report/more-kit-usage-audit.md` | Read-only tool; run it before deleting anything |
| Outcome | 116 used by routes, 221 by host Go, 60 by frontend bindings, 492 by unit tests, 4 by samples, 125 unused by hosts — of which 122 are still called inside this repo, leaving only 2 deliberately kept facade helpers | Nothing deleted this round, so no breaking change |
