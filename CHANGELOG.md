# Changelog

All notable changes are listed here. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).
zbxctl is `0.x`: the command line and JSON shapes can still change between releases while support for newer
Zabbix versions (8.x) is worked out.

0.1.0 is the first release. `v0.1.0-rc.1` was its release candidate; the release notes are taken from this
file (`scripts/release-notes.sh`).

## [Unreleased]

## [0.5.0] - 2026-12-23

### BEHAVIOR CHANGE: `ZBXCTL_URL` no longer receives credentials from the config file

- Security: when `ZBXCTL_URL` points somewhere other than the context's `url`, and the token or password would come
  from the config file, the command is now refused instead of sending them there. Give the credential for that host in
  the environment too (`ZBXCTL_API_TOKEN`, or `ZBXCTL_USERNAME` and `ZBXCTL_PASSWORD`). Using your own token against
  the context's own url works as before. The case of the host and an explicit default port do not make a url differ.

## [0.4.0] - 2026-12-22

### BEHAVIOR CHANGE: `state prune` and `upgrade` run by default

- `zbxctl state prune` deletes the before-state files it selects without `--apply`, like every other change
  (it deletes audit files, so look first with `--dry-run`). A context pinned to preview (`mode: dry-run`)
  previews it; `--apply` deletes on such a context.
- `zbxctl upgrade` installs the latest release without a confirmation or `--apply` (as awxctl does): saying
  "upgrade" is the decision. The signature, checksum, downgrade and start-check protections are unchanged.
  `zbxctl upgrade --check` (or `--dry-run`) only looks. `--apply` and `--yes` are still accepted and change nothing.

### Added
- `--check` is an alias for `--dry-run` on every command.

### Fixed
- A build from a commit after a release (`git describe`, like `0.3.0-3-gabc1234`) counts as newer than that
  release when `upgrade` compares versions.

## [0.3.0] - 2026-12-18

### BEHAVIOR CHANGE: changing commands now run by default

Before 0.3.0 every changing command (`create`, `update`, `delete`, `enable`, `disable`, `acknowledge`,
`suppress`, `tag`, `set macro`, `maintenance`, `import`, `api call` with a changing method, and the
rest) was a dry run until you added `--apply`. **From 0.3.0 they run.** Scripts and habits that relied on
the dry-run default to preview a change must now say `--dry-run`.

- `--dry-run` previews one call and sends nothing, even on a context that runs.
- `--apply` (and `-y`/`--yes`) is still accepted and runs one call, even on a context pinned to
  preview. It is no longer needed. Given together with `--dry-run`, `--dry-run` wins (it is no longer
  a usage error).
- The context's `mode` is the middle step: `dry-run` pins a context to preview (agent contexts, say),
  `apply` or unset runs. The order is the command line, then `ZBXCTL_MODE` and the context, then the
  default (run). `auth status` shows the effective mode.
- Unchanged: the permission tiers (a `readonly` context refuses a change, whether it would run or
  preview); `--expect`; before-state files and verification; `delete user` refusing `Admin`; the
  `run script` allowlist and typed code; `state prune`, which still needs an explicit `--apply` because
  it deletes audit files. The MCP server never applies by mode: a change over MCP is a dry run unless the
  call says `apply`, and only with `--allow-writes`.
- `zbxctl upgrade` still asks for confirmation unless `--yes` is given.

## [0.2.1] - 2026-12-18

### Added
- Zabbix 8.0 is now the tested version (7.4 stays the minimum).

### Fixed
- `get history` on Zabbix 8.0 no longer cuts binary and JSON values to 64 KiB: it asks for the full
  value (only for those two value types and only on 8.0 and newer).
- `auth check` says "this token has no API access" when Zabbix refuses the role's API access (the
  default for new roles on 8.0), and `auth status` shows `api_access`.
- The `llm` example no longer uses `host.massupdate`, which 8.0 removed.

### Changed
- Dependencies brought current (go-pretty 6.9.6, pflag 1.1.0, x/sync, x/sys, x/text and the rest);
  no known vulnerabilities in them.

## [0.2.0] - 2026-11-21

### Added
- `config init`: writes a starting config file (mode 0600) with one context; the token comes
  from standard input, never from a flag, and an existing file is never overwritten.
  `config path` prints where the file is looked for.

### Changed
- One object shown as a table (`get host`, `get template`, `get user` with `-o table`) is
  printed down the page, one field a line, instead of as one very wide row. JSON, JSONL and CSV
  are unchanged.

### Fixed
- A command started by the MCP server no longer applies a change because the context or the
  environment says `mode: apply`.

## [0.1.6] - 2026-11-17

### Changed
- A binary made with `go install github.com/mwtrigg/zbxctl/cmd/zbxctl@<version>` reports that version instead of `dev`.
- README: installing with eget or `go install`.

## [0.1.5] - 2026-11-17

### Added
- `zbxctl demo`: a made-up Zabbix API on localhost, built into the binary, to try zbxctl without a server.
  It is not offered over MCP.
- The README picture is now an animation of zbxctl's real output against that demo (`docs/zbxctl.gif`, with a
  still in `docs/zbxctl.png`); it replaces the drawn illustration.

### Changed
- No "plain http://" warning for a server on this machine (localhost).

