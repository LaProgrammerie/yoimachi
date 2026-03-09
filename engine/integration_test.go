package engine_test

import (
	"bytes"
	"sort"
	"testing"

	"github.com/yoimachi/engine/generator"
	"github.com/yoimachi/engine/testutil"
	"pgregory.net/rapid"
)

// Feature: yoimachi-platform, Property 11: Déterminisme bout en bout
//
// Pour toute configuration valide, exécuter le pipeline de composition deux fois
// doit produire des Plan_Composition identiques, et la génération Terraform à
// partir de ces plans doit produire des fichiers identiques octet par octet.
//
// Ce test vérifie que GenerateToBytes est une fonction pure : pour un même
// CompositionPlan en entrée, deux exécutions produisent des résultats identiques.
//
// **Validates: Requirements 5.4, 6.3**
func TestProperty_P11_EndToEndDeterminism(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Générer un plan de composition aléatoire valide.
		plan := testutil.GenCompositionPlan(t)

		// Première exécution du pipeline de génération.
		files1, err := generator.GenerateToBytes(plan)
		if err != nil {
			t.Fatalf("première exécution de GenerateToBytes échouée : %v", err)
		}

		// Deuxième exécution du pipeline de génération avec le même plan.
		files2, err := generator.GenerateToBytes(plan)
		if err != nil {
			t.Fatalf("deuxième exécution de GenerateToBytes échouée : %v", err)
		}

		// Vérifier que les deux exécutions produisent le même ensemble de fichiers.
		if len(files1) != len(files2) {
			t.Fatalf("nombre de fichiers différent : première=%d, deuxième=%d",
				len(files1), len(files2))
		}

		// Trier les noms de fichiers pour un parcours déterministe.
		names := make([]string, 0, len(files1))
		for name := range files1 {
			names = append(names, name)
		}
		sort.Strings(names)

		// Comparer chaque fichier octet par octet.
		for _, name := range names {
			content1, ok1 := files1[name]
			content2, ok2 := files2[name]

			if ok1 != ok2 {
				t.Fatalf("fichier %q présent dans une exécution mais pas l'autre", name)
			}

			if !bytes.Equal(content1, content2) {
				t.Fatalf("fichier %q diffère entre les deux exécutions :\n--- première ---\n%s\n--- deuxième ---\n%s",
					name, string(content1), string(content2))
			}
		}

		// Vérifier qu'aucun fichier de la deuxième exécution n'est absent de la première.
		for name := range files2 {
			if _, ok := files1[name]; !ok {
				t.Fatalf("fichier %q présent dans la deuxième exécution mais pas la première", name)
			}
		}
	})
}
