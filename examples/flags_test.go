package examples_test

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	etcli "github.com/locusipse/etcli-go"
)

func Example_flags() {
	type serveArgs struct {
		Name      string        // required
		Host      *string       // absent unless given
		Port      int64         // has a default
		Ratio     float64       // has a default
		Timeout   time.Duration // has a default
		Config    *string       // a path, absent unless given
		LogFormat string        // a choice with a default
		Color     bool          // has a default
		Verbose   int           // a count
		Tag       []string      // a list
	}

	serve := etcli.Cmd{
		Name: "serve",
		Desc: "Start the service",
		Flags: []etcli.Flag{
			{Long: "--name", Aliases: []string{"--service"}, Required: true, Desc: "Service name"},
			{Long: "--host", Env: "FLAGDEMO_HOST", Desc: "Address to bind"},
			{Long: "--port", Short: 'p', Kind: etcli.Int, Default: int64(8000), ValueName: "PORT", Desc: "Port to listen on"},
			{Long: "--ratio", Kind: etcli.Float, Default: 0.5, Desc: "Share of traffic to sample"},
			{Long: "--timeout", Kind: etcli.Duration, Default: 30 * time.Second, Desc: "Request timeout"},
			{Long: "--config", Short: 'c', Kind: etcli.Path, Desc: "Configuration file"},
			{Long: "--log-format", Kind: etcli.Choice, Choices: []string{"text", "json", "logfmt"}, Default: "text", Desc: "Log line format"},
			{Long: "--color", Kind: etcli.Bool, Default: true, Desc: "Colour the logs"},
			{Long: "--verbose", Short: 'v', Kind: etcli.Bool, Count: true, Desc: "More output; repeat for more"},
			{Long: "--tag", Short: 't', List: true, Desc: "Tag to attach; repeatable"},
		},
		Run: etcli.Handle(func(ctx context.Context, a *serveArgs) error {
			show := func(p *string) string {
				if p == nil {
					return "(none)"
				}
				return *p
			}
			fmt.Println("name      ", a.Name)
			fmt.Println("host      ", show(a.Host))
			fmt.Println("port      ", a.Port)
			fmt.Println("ratio     ", a.Ratio)
			fmt.Println("timeout   ", a.Timeout)
			fmt.Println("config    ", show(a.Config))
			fmt.Println("log-format", a.LogFormat)
			fmt.Println("color     ", a.Color)
			fmt.Println("verbose   ", a.Verbose)
			fmt.Println("tag       ", a.Tag)
			return nil
		}),
	}
	root := etcli.Cmd{Name: "flagdemo", Cmds: []etcli.Cmd{serve}}

	run(root, "serve", "--name", "api")
	run(root, "serve", "--service", "api", "-p", "8080", "--ratio=0.25", "--timeout", "2m",
		"-c", "app.toml", "--log-format", "json", "--no-color", "-vvv", "-t", "a", "--tag=b", "-tc")
	run(root, "serve")
	run(root, "serve", "--name", "api", "--port", "http")
	run(root, "serve", "--name", "api", "--log-format", "jsn")
	run(root, "serve", "--name", "api", "--colour")
	run(root, "serve", "--name", "api", "--port", "1", "--port", "2")

	// Output:
	// $ flagdemo serve --name api
	// name       api
	// host       (none)
	// port       8000
	// ratio      0.5
	// timeout    30s
	// config     (none)
	// log-format text
	// color      true
	// verbose    0
	// tag        []
	// $ flagdemo serve --service api -p 8080 --ratio=0.25 --timeout 2m -c app.toml --log-format json --no-color -vvv -t a --tag=b -tc
	// name       api
	// host       (none)
	// port       8080
	// ratio      0.25
	// timeout    2m0s
	// config     app.toml
	// log-format json
	// color      false
	// verbose    3
	// tag        [a b c]
	// $ flagdemo serve
	// error: required flag missing: --name
	// exit 2
	// $ flagdemo serve --name api --port http
	// error: invalid value: --port (got http)
	// exit 2
	// $ flagdemo serve --name api --log-format jsn
	// error: invalid value: --log-format (got jsn); did you mean json?
	// exit 2
	// $ flagdemo serve --name api --colour
	// error: unknown flag (got --colour); did you mean --color?
	// exit 2
	// $ flagdemo serve --name api --port 1 --port 2
	// error: flag specified more than once: --port
	// exit 2
}

