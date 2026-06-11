# Fastly Bulk Redirects (Go)

A Go translation of the [fastly-bulk-redirects](../fastly-bulk-redirects) JavaScript demo. Bulk URL redirects at the edge using Fastly Compute and Config Store — zero origin, sub-millisecond redirects.

Built with [compute-sdk-go](https://github.com/fastly/compute-sdk-go).

## Quick Start

```bash
# Build the WASM binary
fastly compute build

# Start the local dev server (port 7676)
fastly compute serve
```

Visit [http://127.0.0.1:7676](http://127.0.0.1:7676) to see the landing page.

## How It Works

Incoming request paths are looked up in a **Config Store** — Fastly's globally distributed key-value store. Each entry maps a source path to a `status:destination` pair (e.g. `301:https://fastly.com/blog`). The Compute service reads the entry, extracts the HTTP status code and target URL, and returns an instant redirect — all at the edge, with no origin round-trip.

## Project Structure

```
.
├── main.go               # Edge worker (Compute service)
├── go.mod                # Go module + compute-sdk-go dependency
├── fastly.toml           # Compute manifest + local server config
├── local_stores/
│   └── redirects.json    # Local redirect table for dev server
└── README.md
```

## Managing Redirects

**Entry format:** `STATUS_CODE:DESTINATION` (e.g. `302:https://www.fastly.com`)

**For local development**, edit `local_stores/redirects.json` and restart the dev server.

**For production**, use the Fastly CLI:

```bash
STORE_ID=$(fastly config-store list --json | jq -r '.[] | select(.name=="redirects") | .id')

fastly config-store-entry create --store-id $STORE_ID \
  --key "/new-path" \
  --value "301:https://example.com/destination"
```

## Deployment

```bash
fastly compute publish
```

On first run, the CLI creates the Compute service and Config Store automatically.
