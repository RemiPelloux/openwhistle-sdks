# OpenWhistle SDKs

Official **HTTP clients** for the [OpenWhistle](https://openwhistle.pro) REST API (`/v1/…`). Use them from **JavaScript**, **Python**, **PHP**, **Rust**, or **Go** with your personal API key (`owk_live_…`).

This repository is **public** and safe to share: it contains no proprietary application code, only thin SDK wrappers. The main OpenWhistle product repo stays private.

---

## Why these SDKs?

- **Correct auth**: `Authorization: Bearer <api_key>` on every call.
- **Team workspaces**: optional `X-Workspace-Id` when you work in a shared workspace.
- **Multipart uploads**: `createRun` sends audio the same way the API expects (`file` + optional JSON `options`).
- **Errors**: failed responses raise / throw a dedicated error type with HTTP status and parsed `detail`.

Full API reference (endpoints, payloads, status codes): **[openwhistle.pro/docs/api](https://openwhistle.pro/docs/api)** (when deployed from your stack).

---

## Repository layout

| Folder | Language | Package name (when published) |
|--------|----------|-------------------------------|
| [`javascript/`](./javascript) | TypeScript / JavaScript (ESM, **Node 18+** & modern browsers) | `openwhistle` on npm |
| [`python/`](./python) | **Python 3.10+** | `openwhistle` on PyPI |
| [`php/`](./php) | **PHP 8.1+** (Guzzle 7) | `openwhistle/sdk` on Packagist |
| [`rust/`](./rust) | **Rust** (edition 2021, blocking client, **rustls**) | `openwhistle` on crates.io |
| [`go/`](./go) | **Go 1.21+** (stdlib only, zero deps) | `go get github.com/RemiPelloux/openwhistle-sdks/go` |

Each folder has its own `README.md` with install commands and a minimal example.

---

## Quick start

Set two environment variables everywhere:

| Variable | Description |
|----------|-------------|
| `OPENWHISTLE_BASE_URL` | API root of your deployment, e.g. `https://api.your-domain.com` (no trailing slash). |
| `OPENWHISTLE_API_KEY` | Secret key starting with `owk_live_` from **Settings → API** in the studio. |

Optional for team workspaces:

| Variable | Header |
|----------|--------|
| `OPENWHISTLE_WORKSPACE_ID` | Sent as `X-Workspace-Id` (same as the studio workspace switcher). |

---

### JavaScript / TypeScript

```bash
cd javascript
npm install
npm run build
```

```typescript
import { OpenWhistleClient } from "openwhistle";

const client = new OpenWhistleClient({
  baseUrl: process.env.OPENWHISTLE_BASE_URL!,
  apiKey: process.env.OPENWHISTLE_API_KEY!,
  workspaceId: process.env.OPENWHISTLE_WORKSPACE_ID,
});

const agents = await client.listAgents();
```

Install from GitHub until npm is published:

```bash
git clone https://github.com/YOUR_ORG/openwhistle-sdks.git
cd openwhistle-sdks/javascript && npm install && npm run build
# then `file:` link, or publish this folder to npm as `openwhistle`
```

---

### Python

```bash
cd python
pip install -e .
```

```python
import os
from openwhistle import OpenWhistleClient

with OpenWhistleClient(
    base_url=os.environ["OPENWHISTLE_BASE_URL"],
    api_key=os.environ["OPENWHISTLE_API_KEY"],
    workspace_id=os.environ.get("OPENWHISTLE_WORKSPACE_ID"),
) as client:
    print(client.list_agents())
```

---

### PHP

```bash
cd php
composer install
```

```php
$client = new \OpenWhistle\OpenWhistleClient(
    baseUrl: getenv('OPENWHISTLE_BASE_URL'),
    apiKey: getenv('OPENWHISTLE_API_KEY'),
    workspaceId: getenv('OPENWHISTLE_WORKSPACE_ID') ?: null,
);

$client->listAgents();
```

---

### Rust

```bash
cd rust
cargo build --release
```

```rust
use openwhistle::OpenWhistleClient;
use serde_json::json;

fn main() -> Result<(), Box<dyn std::error::Error>> {
    let ow = OpenWhistleClient::new(
        std::env::var("OPENWHISTLE_BASE_URL")?,
        std::env::var("OPENWHISTLE_API_KEY")?,
    );
    let _agents = ow.list_agents()?;
    let audio = std::fs::read("call.wav")?;
    let _run = ow.create_run(
        "agt_…",
        &audio,
        "call.wav",
        Some(json!({"language": "en"})),
    )?;
    Ok(())
}
```

---

### Go

```bash
cd go
go build .
```

```go
package main

import (
    "log"
    "os"

    openwhistle "github.com/RemiPelloux/openwhistle-sdks/go"
)

func main() {
    c := openwhistle.NewClient(os.Getenv("OPENWHISTLE_BASE_URL"), os.Getenv("OPENWHISTLE_API_KEY"))
    agents, err := c.ListAgents()
    if err != nil {
        log.Fatal(err)
    }
    log.Printf("%s", agents)
}
```

---

## API coverage (v0.1.x)

| Area | Methods |
|------|---------|
| Agents | `listAgents`, `getAgent`, `createAgent`, `updateAgent`, `deleteAgent` |
| Runs | `createRun` (multipart), `getRun`, `listRuns`, `listAgentRuns` |
| Reports | `getReportJson`, `getReportMarkdown` |

Extend the clients as you need more endpoints; the patterns are identical across languages.

---

## Publishing your own copy of this repo

From this directory:

```bash
git init
git add .
git commit -m "chore: initial public OpenWhistle SDKs"
git branch -M main
git remote add origin https://github.com/YOUR_ORG/openwhistle-sdks.git
git push -u origin main
```

Then:

1. Enable **Issues** / **Discussions** as you prefer.
2. Add repository secrets for **npm**, **PyPI**, **Packagist**, and **crates.io** when you automate releases; tag Go modules with semver for `go get`.
3. Point **openwhistle.pro/docs/api** (or your product docs) at `https://github.com/YOUR_ORG/openwhistle-sdks` using `NEXT_PUBLIC_SDK_SOURCE_BASE` if you split URLs per language.

---

## Versioning

SDK versions are aligned at **0.1.x** across packages (npm, PyPI, Packagist, crates.io). Bump **JavaScript, Python, PHP, and Rust** when you ship a breaking or feature release; tag the git repo (e.g. `v0.1.0`). The **Go** module uses the same repo tags for `go get`.

---

## License

[MIT](./LICENSE)

---

## Support

Product and billing: **[openwhistle.pro](https://openwhistle.pro)**  
SDK bugs: open an issue on **this** public repository.
