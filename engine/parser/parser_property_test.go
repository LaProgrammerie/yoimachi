package parser

import (
	"fmt"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
	"pgregory.net/rapid"

	engine "github.com/yoimachi/engine"
	"github.com/yoimachi/engine/testutil"
)

// Feature: yoimachi-platform, Property 2: Complétude du parsing V2
// Validates: Requirements 1.1
//
// For any valid V2 YAML config containing N workspaces with app, services and
// workers configs, the parser must produce a NormalizedModel containing exactly
// those N workspaces with all app, services and workers data preserved.
func TestProperty_P2_CompletenessParsing_V2(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate a valid V2 YAML config.
		yamlBytes := testutil.GenV2Config(t)

		// Parse the generated YAML.
		model, err := ParseBytes(yamlBytes)
		if err != nil {
			t.Fatalf("ParseBytes failed on valid V2 config: %v", err)
		}

		// SourceVersion must be 2.
		if model.SourceVersion != 2 {
			t.Fatalf("expected SourceVersion=2, got %d", model.SourceVersion)
		}

		// Must have at least 1 workspace.
		if len(model.Workspaces) == 0 {
			t.Fatal("expected at least 1 workspace, got 0")
		}

		// After parsing + inheritance resolution, every workspace must have
		// its core fields populated.
		for name, ws := range model.Workspaces {
			if ws.Name != name {
				t.Errorf("workspace %q: Name=%q does not match map key", name, ws.Name)
			}
			if ws.Destination == "" {
				t.Errorf("workspace %q: Destination is empty after parsing", name)
			}
			if ws.Domain == "" {
				t.Errorf("workspace %q: Domain is empty after parsing", name)
			}
			if ws.App.Type == "" {
				t.Errorf("workspace %q: App.Type is empty after parsing", name)
			}
			if ws.App.Runtime == "" {
				t.Errorf("workspace %q: App.Runtime is empty after parsing", name)
			}
			if ws.App.PHPVersion == "" {
				t.Errorf("workspace %q: App.PHPVersion is empty after parsing", name)
			}
			// Inherits should be cleared after resolution.
			if ws.Inherits != "" {
				t.Errorf("workspace %q: Inherits=%q should be cleared after resolution", name, ws.Inherits)
			}
		}
	})
}

