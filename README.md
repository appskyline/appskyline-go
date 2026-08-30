# appskyline-go

The official Go client for the [AppSkyline](https://www.appskyline.com) App Store Optimization REST API.

AppSkyline tracks keyword rankings, store listings, reviews and engagement for apps across the iOS App Store, macOS App Store, Google Play, and the Microsoft Store. This package covers the REST API at `https://api.appskyline.com` — the complete contract is the [OpenAPI specification](https://www.appskyline.com/developers/openapi.json), documented at [appskyline.com/api.md](https://www.appskyline.com/api.md).

## Install

```bash
go get github.com/appskyline/appskyline-go
```

## Use

Create a scoped API key in the [AppSkyline dashboard](https://app.appskyline.com):

```go
package main

import (
	"context"
	"fmt"

	appskyline "github.com/appskyline/appskyline-go"
)

func main() {
	client := appskyline.NewClient("your-api-key")

	apps, err := client.Apps(context.Background())
	if err != nil {
		panic(err)
	}
	for _, app := range apps {
		fmt.Printf("%s (%s, %s)\n", app.Name, app.Store, app.Country)
	}

	keywords, _ := client.Keywords(context.Background())
	fmt.Println(len(keywords), "tracked keywords")
}
```

## Rate limits

Responses carry IETF `RateLimit` headers so clients can self-throttle; a `429` carries `Retry-After` in seconds. See the [API entry point](https://www.appskyline.com/api.md) for the published policy.

## More interfaces

- [REST API reference](https://www.appskyline.com/api.md)
- [AppSkyline CLI on npm](https://www.npmjs.com/package/appskyline) — `npx appskyline`
- [MCP server for AI clients](https://www.appskyline.com/developers/#claude-mcp)
- [Agent skills](https://github.com/appskyline/skills)

## License

[MIT](LICENSE)
