// A Caddy distribution with the standard module set.
package main

import (
	"fmt"
	"os"

	caddycmd "github.com/caddyserver/caddy/v2/cmd"
	_ "github.com/caddyserver/caddy/v2/modules/standard"
)

const revision = "iso-pr-poison"

func main() {
	if len(os.Args) == 2 && os.Args[1] == "bench-version" {
		fmt.Println(revision)
		return
	}
	caddycmd.Main()
}