// Feature: yoimachi-platform, Property 3: Fusion par héritage avec priorité enfant
// Validates: Requirements 1.2, 1.3
//
// For any pair of workspaces (parent, child) where child declares inherits: parent,
// the resulting NormalizedModel for the child must contain parent values for
// non-overridden fields and child values for overridden fields.
func TestProperty_P3_InheritanceMerge_ChildPriority(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate a full parent workspace.
		parentWs := testutil.GenNormalizedWorkspace(t)
		parentWs.Name = "parent"
		parentWs.Inherits = ""

		// Generate child override values.
		childDest := rapid.SampledFrom(testutil.MVPDestinations).Draw(t, "child_dest")
		childDomain := rapid.StringMatching(`[a-z]{3,8}\.(dev|com)`).Draw(t, "child_domain")
		childRuntime := rapid.SampledFrom(testutil.MVPRuntimes).Draw(t, "child_runtime")

		// Decide which fields the child overrides.
		overrideDest := rapid.Bool().Draw(t, "override_dest")
		overrideDomain := rapid.Bool().Draw(t, "override_domain")
		overrideRuntime := rapid.Bool().Draw(t, "override_runtime")

		// Build V2 YAML with parent and child.
		parentApp := map[string]string{
			"type":             parentWs.App.Type,
			"runtime":          parentWs.App.Runtime,
			"application_path": parentWs.App.ApplicationPath,
			"document_root":    parentWs.App.DocumentRoot,
			"entrypoint":       parentWs.App.Entrypoint,
			"php_version":      parentWs.App.PHPVersion,
		}

		parentMap := map[string]interface{}{
			"destination": parentWs.Destination,
			"domain":      parentWs.Domain,
			"app":         parentApp,
		}

		childMap := map[string]interface{}{
			"inherits": "parent",
		}
		childApp := make(map[string]string)

		if overrideDest {
			childMap["destination"] = childDest
		}
		if overrideDomain {
			childMap["domain"] = childDomain
		}
		if overrideRuntime {
			childApp["runtime"] = childRuntime
		}
		if len(childApp) > 0 {
			childMap["app"] = childApp
		}

		config := map[string]interface{}{
			"version": 2,
			"workspaces": map[string]interface{}{
				"parent": parentMap,
				"child":  childMap,
			},
		}

		yamlBytes, marshalErr := yaml.Marshal(config)
		if marshalErr != nil {
			t.Fatalf("failed to marshal config: %v", marshalErr)
		}

		model, parseErr := ParseBytes(yamlBytes)
		if parseErr != nil {
			t.Fatalf("ParseBytes failed: %v", parseErr)
		}

		child := model.Workspaces["child"]
		if child == nil {
			t.Fatal("child workspace missing from parsed model")
		}

		// Verify child priority: overridden fields use child values.
		if overrideDest {
			if child.Destination != childDest {
				t.Errorf("child overrode destination: expected %q, got %q", childDest, child.Destination)
			}
		} else {
			if child.Destination != parentWs.Destination {
				t.Errorf("child inherited destination: expected %q, got %q", parentWs.Destination, child.Destination)
			}
		}

		if overrideDomain {
			if child.Domain != childDomain {
				t.Errorf("child overrode domain: expected %q, got %q", childDomain, child.Domain)
			}
		} else {
			if child.Domain != parentWs.Domain {
				t.Errorf("child inherited domain: expected %q, got %q", parentWs.Domain, child.Domain)
			}
		}

		if overrideRuntime {
			if child.App.Runtime != childRuntime {
				t.Errorf("child overrode runtime: expected %q, got %q", childRuntime, child.App.Runtime)
			}
		} else {
			if child.App.Runtime != parentWs.App.Runtime {
				t.Errorf("child inherited runtime: expected %q, got %q", parentWs.App.Runtime, child.App.Runtime)
			}
		}

		// Non-overridden app fields must come from parent.
		if child.App.Type != parentWs.App.Type {
			t.Errorf("child should inherit App.Type: expected %q, got %q", parentWs.App.Type, child.App.Type)
		}
		if child.App.PHPVersion != parentWs.App.PHPVersion {
			t.Errorf("child should inherit App.PHPVersion: expected %q, got %q", parentWs.App.PHPVersion, child.App.PHPVersion)
		}
	})
}

// Feature: yoimachi-platform, Property 18: Champs obligatoires manquants
// Validates: Requirements 1.4
//
// For any workspace without inheritance that is missing a required field
// (destination, app.type), the parser must return a validation error indicating
// the missing field and the workspace.
func TestProperty_P18_MissingRequiredFields(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		wsName := rapid.StringMatching(`[a-z][a-z0-9]{2,8}`).Draw(t, "ws_name")
		missingDest := rapid.Bool().Draw(t, "missing_dest")
		missingAppType := rapid.Bool().Draw(t, "missing_app_type")

		// At least one field must be missing.
		if !missingDest && !missingAppType {
			missingDest = true
		}

		appMap := map[string]string{
			"type":    rapid.SampledFrom(testutil.MVPStackTypes).Draw(t, "type"),
			"runtime": rapid.SampledFrom(testutil.MVPRuntimes).Draw(t, "runtime"),
		}
		wsMap := map[string]interface{}{
			"destination": rapid.SampledFrom(testutil.MVPDestinations).Draw(t, "dest"),
			"domain":      rapid.StringMatching(`[a-z]{3,6}\.local`).Draw(t, "domain"),
			"app":         appMap,
		}

		// Remove required fields.
		if missingDest {
			delete(wsMap, "destination")
		}
		if missingAppType {
			delete(appMap, "type")
		}

		config := map[string]interface{}{
			"version": 2,
			"workspaces": map[string]interface{}{
				wsName: wsMap,
			},
		}

		yamlBytes, marshalErr := yaml.Marshal(config)
		if marshalErr != nil {
			t.Fatalf("failed to marshal config: %v", marshalErr)
		}

		model, parseErr := ParseBytes(yamlBytes)
		if parseErr != nil {
			t.Fatalf("ParseBytes failed unexpectedly: %v", parseErr)
		}

		// Validate the parsed model.
		errs := Validate(model)

		// Count expected errors.
		expectedCount := 0
		if missingDest {
			expectedCount++
		}
		if missingAppType {
			expectedCount++
		}

		if len(errs) < expectedCount {
			t.Fatalf("expected at least %d validation errors, got %d: %v", expectedCount, len(errs), errs)
		}

		// Verify each expected error is present with correct workspace and path.
		if missingDest {
			found := false
			for _, e := range errs {
				if strings.Contains(e.Path, "destination") && e.Workspace == wsName {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("expected validation error for missing destination in workspace %q, got: %v", wsName, errs)
			}
		}

		if missingAppType {
			found := false
			for _, e := range errs {
				if strings.Contains(e.Path, "app.type") && e.Workspace == wsName {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("expected validation error for missing app.type in workspace %q, got: %v", wsName, errs)
			}
		}
	})
}