## [0.1.4] - 2026-11-11

### Added
- `ZBXCTL_OUTPUT` and a per-context `output:` setting choose the default output format (json, jsonl, table,
  csv). `--output` still wins; the MCP server always uses JSON.

## [0.1.3] - 2026-11-11

### Security
- Releases are built with the newest Go 1.26 patch release. The 0.1.2 binaries were built with Go 1.26.10, which has
  a vulnerability in `net/http` (GO-2026-6859, fixed in Go 1.26.11); this release is built with the fixed toolchain.

### Changed
- The CI and release workflows ask for the newest Go patch release instead of the one cached on the build machine,
  so the vulnerability check and the release do not lag behind a security fix.

## [0.1.2] - 2026-11-10

### Changed
- `zbxctl upgrade` removes the previous binary once the new one has started and answered (it used to leave `zbxctl.old`
  behind); if the new binary does not run, the old one is put back. `--keep-old` keeps the old one.
- Docs: the release environment holds the signing key and accepts only `v*` tags, but requires no reviewer; the
  controls are the verify job, the tag-on-main check and the tag ruleset (CONTRIBUTING.md, SECURITY.md, release.yml).

## [0.1.1] - 2026-11-10

### Fixed
- `update host` prints the host as it is after the change (it showed the old visible name after `--visible-name`).
- zbxctl refuses to keep before-state files in a directory that another user owns or that other users can write to
  (they could delete or replace the records); the directory zbxctl creates itself is private and passes. A symlink is
  judged by its target.
- Table output also escapes bidirectional-text controls and invisible characters (right-to-left override, isolates,
  zero-width space and joiners, byte order mark, line and paragraph separators), not only control characters.

## [0.1.0] - 2026-11-10

### Added
- Reads for hosts, items, triggers, problems, events, history, trends, templates, groups, users, proxies,
  macros, value maps, regular expressions, discovery, the audit log and more; `diagnose host` and
  `diagnose trigger`; `backtest` for replaying an alert condition over history or trends.
- Changes for hosts, groups, items, triggers, templates (export, diff, import), maintenance windows, users and
  user groups, macros, value maps, regular expressions and problem events (`acknowledge`, `unacknowledge`,
  `suppress`, `unsuppress`). Every change is a dry run until `--apply`; bulk changes check all targets first,
  support `--expect` and `--id-file`, save a before-state file, and verify the result.
- `state list|show|prune` for the before-state files, which double as an audit trail; every target records its
  outcome (applied, failed, or unknown when a timeout or 502/503/504 hid the answer, exit 7).
- The before-state files are pruned automatically: zbxctl keeps the newest **200** (`state_keep`, `ZBXCTL_STATE_KEEP`,
  `--state-keep`; `0` keeps everything), after a write's outcome is known, never the record of an unresolved one.
- A connection can apply changes by default: `mode: apply` in the config or `ZBXCTL_MODE=apply`. `--dry-run`
  previews a single command. The MCP server ignores this setting.
- `api call` as an escape hatch (reads with secrets masked; admin-class writes need `api_call_admin`),
  `llm capabilities` for agents, and `zbxctl mcp`, an MCP server.
- `zbxctl auth check` compares the permission tier you declared with the role and rules of the token's user in
  Zabbix (no change is made) and exits 8 with the reasons when the tier is stronger than what the server enforces
  (configuration changes, script execution, problem actions, API methods beyond reads for a readonly tier).
- Detection of the Zabbix version (7.4 and newer are supported) with an optional per-connection pin.
- Signed releases for Linux, macOS and Windows on amd64 and arm64, with checksums, SBOMs and a verifying
  `zbxctl upgrade` (the version is part of the signed archive name, so an old release cannot pass as a new one).

### Guardrails
zbxctl is a guardrail, not a security boundary: real enforcement is a least-privilege Zabbix token (see the README).
- Permission tiers fail closed: an unknown tier, a context that is not in the file, and an unknown config key are
  errors; a connection with no `permissions` set is `readonly` (`permissions: write` or `ZBXCTL_PERMISSIONS=write`
  allows changes).
- MCP: an agent's arguments are positional values only (they cannot turn into flags), the server pins its context
  when it starts, offers no file-path, `api call`, `run script` or `state prune` tools, never prunes the audit trail (an MCP-only installation keeps adding state files until a person runs a CLI write or `state prune`)
  and marks results as untrusted data.
- `run script` is opt-in per context, needs the operator tier, and its allowlist entries are pinned to the script's name, type, scope, execution
  target, command, parameters, user, auth type, port and timeout (`name@sha256:<hash>`); the typed confirmation stops accidents, not a program running as you.
- Table output shows control characters as visible escapes; exports are written 0600; warnings for a plain `http://`
  URL and for a world-readable config file that holds credentials.

### Behaviour worth knowing
- `update host --remove-template` only unlinks; `--clear-template` also deletes the items, triggers, graphs and
  history the template gave the host, and says so.
- Lists say when they reached the limit (`meta.limit_reached`); `--limit -1` returns everything.
- All-digit host and template names are looked up by ID and by name; an ambiguity asks for `id:N` or `name:N`.
- Exit codes: 4 connection (including a 404, a 5xx or a non-API answer), 5 usage, 7 unknown outcome, 8 permission.
