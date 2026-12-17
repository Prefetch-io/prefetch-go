# Prefetch for Go

Read websites as Markdown, retrieve company profiles, search the web, and run crawls with the [Prefetch API](https://docs.prefetch.io).

## Get started

Requires Go 1.22+. From this repository's root, run

```sh
go test ./...
```

From a separate Go module, run `go mod edit -replace github.com/Prefetch-io/prefetch-go=/absolute/path/to/prefetch-go` followed by `go mod tidy` after adding the import. Set `PREFETCH_API_KEY` to a [dashboard key](https://prefetch.io/dashboard) in your server environment.

```go
package main

import (
    "context"
    "fmt"
    "log"

    prefetch "github.com/Prefetch-io/prefetch-go"
)

func main() {
    client, err := prefetch.New("")
    if err != nil { log.Fatal(err) }
    ctx := context.Background()
    page, err := client.Scrape(ctx, prefetch.Params{
        "url": "https://example.org", "formats": []string{"markdown", "links"},
    })
    if err != nil { log.Fatal(err) }
    fmt.Println(page["data"])
}
```

## Start a crawl and check its progress

Use this snippet with the client above inside the main function. Submission returns a job ID. A single status call may still report `pending` or `running`. Check again later and page through results with `skip` and `limit`.

```go
job, err := client.Crawl(ctx, prefetch.Params{"url": "https://example.org", "limit": 5})
if err != nil { log.Fatal(err) }
id := job["data"].(map[string]any)["id"].(string)
status, err := client.CrawlStatus(ctx, id, prefetch.Params{"skip": 0, "limit": 5})
if err != nil { log.Fatal(err) }
fmt.Println(status["data"])
```

## Requests and errors

Every method takes a context, then path arguments and finally `prefetch.Params` for operations with options. Use `nil` for empty query options. Set `client.BaseURL` or `client.HTTPClient` before sharing the client. Use `errors.As` with `*prefetch.APIError` to inspect `Status` and `Body`.

The client keeps the full JSON response, including `data` and `meta` when present. The default timeout is 120 seconds. Requests are never automatically retried. Check `error_code`, `retryable`, and `retryAfterSeconds` before retrying. Repeating a submission can create a second job.

## Methods

Use the [API documentation](https://docs.prefetch.io) for available fields and credit costs. Batch operations accept `scrape`, `brand`, `company`, `enrich`, `classify`, `styleguide`, or `screenshot` as the endpoint. Availability of browser sessions and specialized scrapers depends on the server deployment.

| Method | HTTP request |
| --- | --- |
| `OpenBrowser` | `POST /browser` |
| `ListBrowsers` | `GET /browser` |
| `GetBrowser` | `GET /browser/{id}` |
| `CloseBrowser` | `DELETE /browser/{id}` |
| `BrowserActions` | `POST /browser/{id}/actions` |
| `Brand` | `GET /brand` |
| `Enrich` | `GET /enrich` |
| `Classify` | `GET /classify` |
| `Company` | `GET /company` |
| `Screenshot` | `GET /screenshot` |
| `Styleguide` | `GET /styleguide` |
| `Resolve` | `GET /resolve` |
| `Transaction` | `POST /transaction` |
| `Scrape` | `POST /scrape` |
| `GoogleSearch` | `POST /scrape/google/search` |
| `AmazonSearch` | `POST /scrape/amazon/search` |
| `AmazonProduct` | `POST /scrape/amazon/product` |
| `Map` | `GET /map` |
| `Search` | `POST /search` |
| `Answers` | `POST /answers` |
| `Crawl` | `POST /crawl` |
| `CrawlStatus` | `GET /crawl/{id}` |
| `CancelCrawl` | `DELETE /crawl/{id}` |
| `CrawlErrors` | `GET /crawl/{id}/errors` |
| `Batch` | `POST /batch/{endpoint}` |
| `BatchStatus` | `GET /batch/{endpoint}/{id}` |
| `CancelBatch` | `DELETE /batch/{endpoint}/{id}` |
| `BatchErrors` | `GET /batch/{endpoint}/{id}/errors` |
| `CreateMonitor` | `POST /monitor` |
| `ListMonitors` | `GET /monitor` |
| `PreviewMonitor` | `POST /monitor/preview` |
| `GetMonitor` | `GET /monitor/{id}` |
| `UpdateMonitor` | `PATCH /monitor/{id}` |
| `DeleteMonitor` | `DELETE /monitor/{id}` |
| `RunMonitor` | `POST /monitor/{id}/run` |
| `MonitorChecks` | `GET /monitor/{id}/checks` |
| `MonitorCheck` | `GET /monitor/{id}/checks/{checkId}` |
| `LogoToken` | `GET /logo/token` |
| `RotateLogoToken` | `POST /logo/token/rotate` |

## Tests

Run `go test ./...`. Tests use a local HTTP server and a dummy key.

## License

[MIT](LICENSE)