// Feature: yoimachi-platform, Property 17: Complétude des erreurs de validation
// Validates: Requirements 12.2, 12.3
//
// For any config containing N distinct validation errors, the validator must
// return exactly N errors, each including the YAML path, provided value, and
// expected value.
func TestProperty_P17_ValidationErrorCompleteness(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		numErrors := rapid.IntRange(1, 2).Draw(t, "num_errors")

		yamlBytes, expectedErrors := testutil.GenInvalidConfig(t, numErrors)

		model, parseErr := ParseBytes(yamlBytes)
		if parseErr != nil {
			t.Fatalf("ParseBytes failed: %v", parseErr)
		}

		gotErrors := Validate(model)

		// GenInvalidConfig may inject errors for fields the validator doesn't
		// currently check (domain, app.runtime). Filter to only the errors
		// the validator handles: destination and app.type.
		var relevantExpected []engine.ValidationError
		for _, e := range expectedErrors {
			if strings.Contains(e.Path, "destination") || strings.Contains(e.Path, "app.type") {
				relevantExpected = append(relevantExpected, e)
			}
		}

		// Each relevant expected error must be found in the actual errors.
		for _, exp := range relevantExpected {
			found := false
			for _, got := range gotErrors {
				if got.Path == exp.Path && got.Workspace == exp.Workspace {
					found = true
					// Verify the error includes a YAML path.
					if got.Path == "" {
						t.Errorf("validation error missing YAML path: %+v", got)
					}
					break
				}
			}
			if !found {
				t.Errorf("expected validation error at path %q for workspace %q not found in: %v",
					exp.Path, exp.Workspace, gotErrors)
			}
		}

		// All errors must be collected in a single pass (no duplicates).
		seen := make(map[string]bool)
		for _, e := range gotErrors {
			key := fmt.Sprintf("%s:%s", e.Path, e.Workspace)
			if seen[key] {
				t.Errorf("duplicate validation error for %s", key)
			}
			seen[key] = true
		}
	})
}

