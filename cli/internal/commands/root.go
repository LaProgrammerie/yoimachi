// Package commands implémente le framework de commandes CLI de Yoimachi.
// Il gère le parsing des arguments, l'affichage de l'aide,
// la suggestion de commandes similaires et le flag --workspace.
package commands

import (
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
)

// Version du CLI Yoimachi (injectée au build).
var Version = "dev"

// CommandFunc est la signature d'une fonction de commande.
type CommandFunc func(ctx *Context) error

// CommandDef décrit une commande enregistrée dans le CLI.
type CommandDef struct {
	Name        string
	Description string
	Run         CommandFunc
}

// Context contient les informations de contexte pour l'exécution d'une commande.
type Context struct {
	Workspace string   // workspace ciblé (flag --workspace)
	Args      []string // arguments restants après le parsing
}

// CLI est le point d'entrée du framework de commandes.
type CLI struct {
	commands map[string]*CommandDef
	order    []string // ordre d'enregistrement pour l'affichage
	stdout   io.Writer
	stderr   io.Writer
}

// New crée une nouvelle instance du CLI.
func New() *CLI {
	return &CLI{
		commands: make(map[string]*CommandDef),
		stdout:   os.Stdout,
		stderr:   os.Stderr,
	}
}

// SetOutput configure les writers de sortie (utile pour les tests).
func (c *CLI) SetOutput(stdout, stderr io.Writer) {
	c.stdout = stdout
	c.stderr = stderr
}

// Register enregistre une commande dans le CLI.
func (c *CLI) Register(name, description string, run CommandFunc) {
	c.commands[name] = &CommandDef{
		Name:        name,
		Description: description,
		Run:         run,
	}
	c.order = append(c.order, name)
}

// Run parse les arguments et exécute la commande correspondante.
// Retourne le code de sortie (0 = succès, 1 = erreur).
func (c *CLI) Run(args []string) int {
	// Parser les flags globaux et extraire la commande
	workspace, cmdName, remaining := c.parseArgs(args)

	// Aucune commande fournie → afficher l'aide
	if cmdName == "" {
		c.printHelp()
		return 0
	}

	// Flag --help explicite
	if cmdName == "help" || cmdName == "--help" || cmdName == "-h" {
		c.printHelp()
		return 0
	}

	// Flag --version
	if cmdName == "version" || cmdName == "--version" || cmdName == "-v" {
		fmt.Fprintf(c.stdout, "yoimachi %s\n", Version)
		return 0
	}

	// Chercher la commande
	cmd, ok := c.commands[cmdName]
	if !ok {
		c.printUnknownCommand(cmdName)
		return 1
	}

	// Exécuter la commande
	ctx := &Context{
		Workspace: workspace,
		Args:      remaining,
	}
	if err := cmd.Run(ctx); err != nil {
		fmt.Fprintf(c.stderr, "erreur: %s\n", err)
		return 1
	}

	return 0
}

// parseArgs extrait le flag --workspace, le nom de commande et les arguments restants.
func (c *CLI) parseArgs(args []string) (workspace, cmdName string, remaining []string) {
	i := 0
	for i < len(args) {
		arg := args[i]

		// Flag --workspace=<valeur>
		if strings.HasPrefix(arg, "--workspace=") {
			workspace = strings.TrimPrefix(arg, "--workspace=")
			i++
			continue
		}

		// Flag --workspace <valeur>
		if arg == "--workspace" || arg == "-w" {
			if i+1 < len(args) {
				workspace = args[i+1]
				i += 2
				continue
			}
			// --workspace sans valeur, on ignore
			i++
			continue
		}

		// Flags spéciaux traités comme des commandes
		if cmdName == "" && (arg == "--help" || arg == "-h" || arg == "--version" || arg == "-v") {
			cmdName = arg
			i++
			continue
		}

		// Premier argument non-flag = nom de commande
		if cmdName == "" && !strings.HasPrefix(arg, "-") {
			cmdName = arg
			i++
			continue
		}

		// Arguments restants
		remaining = append(remaining, arg)
		i++
	}
	return
}

// printHelp affiche l'aide avec la liste des commandes disponibles.
func (c *CLI) printHelp() {
	fmt.Fprintf(c.stdout, "yoimachi — compositeur d'infrastructure orienté application\n\n")
	fmt.Fprintf(c.stdout, "Utilisation:\n")
	fmt.Fprintf(c.stdout, "  yoimachi <commande> [options]\n\n")
	fmt.Fprintf(c.stdout, "Commandes disponibles:\n")

	// Calculer la largeur maximale pour l'alignement
	maxLen := 0
	for _, name := range c.order {
		if len(name) > maxLen {
			maxLen = len(name)
		}
	}

	// Afficher chaque commande avec sa description
	for _, name := range c.order {
		cmd := c.commands[name]
		padding := strings.Repeat(" ", maxLen-len(name)+2)
		fmt.Fprintf(c.stdout, "  %s%s%s\n", cmd.Name, padding, cmd.Description)
	}

	fmt.Fprintf(c.stdout, "\nOptions globales:\n")
	fmt.Fprintf(c.stdout, "  --workspace, -w <nom>  Cibler un workspace spécifique\n")
	fmt.Fprintf(c.stdout, "  --help, -h             Afficher cette aide\n")
	fmt.Fprintf(c.stdout, "  --version, -v          Afficher la version\n")
}

