# `openwhistle/sdk` (Composer)

PHP client for the OpenWhistle API (Guzzle 7).

**→ [Full documentation, layout, and publishing instructions](../README.md)**

## Install

```bash
composer install
```

## Usage

```php
$ow = new \OpenWhistle\OpenWhistleClient(
    baseUrl: getenv('OPENWHISTLE_BASE_URL'),
    apiKey: getenv('OPENWHISTLE_API_KEY'),
);
$ow->listAgents();
```

Throws `OpenWhistle\OpenWhistleException` on HTTP errors.
