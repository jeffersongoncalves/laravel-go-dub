![Laravel Go Dub](banners/laravel-go-dub.png)

# Laravel Go Dub

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-dub?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-dub/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-dub/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-dub/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-dub?style=flat-square)](LICENSE.md)

Dub.co API client for [Laravel for Go](https://go.laravel.com): short links (create, list, info, update, delete, bulk create) and click analytics, by country and by device.

Go port of [jeffersongoncalves/laravel-dub](https://github.com/jeffersongoncalves/laravel-dub). A 429 is a `*dub.RateLimitError` with `RetryAfter` from the `Retry-After` header (60 seconds when missing); any other refused call is a `*dub.APIError` (the body's `error.message` or `message`, the status and the whole body) instead of a `null`.

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-dub
```

```go
import "github.com/jeffersongoncalves/laravel-go-dub"

laravel.Options{
	Packages: []laravel.Package{dub.New()},
}
```

## Configuration

| Env | Default | Meaning |
|---|---|---|
| `DUB_API_KEY` | | Sent as a bearer token |
| `DUB_API_URL` | `https://api.dub.co` | API base URL |
| `DUB_TIMEOUT` | `8` | Request timeout in seconds |

## Usage

```go
d := dub.From(r)

link, err := d.CreateLink(r, dub.M{"url": "https://acme.com/launch", "domain": "dub.sh", "key": "launch"})
short := link["shortLink"]

d.ListLinks(r, url.Values{"domain": {"dub.sh"}})
d.GetLink(r, url.Values{"domain": {"dub.sh"}, "key": {"launch"}})
d.UpdateLink(r, "link_1", dub.M{"archived": true})
d.DeleteLink(r, "link_1")
d.BulkCreateLinks(r, []dub.M{{"url": "https://a.test"}, {"url": "https://b.test"}})

clicks, err := d.Analytics(r, url.Values{"linkId": {"link_1"}, "interval": {"30d"}})
d.AnalyticsByCountry(r, url.Values{"linkId": {"link_1"}})
d.AnalyticsByDevice(r, url.Values{"linkId": {"link_1"}})

var limited *dub.RateLimitError
if errors.As(err, &limited) {
	time.Sleep(limited.RetryAfter)
}
```

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
