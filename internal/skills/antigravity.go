package skills

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"lichen/internal/config"
)

const antigravity = "antigravity"

type agySkillsEntry struct {
	Path        string   `json:"path"`
	IncludeOnly []string `json:"include_only"`
}

func antigravityManifestPath() (string, error) {
	return config.HomeJoin(".gemini", "config", "skills.json")
}

// wantsAntigravityManifest reports whether a skill for these harnesses
// is listed in ~/.gemini/config/skills.json rather than linked.
func wantsAntigravityManifest(names []string) bool {
	return antigravityUsesManifest &&
		slices.Contains(names, antigravity) &&
		!slices.Contains(names, universal)
}

// syncAntigravityManifest keeps lichen's entry in
// ~/.gemini/config/skills.json: private, narrowed by include_only to
// names. Everything else in the file is left as it is.
func syncAntigravityManifest(private string, names []string) error {
	p, err := antigravityManifestPath()
	if err != nil {
		return err
	}
	doc := map[string]json.RawMessage{}
	if _, err := config.ReadJSON(p, &doc); err != nil {
		return err
	}
	var entries []json.RawMessage
	if raw, ok := doc["entries"]; ok {
		if err := json.Unmarshal(raw, &entries); err != nil {
			return fmt.Errorf("parsing %s: entries: %w", p, err)
		}
	}
	var ours agySkillsEntry
	i := slices.IndexFunc(entries, func(raw json.RawMessage) bool {
		ours = agySkillsEntry{}
		return json.Unmarshal(raw, &ours) == nil && ours.Path != "" &&
			strings.EqualFold(filepath.Clean(ours.Path), filepath.Clean(private))
	})

	switch {
	case len(names) == 0 && i < 0:
		return nil
	case len(names) == 0:
		entries = slices.Delete(entries, i, i+1)
	case i >= 0 && slices.Equal(ours.IncludeOnly, names):
		return nil
	default:
		raw, err := json.Marshal(agySkillsEntry{Path: filepath.ToSlash(private), IncludeOnly: names})
		if err != nil {
			return err
		}
		if i < 0 {
			entries = append(entries, raw)
		} else {
			entries[i] = raw
		}
	}

	if len(entries) == 0 {
		delete(doc, "entries")
	} else if doc["entries"], err = json.Marshal(entries); err != nil {
		return err
	}
	if len(doc) == 0 {
		return os.Remove(p)
	}
	return config.WriteJSON(p, doc)
}
