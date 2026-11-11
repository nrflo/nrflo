package consoleui

import (
	"path/filepath"
	"testing"

	"be/internal/types"
)

func TestLastPreset_RoundTripAndRootRow(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "preset.json")
	if got := LoadLastPreset(path); got != (Selection{}) {
		t.Fatalf("missing file = %+v", got)
	}
	if err := SaveLastPreset(path, Selection{ResumeID: "x", Engine: "claude"}); err != nil {
		t.Fatal(err)
	}
	if got := LoadLastPreset(path); got != (Selection{}) {
		t.Fatalf("resume must not be saved: %+v", got)
	}
	want := Selection{Engine: "claude", Model: "opus", Effort: "high", Profile: "t0-hands"}
	if err := SaveLastPreset(path, want); err != nil {
		t.Fatal(err)
	}
	last := LoadLastPreset(path)
	if last != want {
		t.Fatalf("loaded %+v", last)
	}

	catalog := Catalog{Engines: []types.ConsoleEngineOption{{ID: "claude", Enabled: true, Models: []types.ConsoleModelOption{{ID: "opus"}}}}}
	items := selectionItems(catalog, last)
	row := items[0].(selectionItem)
	if row.title != lastPresetTitle || row.selection != want || row.detail != "claude / opus · high · t0-hands" {
		t.Fatalf("root row = %+v", row)
	}
	catalog.Engines[0].Models[0].ID = "sonnet"
	if first := selectionItems(catalog, last)[0].(selectionItem); first.title == lastPresetTitle {
		t.Fatal("unavailable preset must be hidden")
	}
}
