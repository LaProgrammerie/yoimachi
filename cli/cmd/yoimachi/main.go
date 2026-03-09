// Package main est le point d'entrée du CLI Yoimachi.
// Il initialise le framework de commandes et délègue l'exécution
// au package commands.
package main

import (
	"os"

	"github.com/yoimachi/cli/internal/commands"
)

func main() {
	cli := commands.New()
	commands.RegisterDefaultCommands(cli)
	code := cli.Run(os.Args[1:])
	os.Exit(code)
}