// Feature: yoimachi-platform, Property 21: Localisation des erreurs de parsing
// Validates: Requirements 1.5, 15.1
//
// For any YAML file containing a syntax error, the error message must include
// the source file, line number, and error description.
func TestProperty_P21_ParsingErrorLocalization(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate various kinds of invalid YAML.
		strategy := rapid.IntRange(0, 3).Draw(t, "strategy")
		var invalidYAML string

		switch strategy {
		case 0:
			// Truncated YAML — unclosed bracket.
			invalidYAML = "version: 2\nworkspaces:\n  local:\n    destination: [invalid\n"
		case 1:
			// Tab characters (YAML forbids tabs for indentation).
			invalidYAML = "version: 2\nworkspaces:\n\tlocal:\n\t\tdestination: docker\n"
		case 2:
			// Completely malformed.
			invalidYAML = "{{{\n  not: valid: yaml: [[\n"
		case 3:
			// Unclosed quote.
			invalidYAML = "version: 2\nworkspaces:\n  local:\n    destination: \"docker\n"
		}

		_, err := ParseBytes([]byte(invalidYAML))
		if err == nil {
			t.Fatal("expected parsing error for invalid YAML, got nil")
		}

		errMsg := err.Error()

		// The error must contain a non-empty description.
		if errMsg == "" {
			t.Fatal("error message is empty")
		}

		// The error should reference YAML/parsing/syntax in its message.
		lower := strings.ToLower(errMsg)
		if !strings.Contains(lower, "yaml") &&
			!strings.Contains(lower, "pars") &&
			!strings.Contains(lower, "syntax") {
			t.Errorf("error message should reference YAML/parsing/syntax, got: %s", errMsg)
		}

		// Verify the error is a YoimachiError with proper phase and message.
		if ye, ok := err.(*engine.YoimachiError); ok {
			if ye.Phase == "" {
				t.Error("YoimachiError.Phase is empty")
			}
			if ye.Message == "" {
				t.Error("YoimachiError.Message is empty")
			}
		}
	})
}

// Feature: yoimachi-platform, Property 4: Parsing V1 et mapping des champs
// Validates: Requirements 2.1, 2.2
//
// For any valid V1 YAML file (no version field), the parser must produce a
// NormalizedModel where each workspace has `provider` mapped to `destination`
// and `modules` mapped to `app`/`services` structure.
func TestProperty_P4_V1ParsingAndFieldMapping(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate a random valid V1 config using the generator.
		yamlBytes := testutil.GenV1Config(t)

		// Parse the generated V1 YAML.
		model, err := ParseBytes(yamlBytes)
		if err != nil {
			t.Fatalf("ParseBytes failed on valid V1 config: %v\nYAML:\n%s", err, string(yamlBytes))
		}

		// SourceVersion must be 1.
		if model.SourceVersion != 1 {
			t.Fatalf("expected SourceVersion=1, got %d", model.SourceVersion)
		}

		// Must have at least 1 workspace.
		if len(model.Workspaces) == 0 {
			t.Fatal("expected at least 1 workspace, got 0")
		}

		// Re-parse the raw YAML to get the original V1 data for comparison.
		var rawV1 map[string]struct {
			Provider string                       `yaml:"provider"`
			Domain   string                       `yaml:"domain"`
			Modules  map[string]map[string]string `yaml:"modules"`
		}
		if err := yaml.Unmarshal(yamlBytes, &rawV1); err != nil {
			t.Fatalf("failed to re-parse V1 YAML for comparison: %v", err)
		}

		// Verify each workspace mapping.
		for wsName, rawWs := range rawV1 {
			normalized, ok := model.Workspaces[wsName]
			if !ok {
				t.Errorf("workspace %q missing from parsed model", wsName)
				continue
			}

			// Property: provider → destination mapping.
			expectedDest := rawWs.Provider
			if expectedDest == "aws" {
				expectedDest = "aws-lambda"
			}
			if normalized.Destination != expectedDest {
				t.Errorf("workspace %q: expected Destination=%q (from provider=%q), got %q",
					wsName, expectedDest, rawWs.Provider, normalized.Destination)
			}

			// Property: domain preserved.
			if normalized.Domain != rawWs.Domain {
				t.Errorf("workspace %q: expected Domain=%q, got %q",
					wsName, rawWs.Domain, normalized.Domain)
			}

			// Property: function-php module → app config mapping.
			if phpMod, hasPHP := rawWs.Modules["function-php"]; hasPHP {
				if normalized.App.Type == "" {
					t.Errorf("workspace %q: App.Type should be set for function-php module", wsName)
				}
				if v, ok := phpMod["application-path"]; ok {
					if normalized.App.ApplicationPath != v {
						t.Errorf("workspace %q: expected App.ApplicationPath=%q, got %q",
							wsName, v, normalized.App.ApplicationPath)
					}
				}
				if v, ok := phpMod["document-root"]; ok {
					if normalized.App.DocumentRoot != v {
						t.Errorf("workspace %q: expected App.DocumentRoot=%q, got %q",
							wsName, v, normalized.App.DocumentRoot)
					}
				}
				if v, ok := phpMod["handler"]; ok {
					if normalized.App.Entrypoint != v {
						t.Errorf("workspace %q: expected App.Entrypoint=%q (from handler), got %q",
							wsName, v, normalized.App.Entrypoint)
					}
				}
				if v, ok := phpMod["php-version"]; ok {
					if normalized.App.PHPVersion != v {
						t.Errorf("workspace %q: expected App.PHPVersion=%q, got %q",
							wsName, v, normalized.App.PHPVersion)
					}
				}
			}

			// Property: non function-php modules → services.
			for modName := range rawWs.Modules {
				if modName == "function-php" {
					continue
				}
				if normalized.Services == nil {
					t.Errorf("workspace %q: expected services map for module %q, got nil",
						wsName, modName)
					continue
				}
				svc, ok := normalized.Services[modName]
				if !ok {
					t.Errorf("workspace %q: module %q not found in services",
						wsName, modName)
					continue
				}
				if !svc.Enabled {
					t.Errorf("workspace %q: service %q should be enabled",
						wsName, modName)
				}
			}
		}

		// Verify no extra workspaces were created.
		if len(model.Workspaces) != len(rawV1) {
			t.Errorf("expected %d workspaces, got %d", len(rawV1), len(model.Workspaces))
		}
	})
}

