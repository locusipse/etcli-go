package examples_test

import (
	"context"
	"errors"
	"fmt"
	"os"

	etcli "github.com/locusipse/etcli-go"
)

func Example_handlers() {
	type assignArgs struct {
		DryRun   bool     // --dry-run, with its default
		Assignee *string  // --assignee, absent unless given
		Label    []string // --label, a list
		Verbose  int      // --verbose, a count
		TaskID   string   `etcli:"task-id"` // <task-id>, bound by a tag
	}

	assign := etcli.Cmd{
		Name: "assign",
		Desc: "Assign a task",
		Flags: []etcli.Flag{
			{Long: "--dry-run", Kind: etcli.Bool, Default: false, Desc: "Show what would change"},
			{Long: "--assignee", Desc: "Who gets the task"},
			{Long: "--label", List: true, Desc: "Label to add; repeatable"},
			{Long: "--verbose", Short: 'v', Kind: etcli.Bool, Count: true, Desc: "More output"},
		},
		Positionals: []etcli.Positional{{Name: "task-id", Desc: "The task"}},
		Run: etcli.Handle(func(ctx context.Context, a *assignArgs) error {
			who := "nobody"
			if a.Assignee != nil {
				who = *a.Assignee
			}
			fmt.Printf("task %s to %s, labels %v, dry run %t, verbosity %d\n",
				a.TaskID, who, a.Label, a.DryRun, a.Verbose)
			return nil
		}),
	}
	root := etcli.Cmd{Name: "tasks", Cmds: []etcli.Cmd{assign}}

	run(root, "assign", "T-7")
	run(root, "assign", "--dry-run", "--assignee", "ana", "--label", "bug", "--label", "ui", "-vv", "T-7")
	// Output:
	// $ tasks assign T-7
	// task T-7 to nobody, labels [], dry run false, verbosity 0
	// $ tasks assign --dry-run --assignee ana --label bug --label ui -vv T-7
	// task T-7 to ana, labels [bug ui], dry run true, verbosity 2
}

func Example_handlersDefects() {
	type wrongArgs struct {
		DryRun string  // a bool flag wants a bool
		Extra  int     // not named by the tree: left at zero
		Other  *string `etcli:"--other"` // names no flag of the command
	}

	cmd := etcli.Cmd{
		Name: "tasks",
		Cmds: []etcli.Cmd{{
			Name: "assign",
			Flags: []etcli.Flag{
				{Long: "--dry-run", Kind: etcli.Bool, Default: false},
				{Long: "--assignee"},
			},
			Positionals: []etcli.Positional{{Name: "task-id"}},
			Run:         etcli.Handle(func(ctx context.Context, a *wrongArgs) error { return nil }),
		}},
	}

	err := etcli.Check(cmd)
	var defects *etcli.CheckError
	if errors.As(err, &defects) {
		for _, d := range defects.Defects {
			fmt.Println(d)
		}
	}
	// Output:
	// check: tasks assign: handler: field Other: tag etcli:"--other" names no flag or positional of this command
	// check: tasks assign: handler: field DryRun has type string; flag --dry-run wants bool
	// check: tasks assign: handler: flag --assignee has no field; want Assignee of type *string
	// check: tasks assign: handler: positional task-id has no field; want TaskId of type string
}

func Example_handlersParse() {
	type showArgs struct {
		Id string
	}

	root := etcli.Cmd{
		Name: "tasks",
		Cmds: []etcli.Cmd{{
			Name:        "show",
			Positionals: []etcli.Positional{{Name: "id"}},
			Run: etcli.Handle(func(ctx context.Context, a *showArgs) error {
				return fmt.Errorf("no task %s", a.Id)
			}),
		}},
	}

	// Parse fills the struct and returns it without calling the handler.
	res, err := etcli.Parse(root, []string{"tasks", "show", "T-7"})
	if err != nil {
		fmt.Println(err)
		return
	}
	args := res.Args.(*showArgs)
	fmt.Println(res.Path, args.Id)

	// Dispatch calls the handler and returns its error unchanged.
	err = etcli.Dispatch(context.Background(), root, []string{"tasks", "show", "T-7"}, os.Stdout)
	fmt.Println(err)
	// Output:
	// [show] T-7
	// no task T-7
}
