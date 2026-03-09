// Package ui — tests du formatage de sortie CLI.
package ui

import (
	"errors"
	"strings"
	"testing"

	engine "github.com/yoimachi/engine"
)

// setNoColor active ou désactive NO_COLOR pour les tests.
func setNoColor(t *testing.T, enabled bool) {
	t.Helper()
	if enabled {
		t.Setenv("NO_COLOR", "1")
	}
	// Si enabled=false, on ne fait rien : par défaut NO_COLOR n'est pas défini
	// dans l'environnement de test (t.Setenv nettoie automatiquement).
}

// --- Tests FormatError ---

func TestFormatError_Nil(t *testing.T) {
	result := FormatError(nil)
	if result != "" {
		t.Errorf("FormatError(nil) = %q, attendu chaîne vide", result)
	}
}

func TestFormatError_GenericError_NoColor(t *testing.T) {
	setNoColor(t, true)
	err := errors.New("quelque chose a échoué")
	result := FormatError(err)

	if !strings.Contains(result, symbolError) {
		t.Errorf("résultat devrait contenir le symbole d'erreur %q, obtenu: %q", symbolError, result)
	}
	if !strings.Contains(result, "quelque chose a échoué") {
		t.Errorf("résultat devrait contenir le message d'erreur, obtenu: %q", result)
	}
	// Pas de codes ANSI en mode NO_COLOR
	if strings.Contains(result, "\033[") {
		t.Errorf("résultat ne devrait pas contenir de codes ANSI en mode NO_COLOR, obtenu: %q", result)
	}
}

func TestFormatError_GenericError_WithColor(t *testing.T) {
	// S'assurer que NO_COLOR n'est pas défini
	result := FormatError(errors.New("erreur test"))

	if !strings.Contains(result, "erreur test") {
		t.Errorf("résultat devrait contenir le message, obtenu: %q", result)
	}
}

func TestFormatError_YoimachiError_Full(t *testing.T) {
	setNoColor(t, true)
	err := &engine.YoimachiError{
		Phase:     "parsing",
		Code:      "MISSING_FIELD",
		File:      "yoimachi.yaml",
		Line:      42,
		Path:      "workspaces.prod.app.type",
		Workspace: "prod",
		Message:   "champ obligatoire manquant",
		Hint:      "ajoutez le champ 'type' dans la section app",
	}

	result := FormatError(err)

	// Vérifier la présence de chaque élément contextuel
	checks := map[string]string{
		"symbole erreur": symbolError,
		"phase":          "[parsing]",
		"message":        "champ obligatoire manquant",
		"fichier":        "yoimachi.yaml:42",
		"chemin YAML":    "workspaces.prod.app.type",
		"workspace":      "prod",
		"conseil":        "ajoutez le champ 'type' dans la section app",
	}

	for desc, expected := range checks {
		if !strings.Contains(result, expected) {
			t.Errorf("résultat devrait contenir %s (%q), obtenu:\n%s", desc, expected, result)
		}
	}
}

func TestFormatError_YoimachiError_Minimal(t *testing.T) {
	setNoColor(t, true)
	err := &engine.YoimachiError{
		Phase:   "resolution",
		Message: "stack introuvable",
	}

	result := FormatError(err)

	if !strings.Contains(result, "[resolution]") {
		t.Errorf("résultat devrait contenir la phase, obtenu: %q", result)
	}
	if !strings.Contains(result, "stack introuvable") {
		t.Errorf("résultat devrait contenir le message, obtenu: %q", result)
	}
	// Les champs optionnels absents ne doivent pas apparaître
	if strings.Contains(result, "fichier") {
		t.Errorf("résultat ne devrait pas contenir 'fichier' quand File est vide, obtenu: %q", result)
	}
	if strings.Contains(result, "chemin") {
		t.Errorf("résultat ne devrait pas contenir 'chemin' quand Path est vide, obtenu: %q", result)
	}
}

// --- Tests FormatValidationErrors ---

func TestFormatValidationErrors_Empty(t *testing.T) {
	setNoColor(t, true)
	result := FormatValidationErrors(nil)

	if !strings.Contains(result, symbolSuccess) {
		t.Errorf("résultat pour liste vide devrait contenir le symbole succès, obtenu: %q", result)
	}
	if !strings.Contains(result, "Aucune erreur") {
		t.Errorf("résultat pour liste vide devrait indiquer aucune erreur, obtenu: %q", result)
	}
}

