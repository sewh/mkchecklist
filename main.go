package main

import (
	"context"
	"fmt"
	"mkchecklist/memos"
	"os"
	"strings"

	"github.com/cbroglie/mustache"
	"github.com/fatih/color"
	"github.com/urfave/cli/v3"
)

func newApp() *cli.Command {
	return &cli.Command{
		Name:  "mkchecklist",
		Usage: "Creates checklists and optionally uploads them to a Memos instance",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:      "file",
				Aliases:   []string{"f"},
				Usage:     "Path to moustache template",
				Required:  true,
				TakesFile: true,
			},
			&cli.BoolFlag{
				Name:    "publish",
				Aliases: []string{"p"},
				Usage:   "Publish to Memos (will prompt unless --yes is set)",
			},
			&cli.BoolFlag{
				Name:    "yes",
				Aliases: []string{"y"},
				Usage:   "Publish to Memos automatically, without prompting",
			},
			&cli.StringFlag{
				Name:    "url",
				Aliases: []string{"u"},
				Usage:   "URL to Memos instance (when using --publish)",
				Sources: cli.EnvVars("MKCHECKLIST_URL"),
			},
			&cli.StringFlag{
				Name:    "auth-token",
				Aliases: []string{"t"},
				Usage:   "Memos API authorization token (when using --publish)",
				Sources: cli.EnvVars("MKCHECKLIST_AUTHTOKEN"),
			},
		},
		Action: cliEntry,
	}
}

func askUserToProceed(checklist string) bool {
	heading := color.New(color.Underline, color.Bold)

	heading.Println("\nRendered Checklist")
	fmt.Print(checklist)

	heading.Printf("\nProceed?\n\n")
	fmt.Print("(y/n) ")
	var response string
	fmt.Scan(&response)

	return strings.ToLower(strings.TrimSpace(response)) == "y"
}

func cliEntry(ctx context.Context, cmd *cli.Command) error {

	// get rendered checklist
	checklist, err := mustache.RenderFile(cmd.String("file"))
	if err != nil {
		return fmt.Errorf("error while rendereding checklist file: %w", err)
	}

	if cmd.Bool("publish") {
		// pubish to memos
		if cmd.Bool("yes") || askUserToProceed(checklist) {
			if err = memos.CreatePost(cmd.String("url"), cmd.String("auth-token"), checklist); err != nil {
				return err
			} else {
				fmt.Println("Published!")
			}
		}
	} else {
		// output the checklist to the screen
		fmt.Print(checklist)
	}

	return nil
}

func main() {
	if err := newApp().Run(context.Background(), os.Args); err != nil {
		fmt.Printf("error: %s\n", err.Error())
		os.Exit(1)
	}
}
