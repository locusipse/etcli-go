// Command stock runs the organized example's tree on the process:
//
//	go run ./examples/organized/stock items list --low 10
package main

import (
	"os"

	etcli "github.com/locusipse/etcli-go"
	"github.com/locusipse/etcli-go/examples/organized"
)

func main() {
	app := &organized.App{Out: os.Stdout, Inventory: organized.Seeded()}
	etcli.Main(organized.Root(app), etcli.Options{Version: "stock 0.1.0"})
}
