# zbxctl

**A Zabbix command line built for both people and AI agents.** Predictable subcommands, flat JSON output, structured errors, and a dry run for every change. One static binary, no runtime dependencies.

<p align="center"><img src="docs/zbxctl.gif" alt="zbxctl in a terminal: open problems grouped by alert, why one of them can never recover, then disabling a host as a dry run and for real" width="860"></p>

- **Safe by default.** Reads change nothing. Every write can be previewed with `--dry-run`, a context can be pinned to preview, and bulk writes check the whole target list first, save an audit file, and verify the result.
- **Made for scripts and agents.** JSON by default, flat objects with readable values (`"status": "monitored"`), stable exit codes, and a machine-readable description of every command (`zbxctl llm capabilities`). An MCP server is built in.
- **Answers questions, not just API calls.** `diagnose trigger` explains why a problem is stuck, `get problems --group-by name` collapses alert storms, `backtest` replays an alert idea against your history and tells you how often it would have been right.
- **Zabbix 7.4 and newer.** Detects the server version, or pin it per connection.

## Contents

[Install](#install) · [Quick start](#quick-start) · [Safe by default](#safe-by-default) · [Commands](#commands) · [Recipes](#recipes) · [For agents (llm manifest, MCP)](#for-agents) · [Configuration](#configuration) · [Output and exit codes](#output-and-exit-codes) · [Zabbix versions](#zabbix-versions) · [Development](#development) · [License](#license-and-notices)

## Install

**From a release** (Linux, macOS, Windows; amd64 and arm64): download the archive for your platform from the [Releases](../../releases) page, check it (below), and put `zbxctl` on your `PATH`. Each archive also contains `LICENSE` and `THIRD_PARTY_NOTICES.md`.

**With [eget](https://github.com/zyedidia/eget)** (it picks the archive for your platform and unpacks the binary):

```sh
eget mwtrigg/zbxctl --asset '^sbom' --to ~/.local/bin
```

`--asset '^sbom'` skips the bill-of-materials files that sit next to each archive (without it eget asks which file you mean). eget does not check the release signature: for that, see [Check what you downloaded](#check-what-you-downloaded), or let `zbxctl upgrade` do it from then on.

**With Go** (1.26 or newer), built from the tagged source:

```sh
go install github.com/mwtrigg/zbxctl/cmd/zbxctl@latest
```

**From source** (Go 1.26 or newer):

```sh
git clone https://github.com/mwtrigg/zbxctl
cd zbxctl
make build            # or: CGO_ENABLED=0 go build -o zbxctl ./cmd/zbxctl
```

### Try it without a Zabbix server

zbxctl carries a small made-up Zabbix API, so you can try it before pointing it at anything real:

```sh
zbxctl demo &
export ZBXCTL_URL=http://127.0.0.1:8044 ZBXCTL_API_TOKEN=demo ZBXCTL_PERMISSIONS=write
zbxctl get problems --group-by name -o table
zbxctl diagnose trigger 4741          # a problem that can never recover, and why
zbxctl disable host web-03 --dry-run  # a dry run
zbxctl disable host web-03
```

It keeps changes in memory and answers the calls these commands make, not the whole API. The picture
at the top of this page is zbxctl's real output against it.

### Check what you downloaded

Every release has a `checksums.txt` and a signature of it, `checksums.txt.sig`, made with the project's release key ([`docs/release-signing-key.pub`](docs/release-signing-key.pub)).

```sh
# 1. the signature on the checksums (OpenSSH 8.0 or newer)
echo "zbxctl-release $(cat docs/release-signing-key.pub)" > allowed_signers
ssh-keygen -Y verify -f allowed_signers -I zbxctl-release -n zbxctl-release \
           -s checksums.txt.sig < checksums.txt

# 2. the archive against the checksums
sha256sum --check --ignore-missing checksums.txt
```

Release files also carry GitHub build-provenance attestations, so `gh attestation verify zbxctl_<version>_linux_amd64.tar.gz --repo mwtrigg/zbxctl` proves which workflow and commit built them.

### Updating

`zbxctl upgrade --check` says whether a newer release exists. `zbxctl upgrade` downloads it and installs it only if the signature on `checksums.txt` is valid for the release key built into your copy and the archive matches its checksum. It downloads only from this project's release page, never installs an older version than the one running (the version is part of the signed archive name, so an old release cannot be passed off as a new one), and starts the new binary once to make sure it runs: if it does not, the old one is put back; if it does, the old one is removed (`--keep-old` leaves it next to the new one as `zbxctl.old`; on Windows, where the old file is still running, it may be left in place). If anything cannot be verified it installs nothing.

## Quick start

Create `~/.config/zbxctl/config.yaml` (see [Configuration](#configuration) for everything it can hold):

```yaml
current_context: lab
contexts:
  lab:
    url: https://zabbix.example.com
    api_token: "<your API token>"     # or point ZBXCTL_API_TOKEN at it
    permissions: write                # without this a connection is readonly and changes are refused (exit 8)
```

Then:

```sh
zbxctl auth status                                  # who am I talking to, and is it supported
zbxctl get hosts --group "Linux servers" -o table
zbxctl get problems --severity high --since 24h        # --severity is a minimum
zbxctl diagnose host web-01                         # one call: problems, events, data, broken items
```

## What this protects, and what really enforces access

zbxctl is a **guardrail**, not a security boundary. The dry run, the permission tiers, the audit trail,
the `run script` allowlist and the MCP server's tool list exist to stop mistakes: yours, a script's, an
agent's confused or misled step. They are checked by zbxctl, which runs as your user and reads your config
and token. Anything else that runs as your user (an agent with a shell, a script, `curl`) can skip zbxctl
and call the Zabbix API with the same token. So:

- **Real enforcement is the Zabbix side**: the role and the user group rights of the user the token
  belongs to. Zabbix refuses what that user may not do, whatever client asks.
- **Give agents their own token**, of a user with a **custom User-type role** and user groups that have
  **read-only** access to the host groups it should see. A stock User role is not read-only: it can still
  execute scripts and act on problems (acknowledge, close, suppress, change severity, comment). So make the role
  turn off *Execute scripts* and the problem actions under "Access to actions", and set "Access to API" to an
  **allow list** of the read methods (`*.get`, plus `apiinfo.version` and `user.checkAuthentication`). The API
  allow list is what makes a token read-only at the method level. Keep Admin and Super admin tokens out of any
  context an agent can use. In the config, label that context `permissions: readonly`.
- **A write-capable agent token** (for `--allow-writes`) should deny what it does not need in its role's API
  rules: at least `script.*`, `user.*`, `token.*`, `item.create` and `configuration.import`, since an item with
  a `system.run[...]` key or an imported template runs commands on the monitored hosts.
- **`zbxctl auth check`** reads the token's role and its rules (it changes nothing) and exits 8, with the
  reasons, when the tier you declared is stronger than what Zabbix enforces: for a `readonly` tier, a role that
  can change the configuration (Admin, Super admin), run scripts, acknowledge, close, suppress or comment on
  problems, or call API methods other than reads. It does not read user group rights.

| Zabbix role of the token's user | What Zabbix lets it do | Matching zbxctl tier |
|---|---|---|
| **User** (custom role: no script execution, no problem actions, API allow list `*.get`), groups with read-only rights | read what those groups hold; no changes of any kind | `readonly` |
| **User** (stock role), groups with read-only rights | read what those groups hold; **execute scripts and acknowledge, close, suppress or comment on problems** (the stock role allows these); no configuration changes | `operator` (not `readonly`) |
| **User**, groups with read-write rights | the above, and change the objects of those groups only where the role allows | `operator` |
| **Admin** | change the configuration of the groups it has read-write rights to (hosts, items, triggers, templates it can reach), not users or global settings | `write` |
| **Super admin** | everything, including users, tokens, scripts and settings | `write`, with care |

zbxctl's tier can be *weaker* than the role (a Super admin token in a `readonly` context stops zbxctl from
writing, and only zbxctl) but never stronger: it cannot give a token powers Zabbix has not granted.

## Safe by default

| What you do | What happens |
|---|---|
| Any `get`, `diagnose`, `backtest`, `state`, `diff` | Reads only. Nothing changes. |
| Any command that changes something | It **runs**. Add `--dry-run` to preview it instead: it prints what it would do and exits 0. A connection can be pinned to preview with `mode: dry-run` (below); `--apply` (or `-y`) then runs a single command. |
| A change to several targets | Every target is resolved first, so a typo changes nothing. `--expect N` refuses to run unless exactly N targets resolve. `--id-file` reads targets from a file. |
| A change that runs | Saves a **before-state file** (what was done, what the target looked like before), applies the changes one by one, then re-reads each target to **verify** it. |
| `delete user` | Refuses `Admin` and the user that owns the credentials in use. |
| Secrets | Passwords and secret macro values come from a file or stdin, never a flag; secret values are never printed or saved. |
| `run script` | Opt-in per context (`allowed_scripts`), operator tier, the script pinned to its name, type, scope, where it executes, command, parameters, user, authentication type, port and timeout (`name@sha256:<hash>`; an edited script is refused, and so is one whose *command* uses `{$MACROS}`; fields outside that list, such as group, host access, confirmation text or stored credentials, are not part of the pin), and a one-time code typed at a terminal. It stops accidents and casual automation; **it is not a barrier against a program running as your user**, which can allocate a terminal and type the code back. Do not set `allowed_scripts` on a context an agent can use. The MCP server does not offer it. |

**Run or preview.** Whether a change runs is decided in this order: the command line, then the connection, then the default. `--dry-run` (alias `--check`) previews one command, even where the connection runs changes; `--apply` (or `-y`) runs one command, even where the connection is pinned to preview; given together, `--dry-run` wins. With neither, the connection's `mode` decides: `dry-run` previews (pin the connections an agent uses), `apply` or unset runs, and the default is to run. A command started by the MCP server never applies because of the mode. Everything else still protects you: bulk targets are all resolved first, `--expect` still guards, the before-state file is still saved and the result is still verified, `delete user` still refuses `Admin`, and `run script` still needs its allowlist and confirmation code. `state prune` deletes audit files, so it stays a dry run until an explicit `--apply`. `zbxctl auth status` shows the mode of the connection in use. **The MCP server ignores the mode**: an agent calling it always gets a dry run unless it passes `apply: true`. The write tier is checked either way: a `readonly` connection refuses a change.

Permission tiers cap what a connection may do: `permissions: readonly | operator | write` in the config. A tier includes the ones below it; a misspelt tier is a config error, never full access.

| Tier | Allows |
|---|---|
| `readonly` | every `get`, `diagnose`, `export`, `state list/show`, `api call` for read methods; nothing that changes Zabbix |
| `operator` | the above, plus day-to-day operations: `enable` / `disable` host or trigger, `acknowledge` / `unacknowledge` / `suppress` / `unsuppress`, `maintenance create` / `extend` / `shorten` / `delete`, and `run script` (still behind its pinned allowlist) |
| `write` (never the default: set `permissions: write`) | everything else: create, update and delete hosts, templates, groups, items, triggers, macros, value maps, regular expressions and users, tags, `import`, and `api call` writes |

### The audit trail

Every change that runs saves a before-state file under `~/.local/state/zbxctl/`. Together they are an audit trail of what zbxctl changed, and they give you (or an agent) what is needed to undo a change by hand:

```sh
zbxctl state list --command delete-host     # newest first
zbxctl state show delete-host-20261110T031907Z.json
zbxctl state prune --older-than 90d         # runs; --dry-run (or --check) lists what would go
zbxctl state prune --keep 50                # or: keep only the newest 50
```

There is deliberately no automatic restore: too much can go subtly wrong (a deleted host's history is gone, secret values are never saved, a closed problem cannot be reopened). The table below says how to reverse each kind of change by hand. Turn the files off with `before_state: false` in the config, `ZBXCTL_BEFORE_STATE=false` or `--no-state`; `state_dir` / `ZBXCTL_STATE_DIR` / `--state-dir` choose where they go. zbxctl keeps the newest **200** files and deletes older ones as new ones are written (it says so on stderr when it does); change that with `state_keep` in the config, `ZBXCTL_STATE_KEEP` or `--state-keep`, and use `0` to keep everything. Only files zbxctl wrote are ever touched.

| Change | What the file holds | Undo |
|---|---|---|
| `enable` / `disable` host or trigger | the status before | the opposite command on the same target |
| `acknowledge` / `unacknowledge` | whether it was acknowledged and closed | the opposite verb (a closed problem cannot be reopened) |
| `suppress` / `unsuppress` | the event | the opposite verb (an earlier suppression time is not recorded) |
| `maintenance extend` / `shorten` | the end time before | `maintenance extend --until <the old end>` if it was later, or `maintenance shorten --by <the difference>` if it was earlier |
| `maintenance delete` | name, start, end, hosts, groups | `maintenance create` with those values |
| `update host` | name, description, groups, templates (names and IDs), monitoring source | `update host` with the old values; `--clear-template` also deletes items and history, which no file can bring back |
| `delete host` | groups, templates, tags, macros (secret values excluded), description, monitoring source, and every interface with its type, address, port and SNMP setup (secrets masked) | `create host`, then `update host` and `set macro`; history is gone |
| `delete template` | the full yaml export | save `export_yaml` to a file, then `import template <file>` |
| `import template\|host` | the previous yaml export of every object it changed | import that yaml again (objects the import created are not recorded) |
| `delete group`, `item`, `trigger`, `macro`, `valuemap`, `regexp`, `user`, `usergroup` | the object's fields | the matching `create` / `set` command with those fields |
| `update item`, `trigger`, `group`, `valuemap`, `regexp`, `set macro`, `tag` / `untag host` | the object as it was (a secret macro's value is never returned by Zabbix, so it cannot be saved) | the same `update` / `set` command with the old values |
| `create ...` | what was requested, and the command that undoes it | the `delete` command named in the file |
| `delete lost items\|triggers` | what was deleted | nothing to restore: discovery recreates them if the object comes back |

Do the undo as a dry run first and check it against the file.

## Commands

Everything below changes something unless it is a read, and can be previewed with `--dry-run`. `zbxctl <command> --help` has the flags; `zbxctl llm capabilities` lists them all as JSON.

**Read**

```
get hosts | host | items | latestdata | history | trends | interfaces | macros
get triggers | problems | events | alerts | auditlog
get templates | template | groups | users | user | usergroups | scripts | actions
get proxies | proxy-groups | valuemaps | regexps | discovery | lost items | lost triggers
diagnose host <host>        diagnose trigger <id> | <event> --event
backtest --item <key> --when '<condition>'
auth status | context list | context use <name>
```

**Change** (each runs unless `--dry-run`)

```
enable | disable   host | trigger
acknowledge | unacknowledge | suppress | unsuppress   <event-id>...
maintenance create | extend | shorten | delete
create | update | delete   host | group | item | trigger | valuemap | regexp
create | delete   user | usergroup
set macro | delete macro        (host or --global)
tag host | untag host
update host --proxy <name|none> | --proxy-group <name> | --add-template | --remove-template (unlink; items stay) | --clear-template (unlink and delete what it gave the host)
export | diff | import   template | host
delete template | delete lost items | delete lost triggers
run script <name> --host <host>        (pinned allowlist, operator tier and a typed code; see the note on what that does and does not stop)
api call <method> --params '{...}'     (escape hatch: reads run with secrets masked; writes run unless `--dry-run` or `mode: dry-run`, and writes to these families need `api_call_admin: true`: user, token, script, action, role, usergroup, authentication, userdirectory, mediatype, configuration (import), connector, settings, mfa, housekeeping, proxy, proxygroup, module, item, itemprototype, discoveryrule: true)
```

Handy flags on list commands: `--filter KEY=VALUE`, `--field NAME` (one value per line, for shell use), `-o json|jsonl|table|csv`, `--since 7d` (relative times work everywhere), `--tz America/New_York`.

## Recipes

**Triage a storm of alerts**

```sh
zbxctl get problems --exclude-orphans --group-by name --since 7d -o table
zbxctl diagnose trigger 126 --event      # why is this one still open? can it recover?
```

`--exclude-orphans` drops problems that can never recover (the trigger, host or items behind them are disabled). `--group-by name` collapses the same alert across hosts into one row with a count and the event IDs.

**Change many things safely**

```sh
printf 'web-01\nweb-02\nweb-03\n' > hosts.txt
zbxctl disable host --id-file hosts.txt --expect 3 --dry-run # dry run: shows all three
zbxctl disable host --id-file hosts.txt --expect 3          # saves a before-state file, verifies each
```

**A maintenance window you can stretch**

```sh
zbxctl maintenance create --name "Patching" --host web-01 --duration 2h
zbxctl maintenance extend "Patching" --by 1h
```

**Would this alert have been a good idea?**

```sh
zbxctl backtest --host web-01 --item system.cpu.util --when 'avg(5m)>90' --since 30d \
                --real-problem "CPU is high" --summary
```

Conditions: `last>90`, `avg(5m)>90`, `min(10m)>=80`, `max(1h)<5`, `nodata(10m)`, or an expression that compares items and shares of them, for example a memory-drop rule: `(max(15m) - last) > 10% of last("vm.memory.size[total]") AND last("vm.memory.size[pavailable]") < 50`. With `--real-problem` (or `--real-event`) each fire is judged against real problems on the same host: a true alert with its lead time in minutes, a false alarm, or a problem it missed. `--source trends` replays a year of hourly data.

**History and trends**

```sh
zbxctl get history --host web-01 --item system.cpu.util --since 7d --gaps-over 10m   # silences
zbxctl get trends  --host web-01 --item system.cpu.util --since 365d --rollup day -o csv
```

**Move monitoring, clean up discovery**

```sh
zbxctl update host web-01 --proxy proxy-eu-1
zbxctl get lost items --host web-01
zbxctl delete lost items --host web-01 --expect 3     # only objects discovery has lost
```

## For agents

- **`zbxctl llm capabilities`** prints every command as JSON (flags, examples, output fields, a `dangerous` marker); `zbxctl llm schema <command>` prints one. Neither needs credentials or a network.
- **Output is predictable**: JSON by default; list commands wrap results as `{"data": [...], "meta": {"count": N, "command": "..."}}`; errors go to stderr as `{"error": "...", "kind": "...", "code": N}`.
- **An MCP server is built in.** `zbxctl mcp` serves the commands as [MCP](https://modelcontextprotocol.io) tools over stdio. Each tool call runs zbxctl itself, so the Zabbix URL and token come from your config or environment and never pass through the agent:

  ```json
  {"mcpServers": {"zabbix": {"command": "zbxctl", "args": ["mcp"], "env": {"ZBXCTL_CONTEXT": "lab"}}}}
  ```

  The MCP server is a convenience and a set of guardrails, not an access control (see [What this protects](#what-this-protects-and-what-really-enforces-access)): an agent that can run commands as you can skip it. Use a least-privilege token for the context it uses. By default only commands that cannot change anything are offered. `--allow-writes` adds the write commands, and each is still a dry run until the call passes `apply: true` (even if your config says `mode: apply`). Never offered: `run script`, `api call`, `upgrade`, `context use`, `state prune`, and anything that works on a file path. Results are marked as untrusted data, and the arguments an agent sends are positional values only, so they cannot turn into flags by accident.

## Configuration

`~/.config/zbxctl/config.yaml` (see [`docs/config.example.yaml`](docs/config.example.yaml)). `zbxctl config init` writes a starting file (mode 0600) with one context and the other settings as comments, and never overwrites an existing one: `zbxctl config init --context lab --url https://zabbix.example.com --token-stdin < token.txt`. The token is piped in or put into the file by hand, never given as a flag. `zbxctl config path` prints where the file is looked for. Each context is one Zabbix server; pick one with `-c <name>`, `ZBXCTL_CONTEXT`, or `zbxctl context use <name>`.

```yaml
current_context: lab
contexts:
  lab:
    url: https://zabbix.example.com
    api_token: "<your API token>"   # or username/password; the token is preferred
    tls_verify: true
    ca_file: ""                     # trust a custom CA
    proxy: ""                       # an HTTP proxy for this server
    default_limit: 100
    api_version: ""                 # pin e.g. "7.4" or "8.0"; empty = detect
    mode: apply                     # unset or apply: a change runs; dry-run: a change is only previewed (--apply/--dry-run decide one command)
    permissions: write              # readonly | operator | write
    allowed_scripts: []             # what `run script` may execute, as name@sha256:<hash of the definition>; empty = blocked (a refusal prints the entry to add)
    api_call_admin: false           # true lets `api call` write the admin-class families (user, token, script, action, role, configuration.import, connector, settings, item, proxy, ...) and create items with system.run keys
    before_state: true              # audit files for changes that run
    state_dir: ""                   # empty = ~/.local/state/zbxctl
    state_keep: 200                 # keep this many audit files, delete older ones; 0 = keep all
```

Priority for every setting: command-line flag, then environment variable, then the config file, then the default.

| Variable | Meaning |
|---|---|
| `ZBXCTL_URL`, `ZBXCTL_API_TOKEN`, `ZBXCTL_USERNAME`, `ZBXCTL_PASSWORD` | the connection |
| `ZBXCTL_CONTEXT` | which context to use |
| `ZBXCTL_PERMISSIONS` | `readonly`, `operator` or `write`. Sets the tier of a context that sets none, and can *lower* a configured tier; it can never raise one (a context written `readonly` stays readonly) |
| `ZBXCTL_INSECURE`, `ZBXCTL_CA_FILE` | TLS (`--insecure` always prints a warning) |
| `ZBXCTL_API_VERSION` | pin the Zabbix version |
| `ZBXCTL_MODE` | `dry-run` (preview) or `apply` (run; the default): what a change does when neither `--apply` nor `--dry-run` is given |
| `ZBXCTL_BEFORE_STATE`, `ZBXCTL_STATE_DIR`, `ZBXCTL_STATE_KEEP` | the before-state files: on or off, where, how many to keep |
| `ZBXCTL_TZ` | the time zone times are shown in (default UTC) |
| `ZBXCTL_OUTPUT` | default output format: `json`, `jsonl`, `table` or `csv` (a context can also set `output:`); `--output` wins, and the MCP server always uses JSON. For tables at your own terminal only: `[ -z "$CLAUDECODE" ] && export ZBXCTL_OUTPUT=table` |
| `ZBXCTL_ALLOW_UNSUPPORTED` | try a Zabbix server older than 7.4 |

A `ZBXCTL_URL` that points somewhere other than the context's `url` is refused while the token or password would
come from the config file: give the credential for that host in the environment too.

Never put a token in a command line or commit one. A token flag does not exist on purpose.

## Output and exit codes

JSON is the default; `-o jsonl` gives one object per line, `-o csv` a header plus rows, `-o table` is for humans. Times are RFC3339 with an explicit offset (UTC unless you set `--tz`); `--raw` adds the raw API values.

Lists stop at a limit (`default_limit`, 100 unless you set it, or `--limit N`). When a list has that many rows the JSON `meta` says `"limit_reached": true` (table and CSV print a note on stderr), because there may be more: raise `--limit`, or use `--limit -1` for everything. A host or template whose name is all digits (a store or asset number) is looked up by ID and by name; if they are two different objects the command stops and asks you to write `id:1001` or `name:1001`.

| Code | Kind | Meaning |
|---|---|---|
| 0 | | success (a dry run also exits 0) |
| 1 | `error` | API or internal error |
| 2 | `not_found` | host, template, ... not found |
| 3 | `auth` | token or login refused |
| 4 | `connection` | cannot reach Zabbix, or something in front of it answered with a 5xx, a 404 or a page that is not an API answer |
| 5 | `usage` | invalid flag or argument, a name that is ambiguous, or no URL or credentials configured |
| 6 | `unsupported_version` | the Zabbix server is older than 7.4 |
| 7 | `unknown_outcome` | a write was sent but a timeout or a 502/503/504 hid the answer: it may have been executed, so look before retrying (the before-state file is kept and marks the target `unknown`) |
| 8 | `permission` | the context's permission tier (readonly, operator, write) or the `run script` allowlist does not allow the command |

## Zabbix versions

zbxctl supports Zabbix **7.4 and newer**. It asks the server for its version (no login needed) and adapts. A server older than 7.4 is refused with exit code 6 (`--allow-unsupported` tries anyway). A server newer than the newest version zbxctl has been tested against (7.4) works but prints a warning. Pin a version per connection with `api_version`, which also skips the detection call. `zbxctl auth status` shows what was detected. [`docs/api-coverage.md`](docs/api-coverage.md) lists what is and is not covered of the API.

## Development

```sh
go vet ./... && go test ./...
make build
```

The tests run against a fake Zabbix API server; no Zabbix instance is needed. See [CONTRIBUTING.md](CONTRIBUTING.md) and, for working on the code (or with an agent), [AGENTS.md](AGENTS.md). Report security problems privately: [SECURITY.md](SECURITY.md).

## License and notices

zbxctl is released under the [MIT License](LICENSE), Copyright (c) 2026 Michael Trigg. It is built with third-party open-source software, each used under its own license; the full texts are in [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md), which is also included in every release archive.
