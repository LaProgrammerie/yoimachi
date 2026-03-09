package engine

import "fmt"

// YoimachiError est l'erreur structurée utilisée dans tout le pipeline.
type YoimachiError struct {
	Phase     string // "parsing", "catalog", "resolution", "planning", "generation", "execution"
	Code      string // code d'erreur machine (ex: "MISSING_FIELD", "CYCLE_DETECTED")
	File      string // fichier source (optionnel)
	Line      int    // numéro de ligne (optionnel)
	Path      string // chemin YAML (optionnel, ex: "workspaces.prod.app.type")
	Workspace string // workspace concerné (optionnel)
	Message   string // message humain
	Hint      string // suggestion de correction (optionnel)
}

// Error implémente l'interface error de Go.
func (e *YoimachiError) Error() string {
	msg := fmt.Sprintf("[%s] %s", e.Phase, e.Message)
	if e.File != "" {
		msg = fmt.Sprintf("%s (file: %s", msg, e.File)
		if e.Line > 0 {
			msg = fmt.Sprintf("%s, line: %d", msg, e.Line)
		}
		msg += ")"
	}
	if e.Path != "" {
		msg = fmt.Sprintf("%s at %s", msg, e.Path)
	}
	if e.Hint != "" {
		msg = fmt.Sprintf("%s — hint: %s", msg, e.Hint)
	}
	return msg
}

// ValidationError représente une erreur de validation structurelle.
type ValidationError struct {
	File      string // fichier source
	Line      int    // numéro de ligne (0 si non applicable)
	Path      string // chemin YAML (ex: "workspaces.prod.app.type")
	Message   string // description de l'erreur
	Expected  string // valeur attendue (optionnel)
	Got       string // valeur fournie (optionnel)
	Workspace string // workspace concerné (optionnel)
}

// ValidationResult collecte toutes les erreurs d'une passe de validation.
type ValidationResult struct {
	Errors   []YoimachiError
	Warnings []YoimachiError
}

// HasErrors retourne true si le résultat contient au moins une erreur.
func (vr *ValidationResult) HasErrors() bool {
	return len(vr.Errors) > 0
}

// Add ajoute une erreur au résultat de validation.
func (vr *ValidationResult) Add(err YoimachiError) {
	vr.Errors = append(vr.Errors, err)
}
