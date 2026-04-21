# `openwhistle` (Rust / crates.io)

Blocking REST client for the OpenWhistle API. Uses **reqwest** with **rustls** (no OpenSSL dependency).

**→ [Full documentation](../README.md)**

## Requirements

- Rust **1.74+** (edition 2021)

## Add to your crate

```toml
[dependencies]
openwhistle = { path = "../rust" }  # or version from crates.io when published
serde_json = "1"
```

## Example

```rust
use openwhistle::OpenWhistleClient;

fn main() -> Result<(), Box<dyn std::error::Error>> {
    let base = std::env::var("OPENWHISTLE_BASE_URL")?;
    let key = std::env::var("OPENWHISTLE_API_KEY")?;
    let ow = OpenWhistleClient::new(base, key);
    let agents = ow.list_agents()?;
    println!("{}", agents);
    Ok(())
}
```

Multipart run:

```rust
let audio = std::fs::read("call.wav")?;
let run = ow.create_run("agt_…", &audio, "call.wav", None)?;
```

Errors are [`OpenWhistleError`](./src/error.rs) with `status`, `message`, and `detail` (`serde_json::Value`).
