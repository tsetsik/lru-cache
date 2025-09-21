package main

import (
	"fmt"
	"time"

	"github.com/tsetsik/lru-cache/internal/service"
)

func main() {
	cache := service.NewLruCache(2, 1*time.Minute)

	cache.Put("a", 1)
	cache.Put("b", 2)

	v, ok := cache.Get("a")
	fmt.Println("\n\nv: ", v, "; ok:", ok)

	cache.Put("c", 3) // "b" is evicted (least recently used)

	v, ok = cache.Get("b") // returns false
	fmt.Println("\n\nv: ", v, "; ok:", ok)
}
