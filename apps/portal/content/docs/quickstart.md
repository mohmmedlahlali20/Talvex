---
title: Quickstart
description: Make an authenticated request and read its synthetic fixture metadata.
---

## Set the API URL and key

Use a [generated sandbox key](/api-key). Set `TALVEX_API_ORIGIN` to the Talvex API origin and `TALVEX_API_KEY` to the key. The examples call the snapshot overview. Local Talvex typically uses `http://127.0.0.1:18081`.

## cURL

```bash
curl --fail-with-body "$TALVEX_API_ORIGIN/api/v1/sandbox/market/overview" \
  -H "Authorization: Bearer $TALVEX_API_KEY"
```

## JavaScript

```javascript
const origin = process.env.TALVEX_API_ORIGIN
const key = process.env.TALVEX_API_KEY
const response = await fetch(`${origin}/api/v1/sandbox/market/overview`, {
  headers: { Authorization: `Bearer ${key}` },
})
if (!response.ok) throw new Error(`Talvex returned ${response.status}`)
console.log(await response.json())
```

## Python

```python
import json
import os
from urllib.request import Request, urlopen

url = os.environ["TALVEX_API_ORIGIN"] + "/api/v1/sandbox/market/overview"
request = Request(url, headers={
    "Authorization": "Bearer " + os.environ["TALVEX_API_KEY"],
})
with urlopen(request, timeout=10) as response:
    print(json.load(response))
```

## PHP

```php
$url = getenv('TALVEX_API_ORIGIN').'/api/v1/sandbox/market/overview';
$client = curl_init($url);
curl_setopt_array($client, [
    CURLOPT_HTTPHEADER => ['Authorization: Bearer '.getenv('TALVEX_API_KEY')],
    CURLOPT_RETURNTRANSFER => true,
    CURLOPT_TIMEOUT => 10,
]);
$body = curl_exec($client);
if ($body === false || curl_getinfo($client, CURLINFO_HTTP_CODE) !== 200) {
    throw new RuntimeException('Talvex request failed');
}
echo $body;
```

## Go

```go
package main

import (
    "fmt"
    "io"
    "log"
    "net/http"
    "os"
    "time"
)

func main() {
    url := os.Getenv("TALVEX_API_ORIGIN") + "/api/v1/sandbox/market/overview"
    request, err := http.NewRequest(http.MethodGet, url, nil)
    if err != nil {
        log.Fatal(err)
    }
    request.Header.Set("Authorization", "Bearer "+os.Getenv("TALVEX_API_KEY"))
    response, err := (&http.Client{Timeout: 10 * time.Second}).Do(request)
    if err != nil {
        log.Fatal(err)
    }
    defer response.Body.Close()
    if response.StatusCode != 200 {
        log.Fatal(response.Status)
    }
    body, err := io.ReadAll(response.Body)
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println(string(body))
}
```

## Paginate lists

List endpoints accept `page` from 1 to 1000 and `per_page` from 1 to 50. Defaults are 1 and 10. Follow `meta.pagination.next_page` until it is null. The overview returns a single aggregate and accepts no query parameters.
