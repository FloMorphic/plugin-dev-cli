# plugin-dev

CLI for Inflowenger / FloMorphic **plugin developers**.

Register a plugin with FloMorphic, get a `.env.inflow`, and either:

- run an **interactive CLI-mode** plugin (the binary itself listens and you type responses), or
- scaffold a **go / xgo / node / python** sample and run it.

## Install

```bash
# from this repo
make build
./bin/plugin-dev --help

# or install into GOPATH/bin
make install
```

Release binaries (linux/darwin/windows × amd64/arm64):

```bash
make release
# → dist/plugin-dev-<version>-<os>-<arch>[.exe]
```

## Quick start (CLI mode — default)

```bash
export FLOMORPHIC_API_URL=http://localhost:8025
# when AUTH_ENABLED on the API:
export FLOMORPHIC_API_TOKEN=your-bearer-token

plugin-dev init
# name / version / author / actions → registers → writes .env.inflow

plugin-dev run
# wait for a flow to call your action, then type a JSON response
```

When a job arrives:

```
─── Incoming job ───
  action : echo
  jobId  : …
  request: { … }
> {"ok":true,"hello":"world"}
✓ done
```

Other replies: `error <msg>`, `progress <n> <title>`, empty line = echo payload.

After the plugin is live:

```bash
plugin-dev sync   # rebuild FloMorphic palette rows from @actions
```

## Scaffold another SDK

```bash
plugin-dev scaffold --sdk go --name my-echo
cd my-echo
plugin-dev register
plugin-dev run

# or in one step:
plugin-dev init --sdk node --name my-node -y
```

Supported `--sdk` values: `cli` (default), `go`, `xgo`, `node`, `python`.

## Form UI (JSON Forms / Vue / React / vanilla)

Drawer UIs follow the inflow-js `@form` contract: always ship **JSON Schema** +
**UI Schema** (UI Schema may be `{}`). Add a Vue/React/vanilla **renderer** only
when JSON Forms cannot express the UI — then compile with
[`@inflowenger/ui-compile`](https://www.npmjs.com/package/@inflowenger/ui-compile).

```bash
# Declarative only (no npm)
plugin-dev form init --kind jsonforms -y
# optional: empty UI schema
plugin-dev form init --kind jsonforms --empty-ui -y --force

# Custom guest (adds package.json deps: ui-compile + plugin-sandbox types)
plugin-dev form init --kind vue -y
npm install
plugin-dev form build          # → ui/renderer-vue.js

plugin-dev form init --kind react -y --force
plugin-dev form init --kind vanilla -y --force
```

`ui/WIRE.md` shows how to attach the schema (and renderer bundle) in Go / Node / Python.

## Commands

| Command | Purpose |
|---------|---------|
| `init` | Wizard: scaffold + register + `.env.inflow` |
| `register` | Register / update + write `.env.inflow` |
| `scaffold` | Generate project files only |
| `form init` | Scaffold `ui/` (jsonforms \| vue \| react \| vanilla) |
| `form build` | Compile guests via `@inflowenger/ui-compile` |
| `run` | Foreground CLI mode or SDK process (`--detach`, `--sync`) |
| `stop` | Stop a detached process |
| `sync` | `POST /extension/id/:id/sync` |
| `env` | Re-mint credentials into `.env.inflow` |

Global flags: `--api-url`, `--token`, `--dir`.

## Environment

| Variable | Default | Meaning |
|----------|---------|---------|
| `FLOMORPHIC_API_URL` | `http://localhost:8025` | FloMorphic API base |
| `FLOMORPHIC_API_TOKEN` | _(empty)_ | Bearer token when API auth is on |

`.env.inflow` (written by register/env) is what the plugin process uses:

```
PLUGIN_ID=…
INFRA_URL=host:port
INFRA_CRED=…   # base64 NATS creds
```

Local project state lives in `.plugin-dev.yaml`.

## How registration works

1. `POST /extension` — creates an extension row; server assigns `pluginId`
2. `GET /extension/id/:id/env` — mints a scoped credential and returns the dotenv
3. You run the plugin against Infra with that env
4. `POST /extension/id/:id/sync` — copies live `@actions` into the palette

See FloMorphic API docs under `/extension` for the full surface.