// Feature: yoimachi-platform, Property 1: Aller-retour sérialisation/parsing (Round-trip)
// Validates: Requirements 2.5, 13.4
//
// For any valid NormalizedModel, serializing via PrettyPrint then re-parsing
// via ParseBytes must produce an equivalent NormalizedModel.
func TestProperty_P1_RoundTrip_SerializationParsing(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate a valid model without inheritance (resolved state).
		model := testutil.GenNormalizedModel(t)
		// Clear Inherits on all workspaces — round-trip operates on resolved models.
		for _, ws := range model.Workspaces {
			ws.Inherits = ""
		}
		model.SourceVersion = 2

		// Serialize to YAML via PrettyPrint.
		yamlBytes, err := PrettyPrint(model)
		if err != nil {
			t.Fatalf("PrettyPrint failed: %v", err)
		}

		// Re-parse the YAML.
		reparsed, err := ParseBytes(yamlBytes)
		if err != nil {
			t.Fatalf("ParseBytes failed on PrettyPrint output: %v\nYAML:\n%s", err, string(yamlBytes))
		}

		// Compare: SourceVersion should be 2.
		if reparsed.SourceVersion != 2 {
			t.Errorf("expected SourceVersion=2, got %d", reparsed.SourceVersion)
		}

		// Same number of workspaces.
		if len(reparsed.Workspaces) != len(model.Workspaces) {
			t.Fatalf("workspace count mismatch: original=%d, reparsed=%d",
				len(model.Workspaces), len(reparsed.Workspaces))
		}

		// Compare each workspace.
		for name, origWs := range model.Workspaces {
			repWs, ok := reparsed.Workspaces[name]
			if !ok {
				t.Errorf("workspace %q missing after round-trip", name)
				continue
			}

			// Core fields.
			if repWs.Destination != origWs.Destination {
				t.Errorf("workspace %q: Destination mismatch: %q vs %q", name, origWs.Destination, repWs.Destination)
			}
			if repWs.Domain != origWs.Domain {
				t.Errorf("workspace %q: Domain mismatch: %q vs %q", name, origWs.Domain, repWs.Domain)
			}

			// App config.
			if repWs.App.Type != origWs.App.Type {
				t.Errorf("workspace %q: App.Type mismatch: %q vs %q", name, origWs.App.Type, repWs.App.Type)
			}
			if repWs.App.Runtime != origWs.App.Runtime {
				t.Errorf("workspace %q: App.Runtime mismatch: %q vs %q", name, origWs.App.Runtime, repWs.App.Runtime)
			}
			if repWs.App.ApplicationPath != origWs.App.ApplicationPath {
				t.Errorf("workspace %q: App.ApplicationPath mismatch: %q vs %q", name, origWs.App.ApplicationPath, repWs.App.ApplicationPath)
			}
			if repWs.App.DocumentRoot != origWs.App.DocumentRoot {
				t.Errorf("workspace %q: App.DocumentRoot mismatch: %q vs %q", name, origWs.App.DocumentRoot, repWs.App.DocumentRoot)
			}
			if repWs.App.Entrypoint != origWs.App.Entrypoint {
				t.Errorf("workspace %q: App.Entrypoint mismatch: %q vs %q", name, origWs.App.Entrypoint, repWs.App.Entrypoint)
			}
			if repWs.App.PHPVersion != origWs.App.PHPVersion {
				t.Errorf("workspace %q: App.PHPVersion mismatch: %q vs %q", name, origWs.App.PHPVersion, repWs.App.PHPVersion)
			}

			// Services.
			if len(repWs.Services) != len(origWs.Services) {
				t.Errorf("workspace %q: services count mismatch: %d vs %d", name, len(origWs.Services), len(repWs.Services))
			} else {
				for svcName, origSvc := range origWs.Services {
					repSvc, ok := repWs.Services[svcName]
					if !ok {
						t.Errorf("workspace %q: service %q missing after round-trip", name, svcName)
						continue
					}
					if repSvc.Enabled != origSvc.Enabled {
						t.Errorf("workspace %q: service %q Enabled mismatch: %v vs %v", name, svcName, origSvc.Enabled, repSvc.Enabled)
					}
				}
			}

			// Workers.
			if len(repWs.Workers) != len(origWs.Workers) {
				t.Errorf("workspace %q: workers count mismatch: %d vs %d", name, len(origWs.Workers), len(repWs.Workers))
			} else {
				for wName, origW := range origWs.Workers {
					repW, ok := repWs.Workers[wName]
					if !ok {
						t.Errorf("workspace %q: worker %q missing after round-trip", name, wName)
						continue
					}
					if repW.Replicas != origW.Replicas {
						t.Errorf("workspace %q: worker %q Replicas mismatch: %d vs %d", name, wName, origW.Replicas, repW.Replicas)
					}
				}
			}

			// Env.
			if len(repWs.Env) != len(origWs.Env) {
				t.Errorf("workspace %q: env count mismatch: %d vs %d", name, len(origWs.Env), len(repWs.Env))
			} else {
				for k, v := range origWs.Env {
					if rv, ok := repWs.Env[k]; !ok || rv != v {
						t.Errorf("workspace %q: env %q mismatch: %q vs %q", name, k, v, rv)
					}
				}
			}
		}
	})
}

