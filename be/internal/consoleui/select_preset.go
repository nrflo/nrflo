package consoleui

import (
	"encoding/json"
	"os"
	"path/filepath"

	"charm.land/bubbles/v2/list"
)

const lastPresetTitle = "Last preset"

// LoadLastPreset reads the last new-chat selection; zero value when absent or unreadable.
func LoadLastPreset(path string) Selection {
	var sel Selection
	data, err := os.ReadFile(path)
	if err != nil || json.Unmarshal(data, &sel) != nil {
		return Selection{}
	}
	sel.ResumeID = ""
	return sel
}

// SaveLastPreset persists a new-chat selection; resume selections are ignored.
func SaveLastPreset(path string, sel Selection) error {
	if sel.ResumeID != "" || sel.Engine == "" {
		return nil
	}
	data, err := json.Marshal(sel)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

// lastPresetItem is a root leaf restarting the last new-chat selection; nil
// when none is saved or its engine/model is no longer offered.
func lastPresetItem(catalog Catalog, last Selection) []list.Item {
	if last.Engine == "" || !presetAvailable(catalog, last) {
		return nil
	}
	detail := last.Engine + " / "
	if last.Model == "" {
		detail += "default"
	} else {
		detail += last.Model
	}
	if last.Effort != "" {
		detail += " · " + last.Effort
	}
	if last.Profile != "" {
		detail += " · " + last.Profile
	}
	return []list.Item{selectionItem{selection: last, title: lastPresetTitle, detail: detail}}
}

func presetAvailable(catalog Catalog, sel Selection) bool {
	for _, engine := range catalog.Engines {
		if !engine.Enabled || engine.ID != sel.Engine {
			continue
		}
		if sel.Model == "" {
			return true
		}
		for _, m := range engine.Models {
			if m.ID == sel.Model {
				return true
			}
		}
	}
	return false
}