func TestFormatValidationErrors_SingleError(t *testing.T) {
	setNoColor(t, true)
	errs := []engine.ValidationError{
		{
			Path:      "workspaces.local.destination",
			Message:   "champ obligatoire manquant",
			Expected:  "docker, aws-lambda",
			Got:       "",
			Workspace: "local",
		},
	}

	result := FormatValidationErrors(errs)

	checks := []string{
		"1 erreur(s)",
		"workspaces.local.destination",
		"champ obligatoire manquant",
		"docker, aws-lambda",
		"local",
	}
	for _, expected := range checks {
		if !strings.Contains(result, expected) {
			t.Errorf("résultat devrait contenir %q, obtenu:\n%s", expected, result)
		}
	}
}

func TestFormatValidationErrors_MultipleErrors(t *testing.T) {
	setNoColor(t, true)
	errs := []engine.ValidationError{
		{
			Path:    "workspaces.prod.destination",
			Message: "champ manquant",
		},
		{
			Path:    "workspaces.prod.app.type",
			Message: "type invalide",
			Got:     "invalid",
		},
	}

	result := FormatValidationErrors(errs)

	if !strings.Contains(result, "2 erreur(s)") {
		t.Errorf("résultat devrait indiquer 2 erreurs, obtenu:\n%s", result)
	}
	if !strings.Contains(result, "1.") || !strings.Contains(result, "2.") {
		t.Errorf("résultat devrait numéroter les erreurs, obtenu:\n%s", result)
	}
}

// --- Tests FormatSuccess, FormatWarning, FormatInfo ---

func TestFormatSuccess_NoColor(t *testing.T) {
	setNoColor(t, true)
	result := FormatSuccess("opération réussie")

	if !strings.Contains(result, symbolSuccess) {
		t.Errorf("résultat devrait contenir %q, obtenu: %q", symbolSuccess, result)
	}
	if !strings.Contains(result, "opération réussie") {
		t.Errorf("résultat devrait contenir le message, obtenu: %q", result)
	}
	if strings.Contains(result, "\033[") {
		t.Errorf("résultat ne devrait pas contenir de codes ANSI, obtenu: %q", result)
	}
}

func TestFormatWarning_NoColor(t *testing.T) {
	setNoColor(t, true)
	result := FormatWarning("attention requise")

	if !strings.Contains(result, symbolWarning) {
		t.Errorf("résultat devrait contenir %q, obtenu: %q", symbolWarning, result)
	}
	if !strings.Contains(result, "attention requise") {
		t.Errorf("résultat devrait contenir le message, obtenu: %q", result)
	}
}

func TestFormatInfo_NoColor(t *testing.T) {
	setNoColor(t, true)
	result := FormatInfo("information utile")

	if !strings.Contains(result, symbolInfo) {
		t.Errorf("résultat devrait contenir %q, obtenu: %q", symbolInfo, result)
	}
	if !strings.Contains(result, "information utile") {
		t.Errorf("résultat devrait contenir le message, obtenu: %q", result)
	}
}

// --- Tests couleurs ANSI ---

func TestColorsEnabled_WithNoColor(t *testing.T) {
	setNoColor(t, true)
	result := FormatSuccess("test")
	if strings.Contains(result, "\033[") {
		t.Error("les codes ANSI ne devraient pas être présents quand NO_COLOR est défini")
	}
}

func TestColorsEnabled_WithoutNoColor(t *testing.T) {
	// NO_COLOR n'est pas défini par défaut dans les tests
	result := FormatSuccess("test")
	if !strings.Contains(result, "\033[") {
		t.Error("les codes ANSI devraient être présents quand NO_COLOR n'est pas défini")
	}
}

func TestFormatError_YoimachiError_WithColor(t *testing.T) {
	// Vérifier que les codes ANSI sont présents quand NO_COLOR n'est pas défini
	err := &engine.YoimachiError{
		Phase:   "parsing",
		Message: "erreur test",
		Hint:    "conseil test",
	}

	result := FormatError(err)

	// Le résultat devrait contenir des codes ANSI
	if !strings.Contains(result, "\033[") {
		t.Error("les codes ANSI devraient être présents quand NO_COLOR n'est pas défini")
	}
}