func Example_flagGroups() {
	type exportArgs struct {
		Json   *bool
		Csv    *bool
		Out    *string
		Stdout *bool
	}

	export := etcli.Cmd{
		Name: "export",
		Desc: "Write the report",
		Flags: []etcli.Flag{
			{Long: "--json", Kind: etcli.Bool, Desc: "As JSON"},
			{Long: "--csv", Kind: etcli.Bool, Desc: "As CSV"},
			{Long: "--out", Kind: etcli.Path, Desc: "Write to a file"},
			{Long: "--stdout", Kind: etcli.Bool, Desc: "Write to standard output"},
		},
		FlagGroups: []etcli.FlagGroup{
			{Name: "format", Mode: etcli.RequiredExactlyOne, Flags: []string{"--json", "--csv"}, Desc: "Output format"},
			{Name: "target", Mode: etcli.MutuallyExclusive, Flags: []string{"--out", "--stdout"}, Desc: "Where to write"},
		},
		Run: etcli.Handle(func(ctx context.Context, a *exportArgs) error {
			fmt.Println("exported")
			return nil
		}),
	}
	root := etcli.Cmd{Name: "reports", Cmds: []etcli.Cmd{export}}

	run(root, "export", "--json")
	run(root, "export")
	run(root, "export", "--json", "--csv")
	run(root, "export", "--csv", "--out", "r.csv", "--stdout")
	run(root, "export", "--help")
	// Output:
	// $ reports export --json
	// exported
	// $ reports export
	// error: flag group violation: format (required_exactly_one) [--json, --csv] [in: reports export]
	// exit 2
	// $ reports export --json --csv
	// error: flag group violation: format (required_exactly_one) [--json, --csv] [in: reports export]
	// exit 2
	// $ reports export --csv --out r.csv --stdout
	// error: flag group violation: target (mutually_exclusive) [--out, --stdout] [in: reports export]
	// exit 2
	// $ reports export --help
	// export
	//
	//   Write the report
	//
	// USAGE:
	//   export [flags]
	//
	// FLAGS:
	//   --json                (bool) — As JSON
	//   --csv                 (bool) — As CSV
	//   --out                 (path) — Write to a file
	//   --stdout              (bool) — Write to standard output
	//
	// FLAG GROUPS:
	//   format              exactly one required: --json, --csv — Output format
	//   target              mutually exclusive: --out, --stdout — Where to write
}

func Example_positionals() {
	type copyArgs struct {
		Src   string
		Dst   string
		Limit *int64
		More  []string
	}

	cp := etcli.Cmd{
		Name: "copy",
		Desc: "Copy a file",
		Positionals: []etcli.Positional{
			{Name: "src", Kind: etcli.Path, Desc: "Source"},
			{Name: "dst", Kind: etcli.Path, Desc: "Destination"},
			{Name: "limit", Kind: etcli.Int, Optional: true, Desc: "Largest size to copy"},
		},
		Rest: "more",
		Run: etcli.Handle(func(ctx context.Context, a *copyArgs) error {
			limit := "none"
			if a.Limit != nil {
				limit = fmt.Sprint(*a.Limit)
			}
			fmt.Printf("%s -> %s, limit %s, more %v\n", a.Src, a.Dst, limit, a.More)
			return nil
		}),
	}
	root := etcli.Cmd{Name: "tool", Cmds: []etcli.Cmd{cp}}

	run(root, "copy", "a", "b")
	run(root, "copy", "a", "b", "-5", "x", "y")
	run(root, "copy", "a")
	run(root, "copy", "a", "b", "big")
	run(root, "copy", "a", "b", "3", "--", "--odd")
	// Output:
	// $ tool copy a b
	// a -> b, limit none, more []
	// $ tool copy a b -5 x y
	// a -> b, limit -5, more [x y]
	// $ tool copy a
	// error: required positional missing: <dst>
	// exit 2
	// $ tool copy a b big
	// error: invalid value: <limit> (got big)
	// exit 2
	// $ tool copy a b 3 -- --odd
	// a -> b, limit 3, more [--odd]
}

func Example_validators() {
	type listenArgs struct {
		Port int64
		Name string
	}

	port := func(text string) string {
		if n, err := strconv.Atoi(text); err != nil || n < 1 || n > 65535 {
			return "must be from 1 to 65535"
		}
		return ""
	}
	listen := etcli.Cmd{
		Name: "listen",
		Desc: "Listen on a port",
		Flags: []etcli.Flag{
			{Long: "--port", Kind: etcli.Int, Default: int64(8000), Validator: port, Desc: "Port to listen on"},
		},
		Positionals: []etcli.Positional{{
			Name: "name",
			Validator: func(text string) string {
				if strings.ContainsAny(text, " /") {
					return "no spaces or slashes"
				}
				return ""
			},
		}},
		Run: etcli.Handle(func(ctx context.Context, a *listenArgs) error {
			fmt.Println(a.Name, a.Port)
			return nil
		}),
	}
	root := etcli.Cmd{Name: "tool", Cmds: []etcli.Cmd{listen}}

	run(root, "listen", "--port", "9000", "web")
	run(root, "listen", "--port", "0", "web")
	run(root, "listen", "a/b")
	// Output:
	// $ tool listen --port 9000 web
	// web 9000
	// $ tool listen --port 0 web
	// error: invalid value (must be from 1 to 65535): --port (got 0)
	// exit 2
	// $ tool listen a/b
	// error: invalid value (no spaces or slashes): <name> (got a/b)
	// exit 2
}

