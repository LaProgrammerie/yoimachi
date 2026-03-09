// Package ui — formatage de sortie CLI pour Yoimachi.
// Fournit des fonctions de formatage avec couleurs ANSI et indentation
// pour les erreurs, les rapports de validation et les messages utilisateur.
// Respecte la variable d'environnement NO_COLOR pour désactiver les couleurs.
package ui

import (
	"errors"
	"fmt"
	"os"
	"strings"

	engine "github.com/yoimachi/engine"
)

// Codes ANSI pour les couleurs du terminal.
const (
	colorReset  = "\033[0m"
	colorRed    = "\033[31m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorBlue   = "\033[34m"
	colorBold   = "\033[1m"
)

// Symboles Unicode pour les messages formatés.
const (
	symbolError   = "✗"
	symbolSuccess = "✓"
	symbolWarning = "⚠"
	symbolInfo    = "ℹ"
)

// colorsEnabled retourne true si les couleurs ANSI sont activées.
// Les couleurs sont désactivées si la variable NO_COLOR est définie (non vide).
func colorsEnabled() bool {
	_, set := os.LookupEnv("NO_COLOR")
	return !set
}

// colorize applique un code couleur ANSI à un texte si les couleurs sont activées.
func colorize(color, text string) string {
	if !colorsEnabled() {
		return text
	}
	return color + text + colorReset
}

// bold applique le style gras ANSI à un texte si les couleurs sont activées.
func bold(text string) string {
	return colorize(colorBold, text)
}

// FormatError formate une erreur pour l'affichage terminal.
// Si l'erreur est un *YoimachiError, le formatage inclut la phase,
// le fichier, la ligne, le chemin YAML et la suggestion de correction.
// Pour les autres erreurs, un formatage simple est appliqué.
func FormatError(err error) string {
	if err == nil {
		return ""
	}

	// Vérifier si c'est une YoimachiError
	var yErr *engine.YoimachiError
	if errors.As(err, &yErr) {
		return formatYoimachiError(yErr)
	}

	// Erreur générique
	return colorize(colorRed, symbolError) + " " + err.Error()
}

// formatYoimachiError formate une erreur structurée Yoimachi avec contexte complet.
func formatYoimachiError(e *engine.YoimachiError) string {
	var b strings.Builder

	// Ligne principale : symbole + phase + message
	b.WriteString(colorize(colorRed, symbolError))
	b.WriteString(" ")
	b.WriteString(bold(fmt.Sprintf("[%s]", e.Phase)))
	b.WriteString(" ")
	b.WriteString(e.Message)
	b.WriteString("\n")

	// Contexte : fichier et ligne
	if e.File != "" {
		b.WriteString("  ")
		b.WriteString(colorize(colorBlue, "fichier"))
		b.WriteString(": ")
		b.WriteString(e.File)
		if e.Line > 0 {
			b.WriteString(fmt.Sprintf(":%d", e.Line))
		}
		b.WriteString("\n")
	}

	// Contexte : chemin YAML
	if e.Path != "" {
		b.WriteString("  ")
		b.WriteString(colorize(colorBlue, "chemin"))
		b.WriteString(" : ")
		b.WriteString(e.Path)
		b.WriteString("\n")
	}

	// Contexte : workspace
	if e.Workspace != "" {
		b.WriteString("  ")
		b.WriteString(colorize(colorBlue, "workspace"))
		b.WriteString(": ")
		b.WriteString(e.Workspace)
		b.WriteString("\n")
	}

	// Suggestion de correction
	if e.Hint != "" {
		b.WriteString("  ")
		b.WriteString(colorize(colorYellow, "conseil"))
		b.WriteString(": ")
		b.WriteString(e.Hint)
		b.WriteString("\n")
	}

	return b.String()
}

// FormatValidationErrors formate un rapport de validation pour l'affichage terminal.
// Chaque erreur est affichée avec son chemin YAML, son message,
// et les valeurs attendue/obtenue si disponibles.
func FormatValidationErrors(errs []engine.ValidationError) string {
	if len(errs) == 0 {
		return FormatSuccess("Aucune erreur de validation")
	}

	var b strings.Builder

	// En-tête du rapport
	header := fmt.Sprintf("Validation échouée avec %d erreur(s) :", len(errs))
	b.WriteString(colorize(colorRed, bold(header)))
	b.WriteString("\n\n")

	// Détail de chaque erreur
	for i, ve := range errs {
		b.WriteString(fmt.Sprintf("  %s %d. ", colorize(colorRed, symbolError), i+1))

		// Chemin YAML en gras
		if ve.Path != "" {
			b.WriteString(bold(ve.Path))
			b.WriteString(" — ")
		}
		b.WriteString(ve.Message)
		b.WriteString("\n")

		// Valeur attendue
		if ve.Expected != "" {
			b.WriteString("     ")
			b.WriteString(colorize(colorGreen, "attendu"))
			b.WriteString(": ")
			b.WriteString(ve.Expected)
			b.WriteString("\n")
		}

		// Valeur obtenue
		if ve.Got != "" {
			b.WriteString("     ")
			b.WriteString(colorize(colorRed, "obtenu"))
			b.WriteString(" : ")
			b.WriteString(ve.Got)
			b.WriteString("\n")
		}

		// Workspace concerné
		if ve.Workspace != "" {
			b.WriteString("     ")
			b.WriteString(colorize(colorBlue, "workspace"))
			b.WriteString(": ")
			b.WriteString(ve.Workspace)
			b.WriteString("\n")
		}

		// Séparateur entre erreurs (sauf la dernière)
		if i < len(errs)-1 {
			b.WriteString("\n")
		}
	}

	return b.String()
}

// FormatSuccess formate un message de succès avec un symbole vert.
func FormatSuccess(message string) string {
	return colorize(colorGreen, symbolSuccess) + " " + message
}

// FormatWarning formate un message d'avertissement avec un symbole jaune.
func FormatWarning(message string) string {
	return colorize(colorYellow, symbolWarning) + " " + message
}

// FormatInfo formate un message d'information avec un symbole bleu.
func FormatInfo(message string) string {
	return colorize(colorBlue, symbolInfo) + " " + message
}
