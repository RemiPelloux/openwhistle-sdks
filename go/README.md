# OpenWhistle Go SDK

Standard-library HTTP client for the OpenWhistle API. **No third-party dependencies.**

**→ [Full documentation](../README.md)**

## Use in your module

```bash
go get github.com/RemiPelloux/openwhistle-sdks/go@latest
```

Or a local replace while developing:

```go
replace github.com/RemiPelloux/openwhistle-sdks/go => ../openwhistle-sdks/go
```

## Example

```go
package main

import (
    "log"
    "os"

    "github.com/RemiPelloux/openwhistle-sdks/go"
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

Multipart run from disk:

```go
f, _ := os.Open("call.wav")
defer f.Close()
run, err := c.CreateRun("agt_…", f, "call.wav", map[string]any{"language": "en"})
```

Workspace header:

```go
c := openwhistle.NewClient(base, key).WithWorkspace("ws_…")
```

Errors: `*openwhistle.Error` with `StatusCode`, `Message`, and `Detail` (`json.RawMessage`).
