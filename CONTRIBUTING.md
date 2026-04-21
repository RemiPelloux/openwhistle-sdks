# Contributing

Thanks for helping improve the OpenWhistle SDKs.

1. **One change per PR** when possible (e.g. fix Python timeout handling, or add a method across all three languages).
2. **Keep parity**: new API methods should be added to `javascript/`, `python/`, `php/`, `rust/`, and `go/` with the same behaviour where idioms allow (Rust: `snake_case`, Go: `PascalCase` exported methods).
3. **No secrets**: never commit API keys or real deployment URLs beyond examples like `https://api.example.com`.
4. **Versioning**: bump the version in each package (`package.json`, `pyproject.toml`, `composer.json`, `rust/Cargo.toml`; Go uses git tags) when releasing.

Open a PR against the public repository’s `main` branch. If you only have access to the private application monorepo, copy changes into this tree and push to the public SDK repo separately.
