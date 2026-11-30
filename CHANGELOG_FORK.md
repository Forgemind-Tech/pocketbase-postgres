# Fork changelog

Changes specific to this PostgreSQL fork, and a record of what was taken from
each upstream release.

`CHANGELOG.md` is kept **byte-identical to upstream** so that pulling upstream
changes never conflicts there — fork notes belong here instead.

See [POSTGRES.md](POSTGRES.md) for how the port actually works.

---

## Upstream merges

### v0.40.6 — partially merged, and upstream has left GitHub

**Upstream moved off GitHub with this release.** Their README now reads
"The repo has moved to https://ganigeorgiev.com/pocketbase/pocketbase", and the
v0.40.6 changelog calls it "most likely the last release here on GitHub".

The new host answers HTTP 200 but is **not a git endpoint** - `git ls-remote`
fails with "is this a git repository?" - so the `upstream` remote still holds
everything up to v0.40.6 and will simply go quiet after it. There is nothing to
track until upstream publishes again, so no tracking strategy is committed to
here; it has to be worked out before the next upstream release.

**Taken**

- **Go 1.27.3.** Upstream raised the minimum for a certificate verification fix
  following the eMudhra CA compromise, and advised refreshing `ca-certificates`
  as well - so all four pinned base images were refreshed in the same change.
- Thumbnail OOM guard: the source image is rejected above a total pixel count,
  default 262144000, overridable with `PB_THUMBS_MAX_SOURCE_PIXELS`. Thumbnail
  generation stays a likely OOM source upstream too; this only reduces the risk.
  The same commit stops ignoring the error from two `Seek` calls.
