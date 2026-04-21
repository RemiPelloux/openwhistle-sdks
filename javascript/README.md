# `openwhistle` (npm)

TypeScript / JavaScript client for the OpenWhistle API.

**→ [Full documentation, layout, and publishing instructions](../README.md)**

## Install (local / monorepo)

```bash
npm install
npm run build
```

## Install from GitHub

This monorepo’s npm package lives under `javascript/`. Clone and build, or publish `javascript/` to npm and depend on `openwhistle`:

```bash
git clone https://github.com/RemiPelloux/openwhistle-sdks.git
cd openwhistle-sdks/javascript && npm install && npm run build
```

## Usage

```typescript
import { OpenWhistleClient } from "openwhistle";

const ow = new OpenWhistleClient({
  baseUrl: process.env.OPENWHISTLE_BASE_URL!,
  apiKey: process.env.OPENWHISTLE_API_KEY!,
});

await ow.listAgents();
```

Errors throw `OpenWhistleError` with `.status` and `.detail`.
