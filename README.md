# LRU Cache (Golang)

A lightweight and efficient **Least Recently Used (LRU) Cache** implementation in Go.  
This cache automatically evicts the least recently accessed items when it exceeds the defined capacity.

## Features

- Set a maximum cache capacity
- Retrieve items with `Get`
- Insert or update items with `Put`
- View current items in order of usage with `List` (most recently used to least)

## Installation

```bash
go get github.com/tsetsik/lru-cache
```

## Usage
```go
package main

import (
	"fmt"
	lru "github.com/tsetsik/lru-cache"
)

func main() {
	cache := lru.NewCacheStore(3) // capacity 3

	cache.Put("a", 1)
	cache.Put("b", 2)
	cache.Put("c", 3)

	fmt.Println(cache.Get("a")) // Output: 1, true

	cache.Put("d", 4) // Evicts "b" (least recently used)

	fmt.Println(cache.Get("b")) // Output: <nil>, false

	// List items from most to least recently used
	fmt.Println(cache.List()) // Output: [d a c]
}
```