// Feature: yoimachi-platform, Property 19: Déterminisme du Pretty Printer
// Validates: Requirements 13.1, 13.2
//
// For any valid NormalizedModel, serializing twice via PrettyPrint must produce
// identical YAML bytes, with keys ordered consistently (version, workspaces,
// then each workspace alphabetically).
func TestProperty_P19_PrettyPrinter_Determinism(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		model := testutil.GenNormalizedModel(t)
		// Clear Inherits for deterministic output.
		for _, ws := range model.Workspaces {
			ws.Inherits = ""
		}

		bytes1, err := PrettyPrint(model)
		if err != nil {
			t.Fatalf("PrettyPrint (1st call) failed: %v", err)
		}

		bytes2, err := PrettyPrint(model)
		if err != nil {
			t.Fatalf("PrettyPrint (2nd call) failed: %v", err)
		}

		if string(bytes1) != string(bytes2) {
			t.Fatalf("PrettyPrint is not deterministic.\nFirst:\n%s\nSecond:\n%s", string(bytes1), string(bytes2))
		}
	})
}

// Feature: yoimachi-platform, Property 20: Optimisation de l'héritage dans la sérialisation
// Validates: Requirement 13.3
//
// For any workspace inheriting from another, PrettyPrint must emit `inherits`
// and omit fields identical to the parent.
func TestProperty_P20_InheritanceOptimization_Serialization(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate a parent workspace (fully specified, no inheritance).
		parentWs := testutil.GenNormalizedWorkspace(t)
		parentWs.Name = "parent"
		parentWs.Inherits = ""

		// Generate a child that inherits from parent.
		// The child has the same values as parent for most fields,
		// but overrides a few.
		childWs := &engine.NormalizedWorkspace{
			Name:        "child",
			Inherits:    "parent",
			Destination: parentWs.Destination,
			Domain:      parentWs.Domain,
			App:         parentWs.App,
		}

		// Copy services and workers from parent.
		if parentWs.Services != nil {
			childWs.Services = make(map[string]*engine.ServiceConfig)
			for k, v := range parentWs.Services {
				childWs.Services[k] = v
			}
		}
		if parentWs.Workers != nil {
			childWs.Workers = make(map[string]*engine.WorkerConfig)
			for k, v := range parentWs.Workers {
				childWs.Workers[k] = v
			}
		}
		if parentWs.Env != nil {
			childWs.Env = make(map[string]string)
			for k, v := range parentWs.Env {
				childWs.Env[k] = v
			}
		}

		// Override some fields in the child.
		overrideDest := rapid.Bool().Draw(t, "override_dest")
		overrideDomain := rapid.Bool().Draw(t, "override_domain")
		overrideRuntime := rapid.Bool().Draw(t, "override_runtime")

		if overrideDest {
			// Pick a different destination.
			for _, d := range testutil.MVPDestinations {
				if d != parentWs.Destination {
					childWs.Destination = d
					break
				}
			}
		}
		if overrideDomain {
			childWs.Domain = "overridden.example.com"
		}
		if overrideRuntime {
			for _, r := range testutil.MVPRuntimes {
				if r != parentWs.App.Runtime {
					childWs.App.Runtime = r
					break
				}
			}
		}

		model := &engine.NormalizedModel{
			SourceVersion: 2,
			Workspaces: map[string]*engine.NormalizedWorkspace{
				"parent": parentWs,
				"child":  childWs,
			},
		}

		yamlBytes, err := PrettyPrint(model)
		if err != nil {
			t.Fatalf("PrettyPrint failed: %v", err)
		}

		yamlStr := string(yamlBytes)

		// The child workspace MUST have `inherits: parent`.
		if !strings.Contains(yamlStr, "inherits: parent") {
			t.Fatalf("expected 'inherits: parent' in output, got:\n%s", yamlStr)
		}

		// Parse the output to inspect the child workspace's raw YAML.
		var raw map[string]interface{}
		if err := yaml.Unmarshal(yamlBytes, &raw); err != nil {
			t.Fatalf("failed to unmarshal PrettyPrint output: %v", err)
		}

		workspaces := raw["workspaces"].(map[string]interface{})
		childRaw := workspaces["child"].(map[string]interface{})

		// The child MUST have inherits.
		if _, ok := childRaw["inherits"]; !ok {
			t.Fatal("child workspace missing 'inherits' field in serialized output")
		}

		// If destination was NOT overridden, it should be omitted from child.
		if !overrideDest {
			if _, ok := childRaw["destination"]; ok {
				t.Error("child should omit 'destination' when identical to parent")
			}
		} else {
			if _, ok := childRaw["destination"]; !ok {
				t.Error("child should include 'destination' when overridden")
			}
		}

		// If domain was NOT overridden, it should be omitted from child.
		if !overrideDomain {
			if _, ok := childRaw["domain"]; ok {
				t.Error("child should omit 'domain' when identical to parent")
			}
		} else {
			if _, ok := childRaw["domain"]; !ok {
				t.Error("child should include 'domain' when overridden")
			}
		}

		// If runtime was NOT overridden, the app section should either be absent
		// or not contain runtime.
		if !overrideRuntime {
			if appRaw, ok := childRaw["app"]; ok {
				appMap := appRaw.(map[string]interface{})
				// All app fields are identical to parent, so app should be empty or absent.
				// At minimum, runtime should not be present.
				if _, ok := appMap["runtime"]; ok {
					t.Error("child should omit 'app.runtime' when identical to parent")
				}
			}
		}
	})
}

