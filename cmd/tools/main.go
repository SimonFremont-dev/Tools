// Command tools scaffolds projects from the templates in this repository.
package main

import (
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"tools"
	"tools/command"
	"tools/env"
)

const (
	minArgs   = 2
	exitUsage = 2
)

var (
	errNewProjectArg = errors.New("new: expected exactly one project name")
	errApplyStageArg = errors.New("apply: expected exactly one stage")
)

func main() {
	log.SetFlags(0)

	if len(os.Args) < minArgs {
		usage()
		os.Exit(exitUsage)
	}

	var err error

	switch os.Args[1] {
	case "list":
		err = cmdList()
	case "new":
		err = cmdNew(os.Args[minArgs:])
	case "apply":
		err = cmdApply(os.Args[minArgs:])
	default:
		usage()
		os.Exit(exitUsage)
	}

	if err != nil {
		log.Fatal(err)
	}
}

func usage() {
	fmt.Print(`tools - scaffold projects from the templates in this repo

Usage:
  tools list
  tools new <project> --lang go --db postgres[,mysql] [--module PATH] [--dir DIR] [--tools-dir PATH]
           [--stages dev,quality] [--git] [--force]
           --git also points core.hooksPath at githooks/ when the quality stage is applied
  tools apply <stage> --dir DIR [--lang go] [--db postgres[,mysql]] [--project NAME] [--force] [--tools-dir PATH]

new/apply register .hooks/hooks.json into .vibe/settings.json when the
project ships an AI hooks manifest

Environment:
  TOOLS_LANG   default language for --lang (default "go")
  TOOLS_DB     default database for --db (default "postgres")
`)
}

func cmdList() error {
	stages, err := tools.Stages()
	if err != nil {
		return fmt.Errorf("list stages: %w", err)
	}

	langs, err := tools.Langs()
	if err != nil {
		return fmt.Errorf("list languages: %w", err)
	}

	dbs, err := tools.DBs()
	if err != nil {
		return fmt.Errorf("list databases: %w", err)
	}

	fmt.Println("stages:              ", strings.Join(stages, ", "))
	fmt.Println("bootstrap languages: ", strings.Join(langs, ", "))
	fmt.Println("databases:           ", strings.Join(dbs, ", "))

	return nil
}

func cmdNew(args []string) error {
	flagSet := flag.NewFlagSet("new", flag.ExitOnError)
	lang := flagSet.String("lang", env.Get("TOOLS_LANG", "go"), "language template")
	database := flagSet.String("db", env.Get("TOOLS_DB", "postgres"), "db overlay(s), comma-separated (postgres,mysql)")
	module := flagSet.String("module", "", "module path (default: project name)")
	dir := flagSet.String("dir", "", "target directory (default: ./<project>)")
	stages := flagSet.String("stages", "", "comma-separated extra stages (dev,quality,...)")
	gitInit := flagSet.Bool("git", false, "run git init in the new project and enable its githooks")
	force := flagSet.Bool("force", false, "overwrite existing files")
	toolsDir := flagSet.String("tools-dir", "", "path to Tools repo for symlinking hooks, skills, rules")

	positional, err := parseArgs(flagSet, args)
	if err != nil {
		return fmt.Errorf("new: %w", err)
	}

	if len(positional) != 1 {
		return errNewProjectArg
	}

	project := positional[0]

	target := *dir
	if target == "" {
		target = project
	}

	var extra []string
	if *stages != "" {
		extra = strings.Split(*stages, ",")
	}

	vars := tools.DefaultVars(project, *module, *lang, *database)

	err = tools.New(project, *lang, *database, extra, target, vars, *force, *toolsDir)
	if err != nil {
		return fmt.Errorf("new: %w", err)
	}

	fmt.Println("created", target)

	return setupProject(target, *gitInit)
}

// setupProject finishes a new project: register the AI hooks from
// .hooks/hooks.json into the agent settings, then optionally git init and
// point core.hooksPath at githooks/ when the quality stage was applied.
func setupProject(target string, gitInit bool) error {
	err := tools.SetupAIHooks(target)
	if err != nil {
		return fmt.Errorf("new: setup AI hooks: %w", err)
	}

	if !gitInit {
		return nil
	}

	err = command.RunIn(target, "git", "init")
	if err != nil {
		return fmt.Errorf("new: git init: %w", err)
	}

	_, statErr := os.Stat(filepath.Join(target, "githooks"))
	if statErr == nil {
		err = command.RunIn(target, "git", "config", "core.hooksPath", "githooks")
		if err != nil {
			return fmt.Errorf("new: git config core.hooksPath: %w", err)
		}
	}

	return nil
}

func cmdApply(args []string) error {
	flagSet := flag.NewFlagSet("apply", flag.ExitOnError)
	dir := flagSet.String("dir", ".", "project directory")
	lang := flagSet.String("lang", env.Get("TOOLS_LANG", "go"), "language template")
	database := flagSet.String("db", env.Get("TOOLS_DB", "postgres"), "db overlay(s), comma-separated (postgres,mysql)")
	project := flagSet.String("project", "", "project name for placeholders (default: base name of --dir)")
	toolsDir := flagSet.String("tools-dir", "", "path to Tools repo for symlinking hooks, skills, rules")
	force := flagSet.Bool("force", false, "overwrite existing files")

	positional, err := parseArgs(flagSet, args)
	if err != nil {
		return fmt.Errorf("apply: %w", err)
	}

	if len(positional) != 1 {
		return errApplyStageArg
	}

	if *project == "" {
		abs, err := filepath.Abs(*dir)
		if err != nil {
			return fmt.Errorf("apply: resolve dir: %w", err)
		}

		*project = filepath.Base(abs)
	}

	vars := tools.DefaultVars(*project, *project, *lang, *database)

	err = tools.Apply(positional[0], *lang, *database, *dir, vars, *force, *toolsDir)
	if err != nil {
		return fmt.Errorf("apply %s: %w", positional[0], err)
	}

	err = tools.SetupAIHooks(*dir)
	if err != nil {
		return fmt.Errorf("apply %s: setup AI hooks: %w", positional[0], err)
	}

	return nil
}

// parseArgs parses flags interspersed with positional arguments and returns
// the positional arguments in order.
func parseArgs(flagSet *flag.FlagSet, args []string) ([]string, error) {
	var positional []string

	for len(args) > 0 {
		err := flagSet.Parse(args)
		if err != nil {
			return nil, fmt.Errorf("parse flags: %w", err)
		}

		rest := flagSet.Args()
		if len(rest) == 0 {
			return positional, nil
		}

		positional = append(positional, rest[0])
		args = rest[1:]
	}

	return positional, nil
}