- fileblob bucket-escape checks (`isEscapingPath`) in the local storage driver.
- goja nil-map workaround in `plugins/jsvm/binds.go` (dop251/goja#822).
- `golang.org/x/*` and goja bumps; the block now matches upstream exactly.
- `ui/**` matches upstream v0.40.6 exactly.

**Deliberately not taken**

- **Upstream's switch to `plugins/update`.** v0.40.6 deprecates `ghupdate` and
  registers a new updater pointed at `https://ganigeorgiev.com`. This fork keeps
  `ghupdate` with `Owner: Forgemind-Tech`: its releases are GitHub releases, and
  the replacement speaks a host API this fork does not publish to. Adopting the
  switch would send users of `pocketbase update` to the upstream host, looking
  for upstream SQLite builds.
- The four `plugins/update/*` files. Dead code here, and an unused updater
  aimed at a third-party host is not worth shipping.
- Upstream's `ghupdate` deprecation comment, which states it is replaced by the
  new plugin. That is false in this fork, where it is the primary mechanism, so
  a fork note explaining why it is kept was written instead.
- `CHANGELOG_16_22.md`, not present here.
- `modernc.org/sqlite`: nothing to skip this time - upstream bumped it to 1.61.0
  and reverted it in the same release after finding a bug.

Only two files collided, and they were exactly the two above.

---

### v0.40.2 - v0.40.5 — partially merged

Four upstream patch releases, mostly fallout from the json/v2 migration plus a
Go toolchain security bump. 39 Go files, against 148 for v0.40.0.

**Taken**

- **Go 1.27.2.** Upstream raised the minimum for `net/http` security fixes and
  noted that one is a DoS that can affect PocketBase applications. The builder
  image was pinned to a Go 1.27.0 digest, so this needed a deliberate digest
  refresh - pinning means security updates never arrive on their own. All four
  pinned bases (golang, alpine, postgres, postgres-alpine) were refreshed.
- Migration deadlock fix when a logs write runs during a migration (#7836),
  including the new `logger.BlockKey` and the restructured log-write loop.
- `ClearBootstrap()` / `OnBootstrapClear()`. `ResetBootstrapState()` remains as
  a deprecated alias, so the fork's existing call sites are unaffected.
- Nested self-referenced cascade delete fix, and its `SELECT id` projection.
- `json` field validator now checks json/v2 semantics; record marshalling allows
  duplicate keys for compliance with data written under json/v1.
- Stricter CORS wildcard subdomain checks.
- Index parsing: indexes with no name, and the multiline-column fix.
- Single-pass filter param replacement, and an error when a param fallback
  fails to serialise.
- `routine.SafeWrap` panic stack traces; body-limit short-circuit; `ui/**` and
  `CHANGELOG.md` match upstream v0.40.5 exactly.

**Adapted, not taken verbatim**

- **`geoDistance()` arccosine clamping.** Upstream wraps the expression in
  SQLite's two-argument `min()`/`max()`. In Postgres those are aggregates, so
  the scalar `LEAST()`/`GREATEST()` are required. Verified against a live
  server:

  | SQL | Postgres |
  | --- | --- |
  | `acos(min(1, max(-1, x)))` | `ERROR: function max(integer, numeric) does not exist` |
  | `acos(LEAST(1, GREATEST(-1, x)))` | works |
  | `acos(1.0002)` unclamped | `ERROR: input is out of range` |

  The bug upstream fixed is worse here than there: SQLite returns NULL for an
  out-of-domain arccosine, Postgres raises a hard error that fails the whole
  query. Taking the fix verbatim would have broken every `geoDistance()` filter.
- `tools/dbutils/index.go`: upstream's leading `\s*` and multiline-column fixes
  were adopted, but `\s*where` is kept over upstream's `\s+where` - `)WHERE x`
  with no space is valid SQL a user can type in the dashboard index editor. The
  fork's `USING <method>` support is retained for parsing `pg_indexes.indexdef`.

**Deliberately not taken**

- `modernc.org/sqlite` 1.58-1.60.1.
- `modernc_versions_check.go`, still deleted.
- `CHANGELOG_16_22.md`; the one-sentence rewordings in upstream's
  `.github/SECURITY.md` and `CONTRIBUTING.md`, both of which are forked here to
  point at this repository.

**Note on method, and a gap it exposed**

The 17 colliding files were merged with `git merge-file` three-way against the
v0.40.1 base rather than hand-patched; 12 merged clean. Hand-patching
`core/base.go` - 119 lines changed upstream, 194 by the fork - would have been
guesswork.

That also surfaced a gap left by the previous merge: upstream's deliberately
invalid-UTF-8 test input in `TestRecordPublicExportAndMarshalJSON`, added in
v0.40.0, had never reached this fork, because that file was hand-merged and the
fork's side was kept. `git log -S` confirms it was never present. The test is
pure in-memory marshalling, so it is safe on Postgres, and upstream's file was
taken wholesale with only the Postgres SQL expectations re-applied. The fork now
actually exercises the `AllowInvalidUTF8` behaviour it ships.

---

### v0.40.0 / v0.40.1 — partially merged

Upstream's biggest change in years: the migration to `encoding/json/v2` and a
minimum Go of 1.27.0, touching 148 Go files.

**Taken**

- `encoding/json/v2` throughout, and Go 1.27. Not optional - 120 upstream files
  import it, interleaved with everything else in the release.
- `DELETE /api/logs` and the new `maxDataSize` log setting. The endpoint calls
  `AuxVacuum()`, which this fork had already adapted to Postgres, so it needed
  no changes.
- `Record.GetInt64()`, `Store.Keys()`, `filesystem.NewWriter()` and the
  `OnNewWriter`/`OnDelete` filesystem hooks.
- `Cross-Origin-Opener-Policy: same-origin` in the default security headers.
- Console command errors now propagate a non-zero exit status. Previously
  `pocketbase <unknown-command>` exited 0; it now exits 1. Every other failing
  case already exited non-zero, so this is narrower than upstream's warning
  suggests - `./pocketbase x && y` is the only pattern affected.
- `ui/**` matches upstream v0.40.1 exactly.

**Deliberately not taken**

- `modernc.org/sqlite` 1.57.0 and the `_defensive=1` DSN pragma. The pragma is
  the *entire* upstream change to `core/db_connect.go`.
- `core/backup.go`, `core/backup_create.go` and the rest of upstream's backup
  restructure (`base_backup.go` -> `backup_restore.go`). Their headline fix,
  "backups no longer transaction lock the database", solves a SQLite problem
  this fork already solves differently with `pg_dump` and deferred deletion.
- The `dataDBFilename`/`auxDBFilename` constants - SQLite paths only.
- `modernc_versions_check.go`, still deleted.
- `CHANGELOG_16_22.md`, `CHANGELOG_08_15.md`, `CHANGELOG_23_39.md` - not in this fork.
- Upstream's `tests/app.go` addition, which is 100% commented-out code.

**Behaviour changes worth knowing about**

All three come from json/v2 and are silent - the code compiles either way.

1. **API responses are no longer HTML-escaped.** A `<` in stored data used to
   come back as `\u003c`; it now comes back as `<`. Same for `>` and `&`. Still
   valid JSON, but it matters to anything doing naive string matching on the
   escaped form, or embedding a response into HTML without escaping.
2. **Empty arrays serialise as `[]`, not `null`.** `oauth2.providers`,
   `passwordAuth.identityFields`, `exceptDomains` and `onlyDomains` all changed.
3. **Empty maps serialise as `{}`, not `null`.** Seen on the mailer message's
   `attachments` and `inlineAttachments`.

Five tests failed on the first full run for the first two reasons and were
updated to match upstream's own new expectations.

The third only appeared after the fork's own test files were moved onto the v2
path. Go 1.27 keeps the **old** v1 semantics for `encoding/json`, so a test that
builds its expected value with v1 while the code under test emits v2 can pass
for the wrong reason. Fourteen test files were still importing v1; aligning them
with upstream is what surfaced the nil-map change.

`core/json_v2_postgres_test.go` was added to pin the JSON behaviour at the
storage boundary: this fork stores JSON in Postgres `JSONB`, so values make a
round trip through the driver and the server's JSON parser that upstream never
exercises. It covers unicode, HTML characters, escapes, deep nesting, big
integers and empty containers.

**Pre-existing bugs found while testing**

Two filter failures were found while verifying this merge, both confirmed
pre-existing by reproducing them on the published `v0.40.1-pg.1`:
`operator does not exist: jsonb ~~* text` when filtering a multi-value field,
and `function radians(text) does not exist` for `geoDistance()` over a geoPoint
field. Both are now fixed - see "Postgres type casts in filters" below.

---

### v0.39.11 — partially merged

Upstream changed **no Go source at all** in this release; it is entirely UI,
dependency bumps and changelog.

**Taken**

- `ui/**`: "API preview" example fixes, sortable `dragend` handling, ESC to
  escape the TAB trap on rule fields, duplicated collections can edit the
  target of their relation fields, shablon update. `ui/dist` matches upstream
  v0.39.11 exactly.
- `go.mod` / `go.sum`: `golang.org/x/crypto` v0.55.0, `x/net` v0.58.0,
  `x/mod` v0.40.0, `x/tools` v0.49.0. The `golang.org/x/*` block now matches
  upstream v0.39.11 exactly — `x/image` v0.45.0 and `x/text` v0.41.0 were
  already here, bumped ahead of upstream to clear a container-scan CVE.
- `.github/workflows/release.yaml`: min Go for `actions/setup-go`
  1.26.5 → 1.26.6, for the Go 1.26.6 security fixes.

**Deliberately not taken**

- `modernc_versions_check.go`: deleted by the port.
- `CHANGELOG_16_22.md`: not present in this fork.

**Note on the merge itself**

`git merge v0.39.11` is not usable here. v0.39.10 was applied as a
cherry-picked diff rather than a merge commit, so `git merge-base` resolves
back past it and git re-proposes the whole v0.39.9..v0.39.11 span — 23
conflicts, most of them rename/rename on `ui/dist` bundles whose content
hashes changed on both sides. Apply the `v0.39.10..v0.39.11` diff per path
instead, as below.

### v0.39.10 — partially merged

Cherry-picked rather than merged wholesale.

**Taken**

- `pocketbase.go`: replaced the two `routine.FireAndForget` shutdown goroutines
  with plain `go func()`. The then-unused `tools/routine` import was dropped —
  upstream still needs it for the modernc SQLite deps check, which this fork
  does not have, so the patch applied cleanly but did not compile until the
  import was removed.
- `core/field_file.go`: guard against nil `*filesystem.File` values in
  `toSliceValue`, plus the accompanying test cases.
- `ui/**`: dashboard updates (logs chart and list). `ui/dist` matches upstream
  v0.39.10 exactly.

**Deliberately not taken**

- `go.mod` / `go.sum`: `modernc.org/sqlite` v1.54 → v1.55. This fork has no
  SQLite dependency and the bump would reintroduce one.
- `modernc_versions_check.go`: deleted by the port.
- `CHANGELOG_16_22.md`: not present in this fork.

---

## Fork changes

### Security divergences from upstream

Two deliberate departures, both found by scanning the published
`v0.40.6-pg.1` image. Neither comes from upstream, and neither should be
reverted to match it.

**`golang.org/x/net` is held one release ahead.** Upstream v0.40.6 pins
v0.61.0; this fork requires v0.62.0, which carries the fix for
CVE-2026-78661 (HIGH), a denial of service in the `x/net/html` parser. It is
reachable here rather than theoretical: `html.Parse` runs over stored record
content through the `excerpt()` field modifier in `tools/picker`, so any user
who can write a text field can reach it, and over templates in `tools/mailer`.
The same x/net release fixes CVE-2026-97045, an XSS in the renderer, which is
*not* reachable - `html.Render` is never called anywhere in the tree. This is
the only place `golang.org/x/*` diverges from upstream; the rest of that block
still matches v0.40.6 exactly.

**The runtime image upgrades its base packages.** The Alpine rootfs ships its
own `zlib`, `musl`, `busybox`, `libcrypto3` and so on, and `apk add` leaves an
already-installed package alone when it already satisfies the constraint - so
`zlib` stayed at the rootfs version while a fixed `1.4-r0` sat in the repo
(CVE-2026-4738, MEDIUM). Refreshing the pinned alpine digest is not a fix
either: the current `3.24` rootfs carries an *older* zlib than the pin does.
Both Dockerfiles therefore run `apk upgrade --no-cache` before `apk add`.

Known and accepted: CVE-2023-36308 (LOW) in `github.com/disintegration/imaging`
v1.6.2, a panic on a crafted image, reachable through the thumbnail path. There
is no fixed release, and the dependency is upstream's. v0.40.6's source-pixel
guard addresses an adjacent risk (OOM), not this panic.

Scanning is not automated - `trivy image <ref>` is what found all of the above.
Note that the base-package gap is invisible to any check that only reads the
packages the Dockerfile names.

### Postgres type casts in filters

Postgres is strictly typed where SQLite is not, and this fork stores several
field types in `jsonb` columns that upstream keeps as `TEXT`:
`json`, `geoPoint`, and the multi-value forms of `select`, `relation` and
`file`. Extracting from `jsonb` yields `text`, and Postgres will not implicitly
cast it, so SQL that expected another type failed outright.

Two user-visible filter bugs came from that, both fixed:

- **`geoDistance()` over a geoPoint field** produced `radians(text)` and failed
  with `function radians(text) does not exist`. The token function now coerces
  its arguments through `NumericOperand`, which wraps a json extraction in a
  guarded numeric cast. A non-numeric value yields NULL rather than an error,
  matching SQLite, where such a value simply did not match.
- **Comparing a multi-value field** produced `[[table.tags]] ILIKE $1` against a
  `jsonb` column and failed with `operator does not exist: jsonb ~~* text`.
  Every jsonb-backed field now resolves to a text extraction, not just
  `FieldTypeJSON`, which restores upstream's behaviour of matching against the
  serialized json. `tags = 'a'` was broken the same way and is fixed with it.

Whether a field is jsonb-backed is read from its own `ColumnType`, so a future
jsonb field type is covered without touching the resolver. Single-value
`select`/`relation`/`file` stay `TEXT` and are deliberately left unwrapped.

`ResolverResult.Numeric` was added as part of this. The text/numeric decision is
made by looking for `#>>` in the identifier, and an expression that merely
*contains* an extraction - `geoDistance()` over a geoPoint field - is already a
number; casting it again emitted a regex test against a double and failed with
`operator does not exist: double precision ~ unknown`. The flag lets such an
expression opt out.

Two behaviours are intentionally unchanged: `:each` keeps its all-of (`=`) and
any-of (`?=`) element semantics, and json path comparisons keep the existing
numeric coercion. One small divergence from upstream is unavoidable: `jsonb`
normalizes its text form, so a serialized array reads `["a", "c"]` where SQLite
stored `["a","c"]`. Only patterns spanning the separator are affected.

See `core/postgres_filter_casts_test.go`.
### Connection pools

Reads and writes use separate pools, sized as a set to fit a stock Postgres
(`max_connections = 100`): 40 data read, 20 data write, 8 aux read, 4 aux write.

The write pool was previously capped at a **single** connection — a SQLite
workaround, since SQLite allows only one writer. On Postgres it served only to
serialise every write in the application. Lifting it took a benchmark of 100
concurrent 20 ms writes from **2.28 s to 142 ms**.

PocketBase now warns at startup if the four pools together exceed what the
server accepts; the previous defaults could open 142 connections against a
100-connection server.

### Backups

- Run `pg_dump` / `psql` instead of copying a database file. The tools do not
  have to be installed on the host: the commands are resolved from
  `PB_PG_DUMP` / `PB_PSQL`, then the database, then `PATH`, then the bundled
  Postgres container.
- Backups **do not block writes**. `pg_dump` reads a consistent MVCC snapshot,
  and file deletions are postponed while a backup runs so the archived files
  cannot lose something the dump still references.

### Connection configuration

Resolves from `--dbUrl`, then `PB_DB_URL`, then `db.json` in the data directory,
then built-in defaults matching the bundled compose file. `db show` / `db set` /
`db test` manage the stored settings and work even when the database is
unreachable, since that is when they are needed.

### Container directory layout

The bundle mounts `pb_data`, `pb_hooks`, `pb_migrations` and `pb_public` as plain
directories next to `compose.yaml`, and runs the app as the host user that owns
them (`PB_UID`/`PB_GID` in `.env`).

Before this, only `pb_data` was mounted, as a named volume, and the other three
did not exist in the image at all. Their defaults are resolved relative to the
data dir (`pb_data/../pb_hooks`) or, for `pb_public`, to the *executable* — which
in the image meant `/usr/local/bin/pb_public`. All three landed on the container's
ephemeral layer, so **the JS hook system was silently unusable**: a missing hooks
directory is not an error (`filesContent` returns an empty map on
`fs.ErrNotExist`), so the plugin loaded, found nothing, and logged nothing.
Anything written there was lost on the next update.

`docker/entrypoint.sh` now names all four directories explicitly rather than
relying on that path arithmetic.

Running as the host user is what makes bind mounts workable on Linux, where a
directory owned by uid 1000 is not writable by the image's `pb` user (101).
`install.sh` derives the ids from the host: the invoking user normally; the
image's own user when installing as root, so the app never runs as root inside
the container; and the same fallback when `id` gives nothing usable, as in Git
Bash on Windows, where the reported uid is derived from a Windows SID. Docker
Desktop on macOS and Windows presents bind mounts as owned by whoever asks, which
is precisely why this is decided from the host rather than by trying it — a wrong
value works there and fails on a server.

`install.sh --update` detects an install still using the named volume and offers
to copy it into `./pb_data` (via `docker cp`, so it works on Windows and the
files land owned by the invoking user). The volume is left in place afterwards.

The database keeps its named volume. Postgres owns that directory's layout and
permissions, there is nothing in it to edit by hand, and bind-mounting it only
invites permission trouble.

One consequence worth knowing: `pb_hooks` is executable code loaded into the
server process, so write access to that directory is equivalent to code execution
inside the container. The container limits still apply, but the hardening no
longer rests on the app's code being fixed at image build time.

### The port itself

Replaced SQLite with PostgreSQL (`pgx/v5`). Data lives in the `public` schema
and logs in `pb_aux`, since Postgres cannot attach a second file the way SQLite
does. Retries are keyed on SQLSTATE, introspection runs against the Postgres
catalogs, and view collections are validated at startup rather than failing
later at runtime.

**Deliberate API breaks:** `strftime` is translated to `to_char` and errors on
unsupported substitutions rather than silently returning different data;
`@rowid` is backed by a real `BIGSERIAL` column; `LIKE` becomes `ILIKE`;
`COLLATE NOCASE` becomes `LOWER()` functional indexes; JSON extraction returns
text.

Removed the SQLite-era migrations (`v0.23_migrate*`, `normalize_indexes`) and
the pure-Go SQLite driver version check, since neither can apply here.
