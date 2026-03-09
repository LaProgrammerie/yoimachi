package commands

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
)

// newTestCLI crée un CLI de test avec les commandes par défaut
// et des writers capturés.
func newTestCLI() (*CLI, *bytes.Buffer, *bytes.Buffer) {
	cli := New()
	RegisterDefaultCommands(cli)
	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}
	cli.SetOutput(stdout, stderr)
	return cli, stdout, stderr
}

// --- Tests du parsing des arguments ---

func TestParseArgs_WorkspaceFlag(t *testing.T) {
	tests := []struct {
		name      string
		args      []string
		wantWS    string
		wantCmd   string
		wantArgs  []string
	}{
		{
			name:    "--workspace=valeur avant commande",
			args:    []string{"--workspace=prod", "validate"},
			wantWS:  "prod",
			wantCmd: "validate",
		},
		{
			name:    "--workspace valeur séparée",
			args:    []string{"--workspace", "dev", "generate"},
			wantWS:  "dev",
			wantCmd: "generate",
		},
		{
			name:    "-w raccourci",
			args:    []string{"-w", "local", "plan"},
			wantWS:  "local",
			wantCmd: "plan",
		},
		{
			name:    "workspace après commande",
			args:    []string{"up", "--workspace=staging"},
			wantWS:  "staging",
			wantCmd: "up",
		},
		{
			name:    "pas de workspace",
			args:    []string{"validate"},
			wantWS:  "",
			wantCmd: "validate",
		},
		{
			name:    "aucun argument",
			args:    []string{},
			wantWS:  "",
			wantCmd: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cli := New()
			ws, cmd, _ := cli.parseArgs(tt.args)
			if ws != tt.wantWS {
				t.Errorf("workspace = %q, want %q", ws, tt.wantWS)
			}
			if cmd != tt.wantCmd {
				t.Errorf("command = %q, want %q", cmd, tt.wantCmd)
			}
		})
	}
}

// --- Tests de l'affichage de l'aide ---

func TestHelp_NoCommand(t *testing.T) {
	cli, stdout, _ := newTestCLI()
	code := cli.Run([]string{})

	if code != 0 {
		t.Errorf("code de sortie = %d, want 0", code)
	}

	output := stdout.String()

	// Vérifier que l'aide contient le titre
	if !strings.Contains(output, "yoimachi") {
		t.Error("l'aide ne contient pas 'yoimachi'")
	}

	// Vérifier que toutes les commandes sont listées
	expectedCmds := []string{"validate", "generate", "plan", "up", "down", "new", "migrate", "doctor", "logs", "status"}
	for _, cmd := range expectedCmds {
		if !strings.Contains(output, cmd) {
			t.Errorf("l'aide ne contient pas la commande '%s'", cmd)
		}
	}

	// Vérifier que le flag --workspace est documenté
	if !strings.Contains(output, "--workspace") {
		t.Error("l'aide ne documente pas le flag --workspace")
	}
}

func TestHelp_ExplicitFlag(t *testing.T) {
	flags := []string{"--help", "-h", "help"}
	for _, flag := range flags {
		t.Run(flag, func(t *testing.T) {
			cli, stdout, _ := newTestCLI()
			code := cli.Run([]string{flag})

			if code != 0 {
				t.Errorf("code de sortie = %d, want 0", code)
			}
			if !strings.Contains(stdout.String(), "Commandes disponibles") {
				t.Error("l'aide ne contient pas 'Commandes disponibles'")
			}
		})
	}
}

// --- Tests des commandes inconnues et suggestions ---

func TestUnknownCommand_ErrorMessage(t *testing.T) {
	cli, _, stderr := newTestCLI()
	code := cli.Run([]string{"foobar"})

	if code != 1 {
		t.Errorf("code de sortie = %d, want 1", code)
	}

	output := stderr.String()
	if !strings.Contains(output, "commande inconnue 'foobar'") {
		t.Errorf("message d'erreur inattendu: %s", output)
	}
}

func TestUnknownCommand_SuggestsClose(t *testing.T) {
	tests := []struct {
		input      string
		wantSuggest string
	}{
		{"validat", "validate"},
		{"genrate", "generate"},
		{"pln", "plan"},
		{"statu", "status"},
		{"donw", "down"},
		{"losg", "logs"},
		{"ne", "new"},
		{"migrat", "migrate"},
		{"docto", "doctor"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			cli, _, stderr := newTestCLI()
			cli.Run([]string{tt.input})

			output := stderr.String()
			if !strings.Contains(output, tt.wantSuggest) {
				t.Errorf("pour '%s', suggestion '%s' absente dans: %s", tt.input, tt.wantSuggest, output)
			}
		})
	}
}

