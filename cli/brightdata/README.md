# Brightdata CLI

CLI for brightdata

## Install

The recommended path installs both the `brightdata-pp-cli` binary and the `pp-brightdata` agent skill in one shot:

```bash
npx -y @mvanhorn/printing-press install brightdata
```

For CLI only (no skill):

```bash
npx -y @mvanhorn/printing-press install brightdata --cli-only
```


### Without Node

The generated install path is category-agnostic until this CLI is published. If `npx` is not available before publish, install Node or use the category-specific Go fallback from the public-library entry after publish.

### Pre-built binary

Download a pre-built binary for your platform from the [latest release](https://github.com/mvanhorn/printing-press-library/releases/tag/brightdata-current). On macOS, clear the Gatekeeper quarantine: `xattr -d com.apple.quarantine <binary>`. On Unix, mark it executable: `chmod +x <binary>`.

<!-- pp-hermes-install-anchor -->
## Install for Hermes

From the Hermes CLI:

```bash
hermes skills install mvanhorn/printing-press-library/cli-skills/pp-brightdata --force
```

Inside a Hermes chat session:

```bash
/skills install mvanhorn/printing-press-library/cli-skills/pp-brightdata --force
```

## Install for OpenClaw

Tell your OpenClaw agent (copy this):

```
Install the pp-brightdata skill from https://github.com/mvanhorn/printing-press-library/tree/main/cli-skills/pp-brightdata. The skill defines how its required CLI can be installed.
```

## Quick Start

### 1. Install

See [Install](#install) above.

### 2. Set Up Credentials

Get your access token from your API provider's developer portal, then store it:

```bash
brightdata-pp-cli auth set-token YOUR_TOKEN_HERE
```

Or set it via environment variable:

```bash
export API_TOKEN="your-token-here"
```

### 3. Verify Setup

```bash
brightdata-pp-cli doctor
```

This checks your configuration and credentials.

### 4. Try Your First Command

```bash
brightdata-pp-cli brd_proxy
```

## Usage

Run `brightdata-pp-cli --help` for the full command reference and flag list.

## Commands

### brd_proxy

Bright Data proxy operations

- **`brightdata-pp-cli brd_proxy list`** - List available proxy configurations

### customer

Operations on customer account

- **`brightdata-pp-cli customer get`** - Get customer account details

### lum_node

Proxy node operations

- **`brightdata-pp-cli lum_node list`** - List proxy nodes

### stats

Usage statistics

- **`brightdata-pp-cli stats get`** - Get usage statistics

### zone

Operations on proxy zones

- **`brightdata-pp-cli zone add_password`** - Add a password to a zone
- **`brightdata-pp-cli zone add_whitelist`** - Add IPs to zone whitelist
- **`brightdata-pp-cli zone create`** - Create a new proxy zone
- **`brightdata-pp-cli zone delete`** - Delete a proxy zone
- **`brightdata-pp-cli zone delete_password`** - Remove a password from a zone
- **`brightdata-pp-cli zone delete_whitelist`** - Remove IPs from zone whitelist
- **`brightdata-pp-cli zone get`** - Get a specific zone by name
- **`brightdata-pp-cli zone get_ips`** - Get allocated IPs for a zone
- **`brightdata-pp-cli zone get_passwords`** - Get passwords for a zone
- **`brightdata-pp-cli zone get_whitelist`** - Get IP whitelist for a zone
- **`brightdata-pp-cli zone list`** - List all proxy zones
- **`brightdata-pp-cli zone refresh_ips`** - Refresh IPs for a zone
- **`brightdata-pp-cli zone update`** - Update an existing proxy zone


## Output Formats

```bash
# Human-readable table (default in terminal, JSON when piped)
brightdata-pp-cli brd_proxy

# JSON for scripting and agents
brightdata-pp-cli brd_proxy --json

# Filter to specific fields
brightdata-pp-cli brd_proxy --json --select id,name,status

# Dry run — show the request without sending
brightdata-pp-cli brd_proxy --dry-run

# Agent mode — JSON + compact + no prompts in one flag
brightdata-pp-cli brd_proxy --agent
```

## Agent Usage

This CLI is designed for AI agent consumption:

- **Non-interactive** - never prompts, every input is a flag
- **Pipeable** - `--json` output to stdout, errors to stderr
- **Filterable** - `--select id,name` returns only fields you need
- **Previewable** - `--dry-run` shows the request without sending
- **Explicit retries** - add `--idempotent` to create retries and `--ignore-missing` to delete retries when a no-op success is acceptable
- **Confirmable** - `--yes` for explicit confirmation of destructive actions
- **Piped input** - write commands can accept structured input when their help lists `--stdin`
- **Offline-friendly** - sync/search commands can use the local SQLite store when available
- **Agent-safe by default** - no colors or formatting unless `--human-friendly` is set

Exit codes: `0` success, `2` usage error, `3` not found, `4` auth error, `5` API error, `7` rate limited, `10` config error.

## Use with Claude Code

Install the focused skill — it auto-installs the CLI on first invocation:

```bash
npx skills add mvanhorn/printing-press-library/cli-skills/pp-brightdata -g
```

Then invoke `/pp-brightdata <query>` in Claude Code. The skill is the most efficient path — Claude Code drives the CLI directly without an MCP server in the middle.

<details>
<summary>Use as an MCP server in Claude Code (advanced)</summary>

If you'd rather register this CLI as an MCP server in Claude Code, install the MCP binary first:


Install the MCP binary from this CLI's published public-library entry or pre-built release.

Then register it:

```bash
claude mcp add brightdata brightdata-pp-mcp -e API_TOKEN=<your-token>
```

</details>

## Use with Claude Desktop

This CLI ships an [MCPB](https://github.com/modelcontextprotocol/mcpb) bundle — Claude Desktop's standard format for one-click MCP extension installs (no JSON config required).

To install:

1. Download the `.mcpb` for your platform from the [latest release](https://github.com/mvanhorn/printing-press-library/releases/tag/brightdata-current).
2. Double-click the `.mcpb` file. Claude Desktop opens and walks you through the install.
3. Fill in `API_TOKEN` when Claude Desktop prompts you.

Requires Claude Desktop 1.0.0 or later. Pre-built bundles ship for macOS Apple Silicon (`darwin-arm64`) and Windows (`amd64`, `arm64`); for other platforms, use the manual config below.

<details>
<summary>Manual JSON config (advanced)</summary>

If you can't use the MCPB bundle (older Claude Desktop, unsupported platform), install the MCP binary and configure it manually.


Install the MCP binary from this CLI's published public-library entry or pre-built release.

Add to your Claude Desktop config (`~/Library/Application Support/Claude/claude_desktop_config.json`):

```json
{
  "mcpServers": {
    "brightdata": {
      "command": "brightdata-pp-mcp",
      "env": {
        "API_TOKEN": "<your-key>"
      }
    }
  }
}
```

</details>

## Health Check

```bash
brightdata-pp-cli doctor
```

Verifies configuration, credentials, and connectivity to the API.

## Configuration

Config file: `~/.config/brightdata-pp-cli/config.toml`

Static request headers can be configured under `headers`; per-command header overrides take precedence.

Environment variables:

| Name | Kind | Required | Description |
| --- | --- | --- | --- |
| `API_TOKEN` | per_call | Yes | Set to your API credential. |

## Troubleshooting
**Authentication errors (exit code 4)**
- Run `brightdata-pp-cli doctor` to check credentials
- Verify the environment variable is set: `echo $API_TOKEN`
**Not found errors (exit code 3)**
- Check the resource ID is correct
- Run the `list` command to see available items

---

Generated by [CLI Printing Press](https://github.com/mvanhorn/cli-printing-press)
