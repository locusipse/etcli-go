package organized_test

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"testing"

	etcli "github.com/locusipse/etcli-go"
	"github.com/locusipse/etcli-go/examples/organized"
)

// newApp is the app of one test: a fresh inventory and a buffer.
func newApp() (*organized.App, *bytes.Buffer) {
	out := &bytes.Buffer{}
	return &organized.App{Out: out, Inventory: organized.Seeded()}, out
}

func TestTree(t *testing.T) {
	app, _ := newApp()
	if err := etcli.Check(organized.Root(app)); err != nil {
		t.Fatal(err)
	}
}

func Example() {
	app, out := newApp()
	root := organized.Root(app)

	for _, line := range []string{
		"items list --low 10",
		"items add -v washer 40 --tag hardware",
		"items add bolt 1",
		"tags list",
	} {
		var stderr bytes.Buffer
		code := etcli.Run(context.Background(), root, etcli.Options{
			Args:   append([]string{"stock"}, strings.Fields(line)...),
			Stdout: out,
			Stderr: &stderr,
		})
		fmt.Printf("$ stock %s\n%s%s", line, out.String(), stderr.String())
		if code != 0 {
			fmt.Println("exit", code)
		}
		out.Reset()
	}
	// Output:
	// $ stock items list --low 10
	// glue      3  supplies
	// nut       8  hardware
	// $ stock items add -v washer 40 --tag hardware
	// 4 items in stock
	// added 40 washer
	// $ stock items add bolt 1
	// error: bolt: item already exists
	// exit 1
	// $ stock tags list
	// hardware
	// supplies
}