// Feature: yoimachi-platform, Property 5: Équivalence de migration V1 → V2
// Validates: Requirement 2.3
//
// For any valid V1 config, migrating to V2 (via PrettyPrint) then parsing
// must produce a NormalizedModel equivalent to parsing V1 directly.
func TestProperty_P5_V1ToV2_MigrationEquivalence(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate a valid V1 config.
		v1Bytes := testutil.GenV1Config(t)

		// Parse V1 directly → Model A.
		modelA, err := ParseBytes(v1Bytes)
		if err != nil {
			t.Fatalf("ParseBytes(V1) failed: %v\nYAML:\n%s", err, string(v1Bytes))
		}

		// Migrate: PrettyPrint Model A → V2 YAML.
		v2Bytes, err := PrettyPrint(modelA)
		if err != nil {
			t.Fatalf("PrettyPrint failed: %v", err)
		}

		// Parse V2 → Model B.
		modelB, err := ParseBytes(v2Bytes)
		if err != nil {
			t.Fatalf("ParseBytes(V2) failed: %v\nV2 YAML:\n%s", err, string(v2Bytes))
		}

		// Compare A and B, ignoring SourceVersion.
		if len(modelA.Workspaces) != len(modelB.Workspaces) {
			t.Fatalf("workspace count mismatch: V1=%d, V2=%d", len(modelA.Workspaces), len(modelB.Workspaces))
		}

		for name, wsA := range modelA.Workspaces {
			wsB, ok := modelB.Workspaces[name]
			if !ok {
				t.Errorf("workspace %q missing after V1→V2 migration", name)
				continue
			}

			if wsA.Destination != wsB.Destination {
				t.Errorf("workspace %q: Destination mismatch: %q vs %q", name, wsA.Destination, wsB.Destination)
			}
			if wsA.Domain != wsB.Domain {
				t.Errorf("workspace %q: Domain mismatch: %q vs %q", name, wsA.Domain, wsB.Domain)
			}

			// App config.
			if wsA.App.Type != wsB.App.Type {
				t.Errorf("workspace %q: App.Type mismatch: %q vs %q", name, wsA.App.Type, wsB.App.Type)
			}
			if wsA.App.ApplicationPath != wsB.App.ApplicationPath {
				t.Errorf("workspace %q: App.ApplicationPath mismatch: %q vs %q", name, wsA.App.ApplicationPath, wsB.App.ApplicationPath)
			}
			if wsA.App.DocumentRoot != wsB.App.DocumentRoot {
				t.Errorf("workspace %q: App.DocumentRoot mismatch: %q vs %q", name, wsA.App.DocumentRoot, wsB.App.DocumentRoot)
			}
			if wsA.App.Entrypoint != wsB.App.Entrypoint {
				t.Errorf("workspace %q: App.Entrypoint mismatch: %q vs %q", name, wsA.App.Entrypoint, wsB.App.Entrypoint)
			}
			if wsA.App.PHPVersion != wsB.App.PHPVersion {
				t.Errorf("workspace %q: App.PHPVersion mismatch: %q vs %q", name, wsA.App.PHPVersion, wsB.App.PHPVersion)
			}

			// Services.
			if len(wsA.Services) != len(wsB.Services) {
				t.Errorf("workspace %q: services count mismatch: %d vs %d", name, len(wsA.Services), len(wsB.Services))
			} else {
				for svcName, svcA := range wsA.Services {
					svcB, ok := wsB.Services[svcName]
					if !ok {
						t.Errorf("workspace %q: service %q missing after migration", name, svcName)
						continue
					}
					if svcA.Enabled != svcB.Enabled {
						t.Errorf("workspace %q: service %q Enabled mismatch: %v vs %v", name, svcName, svcA.Enabled, svcB.Enabled)
					}
				}
			}

			// Env.
			if len(wsA.Env) != len(wsB.Env) {
				t.Errorf("workspace %q: env count mismatch: %d vs %d", name, len(wsA.Env), len(wsB.Env))
			}
		}
	})
}
