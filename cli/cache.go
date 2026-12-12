package cli

import (
	"fmt"
	"os"

	"github.com/dubeyKartikay/lazyspotify/core/cache"
)

func cacheHandler(args []string) {
	if len(args) != 2 || args[1] != "clear" {
		printUsage()
		return
	}
	if err := cache.Clear(); err != nil {
		fmt.Fprintln(os.Stderr, "clear cache:", err)
		os.Exit(1)
	}
	fmt.Println("Cache cleared")
}
