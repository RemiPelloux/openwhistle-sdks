//! OpenWhistle REST API client (blocking).
//!
//! ```no_run
//! use openwhistle::OpenWhistleClient;
//!
//! let ow = OpenWhistleClient::new("https://api.example.com", "owk_live_…");
//! let agents = ow.list_agents().unwrap();
//! ```

mod client;
mod error;

pub use client::OpenWhistleClient;
pub use error::OpenWhistleError;
