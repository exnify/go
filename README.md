# Exnify Go SDK

Official Go client for the [Exnify](https://exnify.com) currency API.

## Install

```bash
go get github.com/exnify/exnify-go/exnify
```

## Usage

```go
package main

import (
	"fmt"
	"log"

	"github.com/exnify/exnify-go/exnify"
)

func main() {
	client := exnify.New("YOUR_API_KEY")

	res, err := client.Latest("USD")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(string(res.Data))
}
```

## API

- `Status()`
- `Currencies()` / `Symbols()`
- `Latest(base)`
- `Popular()`
- `Convert(from, to, amount)`
- `History(from, to, start, end)`
- `HistoryRange(from, to, range)`