// printUnknownCommand affiche un message d'erreur pour une commande inconnue
// et suggère les commandes les plus proches.
func (c *CLI) printUnknownCommand(name string) {
	fmt.Fprintf(c.stderr, "erreur: commande inconnue '%s'\n", name)

	// Chercher les suggestions
	suggestions := c.suggestCommands(name)
	if len(suggestions) > 0 {
		fmt.Fprintf(c.stderr, "\nVouliez-vous dire ?\n")
		for _, s := range suggestions {
			fmt.Fprintf(c.stderr, "  %s\n", s)
		}
	}

	fmt.Fprintf(c.stderr, "\nExécutez 'yoimachi --help' pour voir les commandes disponibles.\n")
}

// suggestCommands retourne les commandes les plus proches du nom donné,
// en utilisant la distance de Levenshtein et la correspondance par préfixe.
func (c *CLI) suggestCommands(input string) []string {
	type scored struct {
		name  string
		score int
	}

	var candidates []scored
	for name := range c.commands {
		dist := levenshtein(input, name)
		// Seuil : distance <= 3 ou préfixe commun >= 2 caractères
		if dist <= 3 || hasCommonPrefix(input, name, 2) {
			candidates = append(candidates, scored{name: name, score: dist})
		}
	}

	// Trier par score croissant
	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i].score < candidates[j].score
	})

	// Retourner au maximum 3 suggestions
	var result []string
	for i, c := range candidates {
		if i >= 3 {
			break
		}
		result = append(result, c.name)
	}
	return result
}

// levenshtein calcule la distance de Levenshtein entre deux chaînes.
func levenshtein(a, b string) int {
	la, lb := len(a), len(b)
	if la == 0 {
		return lb
	}
	if lb == 0 {
		return la
	}

	// Matrice de distance (optimisée en deux lignes)
	prev := make([]int, lb+1)
	curr := make([]int, lb+1)

	for j := 0; j <= lb; j++ {
		prev[j] = j
	}

	for i := 1; i <= la; i++ {
		curr[0] = i
		for j := 1; j <= lb; j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			curr[j] = min(
				prev[j]+1,      // suppression
				curr[j-1]+1,    // insertion
				prev[j-1]+cost, // substitution
			)
		}
		prev, curr = curr, prev
	}

	return prev[lb]
}

// min retourne le minimum de trois entiers.
func min(a, b, c int) int {
	if a < b {
		if a < c {
			return a
		}
		return c
	}
	if b < c {
		return b
	}
	return c
}

// hasCommonPrefix vérifie si deux chaînes partagent un préfixe commun
// d'au moins minLen caractères.
func hasCommonPrefix(a, b string, minLen int) bool {
	common := 0
	limit := len(a)
	if len(b) < limit {
		limit = len(b)
	}
	for i := 0; i < limit; i++ {
		if a[i] != b[i] {
			break
		}
		common++
	}
	return common >= minLen
}

// RegisterDefaultCommands enregistre toutes les commandes Yoimachi.
// Les commandes principales (validate, generate, plan, up, down) sont implémentées.
// Les commandes secondaires restent en placeholder (tâche 14.3).
func RegisterDefaultCommands(cli *CLI) {
	cli.Register("validate", "Valider la configuration et afficher le rapport", ValidateCommand)
	cli.Register("generate", "Générer les fichiers Terraform depuis la configuration", GenerateCommand)
	cli.Register("plan", "Générer et exécuter terraform plan", PlanCommand)
	cli.Register("up", "Générer et déployer l'infrastructure (terraform apply)", UpCommand)
	cli.Register("down", "Détruire l'infrastructure (terraform destroy)", DownCommand)
	cli.Register("new", "Créer un nouveau projet depuis un template", NewCommand)
	cli.Register("migrate", "Convertir une configuration v1 en v2", MigrateCommand)
	cli.Register("doctor", "Vérifier les prérequis système", DoctorCommand)
	cli.Register("logs", "Afficher les logs des conteneurs du workspace", LogsCommand)
	cli.Register("status", "Afficher l'état courant de l'infrastructure", StatusCommand)
}
