# ipd — Inflow Plugin Dev

CLI for Inflowenger / FloMorphic **plugin developers**.

Register a plugin with FloMorphic, get a `.env.inflow`, and either:

- run an **interactive CLI-mode** plugin (the binary itself listens and you type responses), or
- scaffold a **go / xgo / node / python** sample and run it.

## Install

One-liner (Linux / macOS — downloads the matching binary from the latest GitHub Release):

```bash
curl -fsSL https://raw.githubusercontent.com/Inflowenger/plugin-dev-cli/main/scripts/install.sh | bash
```

Pin a version, or choose the install directory:

```bash
curl -fsSL https://raw.githubusercontent.com/Inflowenger/plugin-dev-cli/main/scripts/install.sh \
  | VERSION=v0.1.0 INSTALL_DIR=$HOME/bin bash
```

Direct download (no script):

```bash
# linux amd64 example — see Releases for all platforms
curl -fsSL -o ipd \
  https://github.com/Inflowenger/plugin-dev-cli/releases/latest/download/ipd-linux-amd64
chmod +x ipd && sudo mv ipd /usr/local/bin/
```

From source:

```bash
make build          # → bin/ipd
make install        # → $(go env GOPATH)/bin
make release        # → dist/ipd-{os}-{arch} (+ versioned copies)
```

## Quick start (CLI mode — default)

```bash
export FLOMORPHIC_API_URL=http://localhost:8025
# when AUTH_ENABLED on the API:
export FLOMORPHIC_API_TOKEN=your-bearer-token

ipd init
# name / version / author / actions → registers → writes .env.inflow

ipd run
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
ipd sync   # rebuild FloMorphic palette rows from @actions
```

## Scaffold another SDK

```bash
ipd scaffold --sdk go --name my-echo
cd my-echo
ipd register
ipd run

# or in one step:
ipd init --sdk node --name my-node -y
```

Supported `--sdk` values: `cli` (default), `go`, `xgo`, `node`, `python`.

## Form UI (JSON Forms / Vue / React / vanilla)

Drawer UIs follow the inflow-js `@form` contract: always ship **JSON Schema** +
**UI Schema** (UI Schema may be `{}`). Add a Vue/React/vanilla **renderer** only
when JSON Forms cannot express the UI — then compile with
[`@inflowenger/ui-compile`](https://www.npmjs.com/package/@inflowenger/ui-compile).

```bash
# Declarative only (no npm)
ipd form init --kind jsonforms -y
# optional: empty UI schema
ipd form init --kind jsonforms --empty-ui -y --force

# Custom guest (adds package.json deps: ui-compile + plugin-sandbox types)
ipd form init --kind vue -y
npm install
ipd form build          # → ui/renderer-vue.js

ipd form init --kind react -y --force
ipd form init --kind vanilla -y --force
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

Local project state lives in `.ipd.yaml`.

## How registration works

1. `POST /extension` — creates an extension row; server assigns `pluginId`
2. `GET /extension/id/:id/env` — mints a scoped credential and returns the dotenv
3. You run the plugin against Infra with that env
4. `POST /extension/id/:id/sync` — copies live `@actions` into the palette

See FloMorphic API docs under `/extension` for the full surface.