func Example_flagForms() {
	type showArgs struct {
		Port    int64
		Color   bool
		Timeout time.Duration
		Level   int64
	}

	show := etcli.Cmd{
		Name: "show",
		Flags: []etcli.Flag{
			{Long: "--port", Short: 'p', Kind: etcli.Int, Default: int64(8000)},
			{Long: "--color", Kind: etcli.Bool, Default: true},
			{Long: "--timeout", Kind: etcli.Duration, Default: 30 * time.Second},
		},
		Positionals: []etcli.Positional{{Name: "level", Kind: etcli.Int}},
		Run: etcli.Handle(func(ctx context.Context, a *showArgs) error {
			fmt.Printf("port %d, color %t, timeout %v, level %d\n", a.Port, a.Color, a.Timeout, a.Level)
			return nil
		}),
	}
	root := etcli.Cmd{Name: "tool", Cmds: []etcli.Cmd{show}}

	run(root, "show", "--port", "9", "1")
	run(root, "show", "--port=9", "1")
	run(root, "show", "-p", "9", "1")
	run(root, "show", "-p9", "1")
	run(root, "show", "1", "--no-color")
	run(root, "show", "1", "--color=false")
	run(root, "show", "1", "--color=maybe")
	run(root, "show", "-5")
	run(root, "show", "--port=-3", "--", "-5")
	run(root, "show", "1", "--timeout", "90")
	run(root, "show", "1", "--timeout", "250ms")
	run(root, "show", "1", "--timeout", "1h30m")
	run(root, "show", "1", "--timeout", "1.5s")
	// Output:
	// $ tool show --port 9 1
	// port 9, color true, timeout 30s, level 1
	// $ tool show --port=9 1
	// port 9, color true, timeout 30s, level 1
	// $ tool show -p 9 1
	// port 9, color true, timeout 30s, level 1
	// $ tool show -p9 1
	// port 9, color true, timeout 30s, level 1
	// $ tool show 1 --no-color
	// port 8000, color false, timeout 30s, level 1
	// $ tool show 1 --color=false
	// port 8000, color false, timeout 30s, level 1
	// $ tool show 1 --color=maybe
	// error: invalid value: --color (got maybe)
	// exit 2
	// $ tool show -5
	// port 8000, color true, timeout 30s, level -5
	// $ tool show --port=-3 -- -5
	// port -3, color true, timeout 30s, level -5
	// $ tool show 1 --timeout 90
	// port 8000, color true, timeout 1m30s, level 1
	// $ tool show 1 --timeout 250ms
	// port 8000, color true, timeout 250ms, level 1
	// $ tool show 1 --timeout 1h30m
	// error: invalid value: --timeout (got 1h30m)
	// exit 2
	// $ tool show 1 --timeout 1.5s
	// error: invalid value: --timeout (got 1.5s)
	// exit 2
}

func Example_flagsEnv() {
	type loginArgs struct {
		Token string
		Host  string
	}

	login := etcli.Cmd{
		Name: "login",
		Flags: []etcli.Flag{
			{Long: "--token", Required: true, Env: "FLAGDEMO_TOKEN", Desc: "Access token"},
			{Long: "--host", Default: "localhost", Env: "FLAGDEMO_HOST", Desc: "Address to log in to"},
		},
		Run: etcli.Handle(func(ctx context.Context, a *loginArgs) error {
			fmt.Println("token", a.Token, "host", a.Host)
			return nil
		}),
	}
	root := etcli.Cmd{Name: "flagdemo", Cmds: []etcli.Cmd{login}}

	// Run reads the environment only when Options.LookupEnv is set.
	env := map[string]string{"FLAGDEMO_TOKEN": "s3cret", "FLAGDEMO_HOST": "example.org"}
	lookup := func(name string) (string, bool) {
		v, ok := env[name]
		return v, ok
	}
	for _, args := range [][]string{{"login"}, {"login", "--host", "::1"}} {
		for _, withEnv := range []bool{false, true} {
			opts := etcli.Options{Args: append([]string{"flagdemo"}, args...), Stdout: os.Stdout, Stderr: os.Stdout}
			if withEnv {
				opts.LookupEnv = lookup
			}
			fmt.Printf("$ %v, environment read: %t\n", args, withEnv)
			etcli.Run(context.Background(), root, opts)
		}
	}

	// Parse never reads the environment; WithEnv adds the values to argv.
	argv := []string{"flagdemo", "login"}
	_, err := etcli.Parse(root, argv)
	fmt.Println(err)
	_, err = etcli.Parse(root, etcli.WithEnv(root, argv, lookup))
	fmt.Println(err)
	fmt.Println(etcli.WithEnv(root, argv, lookup))
	// Output:
	// $ [login], environment read: false
	// error: required flag missing: --token
	// $ [login], environment read: true
	// token s3cret host example.org
	// $ [login --host ::1], environment read: false
	// error: required flag missing: --token
	// $ [login --host ::1], environment read: true
	// token s3cret host ::1
	// required flag missing: --token
	// <nil>
	// [flagdemo login --token s3cret --host example.org]
}
