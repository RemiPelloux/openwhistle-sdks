# `openwhistle` (PyPI)

Python client for the OpenWhistle API.

**→ [Full documentation, layout, and publishing instructions](../README.md)**

## Install

```bash
pip install -e .
```

## Usage

```python
import os
from openwhistle import OpenWhistleClient

with OpenWhistleClient(
    base_url=os.environ["OPENWHISTLE_BASE_URL"],
    api_key=os.environ["OPENWHISTLE_API_KEY"],
) as ow:
    print(ow.list_agents())
```

Raises `OpenWhistleError` with `.status_code` and `.detail` on HTTP errors.
