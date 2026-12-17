package cms

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestDocumentHasEveryTableAndAVersion(t *testing.T) {
	var doc map[string]any
	if err := json.Unmarshal(Document(), &doc); err != nil {
		t.Fatal(err)
	}
	for _, k := range tables {
		v, ok := doc[k]
		if !ok {
			t.Fatalf("table %q missing: the client's parser would throw", k)
		}
		rows, ok := v.([]any)
		if !ok {
			t.Fatalf("table %q is not an array", k)
		}
		for _, r := range rows {
			if id, _ := r.(map[string]any)["id"].(string); id == "" {
				t.Fatalf("table %q has a row without a string id", k)
			}
		}
	}
	meta, _ := doc["_meta"].(map[string]any)
	if meta["_content_version"] != Version() || len(Version()) < 10 {
		t.Fatalf("version %v / %s", meta, Version())
	}
}

func TestAuthoredTablesAreKnown(t *testing.T) {
	known := map[string]bool{}
	for _, k := range tables {
		known[k] = true
	}
	for k := range authored() {
		if !known[k] {
			t.Errorf("authored table %q is not one the client parses", k)
		}
	}
}

func TestReferencesResolve(t *testing.T) {
	ids := func(table string) map[string]bool {
		m := map[string]bool{}
		for _, r := range authored()[table] {
			m[r["id"].(string)] = true
		}
		return m
	}
	a := authored()
	show := a["shows"][0]
	checks := []struct{ table, id string }{
		{"levels_episode", show["default_episode"].(string)},
		{"localised_strings", show["show_name"].(string)},
		{"levels_roundpool", a["levels_episode"][0]["roundpool"].(string)},
		{"levels_round", a["levels_episode"][0]["fallback_round"].(string)},
		{"levels_round", a["levels_roundpool"][0]["stages"].([]row)[0]["round"].(string)},
		{"game_rules", a["levels_round"][0]["game_rules"].(string)},
		{"prime_levels", a["levels_round"][0]["scene_type"].(row)["prime_level"].(string)},
		{"shows", a["matchmaking_gates"][0]["show_id"].(string)},
		{"shows", a["shows_selector_tab"][0]["tab_shows"].([]row)[0]["show"].(string)},
	}
	for _, c := range checks {
		if !ids(c.table)[c.id] {
			t.Errorf("%s has no row %q", c.table, c.id)
		}
	}
}

func TestLoadCatalog(t *testing.T) {
	t.Cleanup(resetCatalog)
	baseVer := Version()
	if HasRow("costumes_upper", "top_test_01") {
		t.Fatal("unexpected pre-existing test upper")
	}

	raw := `{
		"catalog_rev": "switch-11.6.1",
		"items": [
			{"slot": "upper", "game_ref": "top_test_01", "name": "Test Top", "origin": "store", "rarity": "rare", "deliverable": true, "price": 200},
			{"slot": "upper", "game_ref": "top_test_01", "name": "Duplicate Top", "origin": "store", "rarity": "rare", "deliverable": true, "price": 200},
			{"slot": "lower", "game_ref": "bottom_test_01", "name": "Test Bottom", "origin": "store", "rarity": "unknown", "deliverable": true, "price": 200},
			{"slot": "pattern", "game_ref": "pattern_undeliv", "name": "Skip Me", "origin": "store", "rarity": "common", "deliverable": false, "price": 80},
			{"slot": "emote", "game_ref": "emote_skip", "name": "Skip Slot", "origin": "store", "rarity": "common", "deliverable": true, "price": 100},
			{"slot": "faceplate", "game_ref": "face_zero", "name": "Zero Price", "origin": "store", "rarity": "common", "deliverable": true, "price": 0},
			{"slot": "faceplate", "game_ref": "face_base_02", "name": "Base Face", "origin": "base", "rarity": "common", "deliverable": true},
			{"slot": "colour", "game_ref": "colour_generic_002", "name": "Caramel Dup", "origin": "store", "rarity": "common", "deliverable": true, "price": 30}
		]
	}`
	p := filepath.Join(t.TempDir(), "catalog.json")
	if err := os.WriteFile(p, []byte(raw), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := LoadCatalog(p); err != nil {
		t.Fatalf("LoadCatalog: %v", err)
	}
	if Version() == baseVer {
		t.Fatal("expected content version to change after LoadCatalog")
	}
	for _, want := range [][2]string{
		{"costumes_upper", "top_test_01"},
		{"rewards", "top_test_01"},
		{"sym_store_bundles", BundleID("top_test_01")},
		{"localised_strings", "op_top_test_01"},
		{"costumes_lower", "bottom_test_01"},
		{"costumes_faceplates", "face_base_02"},
		{"rarities", "rare"},
		{"rarities", "epic"},
		{"rarities", "legendary"},
	} {
		if !HasRow(want[0], want[1]) {
			t.Errorf("missing expected row %s/%s", want[0], want[1])
		}
	}
	for _, drop := range [][2]string{
		{"costumes_patterns", "pattern_undeliv"},
		{"costumes_faceplates", "face_zero"},
		{"rewards", "face_base_02"},
		{"sym_store_bundles", BundleID("face_base_02")},
		{"rewards", "emote_skip"},
	} {
		if HasRow(drop[0], drop[1]) {
			t.Errorf("unexpected row %s/%s", drop[0], drop[1])
		}
	}
	var doc map[string]any
	if err := json.Unmarshal(Document(), &doc); err != nil {
		t.Fatal(err)
	}
	// Ensure duplicates (top_test_01 and Caramel) were not added twice.
	countID := func(table, id string) int {
		n := 0
		for _, r := range doc[table].([]any) {
			if r.(map[string]any)["id"] == id {
				n++
			}
		}
		return n
	}
	if got := countID("costumes_upper", "top_test_01"); got != 1 {
		t.Errorf("top_test_01 count = %d, want 1", got)
	}
	if got := countID("sym_store_bundles", BundleID(CaramelID)); got != 1 {
		t.Errorf("caramel bundle count = %d, want 1", got)
	}
	// Invalid rarity falls back to common.
	for _, r := range doc["costumes_lower"].([]any) {
		m := r.(map[string]any)
		if m["id"] == "bottom_test_01" && m["rarity"] != "common" {
			t.Errorf("bottom_test_01 rarity = %v, want common", m["rarity"])
		}
	}
}
