---
name: pp-brightdata
description: "Bright Data CLI — discover 250+ scrapers/APIs, trigger dataset jobs, Web Unlocker, SERP, Scraper Studio collectors, and proxy zones. Ask for BRIGHT_DATA_API_TOKEN."
author: "jbellsolutions"
license: "Apache-2.0"
argument-hint: "<command> [args] | install cli|mcp"
allowed-tools: "Read Bash"
metadata:
  openclaw:
    requires:
      bins:
        - brightdata-pp-cli
---

# Bright Data — Printing Press CLI

Agent-first CLI for Bright Data **scrapers and APIs** (not just proxies): marketplace datasets, async/sync scrape jobs, snapshots, Web Unlocker, SERP, Scraper Studio (DCA), plus zone/proxy management.

Official agent docs: https://docs.brightdata.com/ai/for-agents/

## Prerequisites: Install the CLI

```bash
cd cli/brightdata && go install ./cmd/brightdata-pp-cli/
# or: npx -y @mvanhorn/printing-press install brightdata --cli-only
brightdata-pp-cli --version
```

Bundled catalog: `catalog/brightdata-library.json` (sourced from https://docs.brightdata.com/llms.txt).

## Auth (ask the user first)

1. Ask for **`BRIGHT_DATA_API_TOKEN`** (API key from https://brightdata.com/cp/setting/users).
2. Optional by workflow:
   - `BRIGHT_DATA_UNLOCKER_ZONE` — Web Unlocker zone name
   - `BRIGHT_DATA_SERP_ZONE` — SERP API zone name
   - Dataset/collector IDs from `datasets list` or the control panel

```bash
export BRIGHT_DATA_API_TOKEN="..."
brightdata-pp-cli doctor
```

Never commit tokens. Use env vars or `brightdata-pp-cli auth set-token`.

## Discover what to use

```bash
# Natural-language command lookup
brightdata-pp-cli which "scrape amazon product pages"
brightdata-pp-cli which "google search results"

# Offline doc catalog (805 entries from llms.txt)
brightdata-pp-cli catalog --query linkedin
brightdata-pp-cli catalog --category scraper-api

# Live datasets on the user's account (250+ marketplace scrapers)
brightdata-pp-cli datasets list --agent
```

## Scraper workflows

### Async (large jobs)

```bash
brightdata-pp-cli datasets trigger --dataset-id DATASET_ID --input '[{"url":"https://example.com"}]' --agent
brightdata-pp-cli snapshot progress SNAPSHOT_ID --agent
brightdata-pp-cli snapshot download SNAPSHOT_ID --format json --agent
# Or one compound command:
brightdata-pp-cli workflow scrape-and-wait --dataset-id DATASET_ID --input-file urls.json --agent
```

### Sync (small jobs, 1 min timeout)

```bash
brightdata-pp-cli datasets scrape --dataset-id DATASET_ID --input '[{"url":"https://example.com"}]' --agent
```

### Web Unlocker (single URL, anti-bot)

```bash
export BRIGHT_DATA_UNLOCKER_ZONE=my_unlocker_zone
brightdata-pp-cli unlock --url "https://example.com" --agent
```

### SERP

```bash
export BRIGHT_DATA_SERP_ZONE=my_serp_zone
brightdata-pp-cli serp --query "bright data pricing" --agent
```

### Scraper Studio collectors

```bash
brightdata-pp-cli collector trigger --collector-id COLLECTOR_ID --agent
brightdata-pp-cli collector dataset --id COLLECTION_ID --agent
```

## Proxy / account (secondary)

- `brightdata-pp-cli zone list`
- `brightdata-pp-cli brd_proxy list`
- `brightdata-pp-cli customer`
- `brightdata-pp-cli stats`

## Agent mode

Add `--agent` to any command (`--json --compact --no-input --no-color --yes`).

Use `--dry-run` before live scrapes that cost money.

## MCP

```bash
brightdata-pp-mcp   # requires BRIGHT_DATA_API_TOKEN in environment
```