func TestUnknownCommand_NoSuggestionForVeryDifferent(t *testing.T) {
	cli, _, stderr := newTestCLI()
	cli.Run([]string{"zzzzzzzzz"})

	output := stderr.String()
	// Doit contenir le message d'erreur mais pas de suggestion
	if !strings.Contains(output, "commande inconnue") {
		t.Error("message d'erreur absent")
	}
	if strings.Contains(output, "Vouliez-vous dire") {
		t.Error("ne devrait pas suggérer pour une commande très différente")
	}
}

// --- Tests de la distance de Levenshtein ---

func TestLevenshtein(t *testing.T) {
	tests := []struct {
		a, b string
		want int
	}{
		{"", "", 0},
		{"abc", "", 3},
		{"", "abc", 3},
		{"abc", "abc", 0},
		{"abc", "abd", 1},
		{"validate", "validat", 1},
		{"plan", "pln", 1},
		{"generate", "genrate", 1},
		{"status", "statu", 1},
		{"kitten", "sitting", 3},
	}

	for _, tt := range tests {
		t.Run(tt.a+"_"+tt.b, func(t *testing.T) {
			got := levenshtein(tt.a, tt.b)
			if got != tt.want {
				t.Errorf("levenshtein(%q, %q) = %d, want %d", tt.a, tt.b, got, tt.want)
			}
		})
	}
}

// --- Tests du préfixe commun ---

func TestHasCommonPrefix(t *testing.T) {
	tests := []struct {
		a, b   string
		minLen int
		want   bool
	}{
		{"validate", "val", 2, true},
		{"generate", "gen", 2, true},
		{"plan", "pl", 2, true},
		{"abc", "xyz", 2, false},
		{"a", "ab", 2, false},
	}

	for _, tt := range tests {
		t.Run(tt.a+"_"+tt.b, func(t *testing.T) {
			got := hasCommonPrefix(tt.a, tt.b, tt.minLen)
			if got != tt.want {
				t.Errorf("hasCommonPrefix(%q, %q, %d) = %v, want %v", tt.a, tt.b, tt.minLen, got, tt.want)
			}
		})
	}
}

// --- Tests d'exécution de commande ---

func TestRun_CommandExecuted(t *testing.T) {
	cli := New()
	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}
	cli.SetOutput(stdout, stderr)

	executed := false
	var capturedCtx *Context
	cli.Register("test", "commande de test", func(ctx *Context) error {
		executed = true
		capturedCtx = ctx
		return nil
	})

	code := cli.Run([]string{"--workspace=prod", "test", "--extra"})

	if code != 0 {
		t.Errorf("code de sortie = %d, want 0", code)
	}
	if !executed {
		t.Error("la commande n'a pas été exécutée")
	}
	if capturedCtx.Workspace != "prod" {
		t.Errorf("workspace = %q, want %q", capturedCtx.Workspace, "prod")
	}
	if len(capturedCtx.Args) != 1 || capturedCtx.Args[0] != "--extra" {
		t.Errorf("args = %v, want [--extra]", capturedCtx.Args)
	}
}

func TestRun_CommandError(t *testing.T) {
	cli := New()
	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}
	cli.SetOutput(stdout, stderr)

	cli.Register("fail", "commande qui échoue", func(ctx *Context) error {
		return fmt.Errorf("quelque chose a échoué")
	})

	code := cli.Run([]string{"fail"})

	if code != 1 {
		t.Errorf("code de sortie = %d, want 1", code)
	}
	if !strings.Contains(stderr.String(), "quelque chose a échoué") {
		t.Errorf("message d'erreur inattendu: %s", stderr.String())
	}
}

// --- Test de la version ---

func TestVersion(t *testing.T) {
	cli, stdout, _ := newTestCLI()
	code := cli.Run([]string{"--version"})

	if code != 0 {
		t.Errorf("code de sortie = %d, want 0", code)
	}
	if !strings.Contains(stdout.String(), "yoimachi") {
		t.Error("la sortie ne contient pas 'yoimachi'")
	}
}
