// Command pocketcontext-links runs the PocketContext Links single-binary server and CLI.
package main

import (
	"os"

	"github.com/pocketcontext-labs/pocketcontext-links/internal/client"
)

func main() {
	if handled, code := runDrop(os.Args[1:]); handled {
		os.Exit(code)
	}
	os.Exit(client.Run(os.Args[1:]))
}
