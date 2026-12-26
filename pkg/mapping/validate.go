package mapping

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ValidateOptions contains paths needed for validation.
type ValidateOptions struct {
	MasterDir    string
	GeneratedDir string
}

// Validate checks schema rules, ID uniqueness across providers, split bounds, and generated synchronization.
func Validate(opts ValidateOptions) []string {
	var errs []string

	files := []string{"manga.yaml", "manhwa.yaml", "manhua.yaml", "novel.yaml", "overrides.yaml"}
	var allBase []Entry
	var overrides []Entry

	for _, fname := range files {
		fpath := filepath.Join(opts.MasterDir, fname)
		entries, err := LoadYAMLFile(fpath)
		if err != nil {
			errs = append(errs, fmt.Sprintf("[%s] %v", fname, err))
			continue
		}

		if fname == "overrides.yaml" {
			overrides = entries
		} else {
			allBase = append(allBase, entries...)
		}

		for idx, e := range entries {
			if strings.TrimSpace(e.Title) == "" {
				errs = append(errs, fmt.Sprintf("[%s] Entry #%d has an empty title", fname, idx+1))
			}
			if !AllowedTypes[strings.ToLower(e.Type)] {
				errs = append(errs, fmt.Sprintf("[%s] Entry '%s' has invalid type '%s' (allowed: manga, manhwa, manhua, novel, oneshot)", fname, e.Title, e.Type))
			}
			if e.Status != "" && !AllowedStatuses[strings.ToLower(e.Status)] {
				errs = append(errs, fmt.Sprintf("[%s] Entry '%s' has invalid status '%s'", fname, e.Title, e.Status))
			}
			if e.StartYear != 0 && (e.StartYear < 1900 || e.StartYear > 2100) {
				errs = append(errs, fmt.Sprintf("[%s] Entry '%s' has invalid start_year %d", fname, e.Title, e.StartYear))
			}
			if len(e.Volumes) > 0 && !ValidateVolumeMapForType(e.Volumes, e.Type) {
				errs = append(errs, fmt.Sprintf("[%s] Entry '%s' has an invalid volume map: volumes must start at 1, be sequential without gaps, and have strictly increasing chapter numbers", fname, e.Title))
			}
			for prov, vm := range e.ProviderVolumes {
				if !AllowedProviders[strings.ToLower(prov)] {
					errs = append(errs, fmt.Sprintf("[%s] Entry '%s' has invalid provider_volumes key '%s'", fname, e.Title, prov))
					continue
				}
				if len(vm) > 0 && !ValidateVolumeMapForType(vm, e.Type) {
					errs = append(errs, fmt.Sprintf("[%s] Entry '%s' has an invalid provider_volumes[%s] map", fname, e.Title, prov))
				}
			}
			for prov := range e.MergedFrom {
				if !AllowedProviders[strings.ToLower(prov)] {
					errs = append(errs, fmt.Sprintf("[%s] Entry '%s' has invalid merged_from provider '%s'", fname, e.Title, prov))
				}
			}
			for si, sp := range e.Splits {
				if !AllowedProviders[strings.ToLower(sp.Provider)] {
					errs = append(errs, fmt.Sprintf("[%s] Entry '%s' split #%d has invalid provider '%s'", fname, e.Title, si+1, sp.Provider))
				}
				if strings.TrimSpace(string(sp.ID)) == "" {
					errs = append(errs, fmt.Sprintf("[%s] Entry '%s' split #%d has empty id", fname, e.Title, si+1))
				}
				if sp.Volumes != nil && (sp.Volumes[0] < 1 || sp.Volumes[1] < sp.Volumes[0]) {
					errs = append(errs, fmt.Sprintf("[%s] Entry '%s' split #%d has invalid volumes range [%d, %d]", fname, e.Title, si+1, sp.Volumes[0], sp.Volumes[1]))
				}
				if sp.Chapters != nil && (sp.Chapters[0] < 1 || sp.Chapters[1] < sp.Chapters[0]) {
					errs = append(errs, fmt.Sprintf("[%s] Entry '%s' split #%d has invalid chapters range [%d, %d]", fname, e.Title, si+1, sp.Chapters[0], sp.Chapters[1]))
				}
			}
		}
	}

	// 2. ID uniqueness validation across all providers
	seenMAL := make(map[int]string)
	seenAL := make(map[int]string)
	seenKT := make(map[int]string)
	seenMU := make(map[int64]string)
	seenMD := make(map[string]string)

	merged := MergeEntries(allBase, overrides)
	for _, e := range merged {
		for _, id := range e.MALID.AllNonZero() {
			if existing, found := seenMAL[id]; found {
				errs = append(errs, fmt.Sprintf("Duplicate MAL ID %d found in '%s' and '%s'", id, e.Title, existing))
			} else {
				seenMAL[id] = e.Title
			}
		}

		for _, id := range e.AniListID.AllNonZero() {
			if existing, found := seenAL[id]; found {
				errs = append(errs, fmt.Sprintf("Duplicate AniList ID %d found in '%s' and '%s'", id, e.Title, existing))
			} else {
				seenAL[id] = e.Title
			}
		}

		for _, id := range e.KitsuID.AllNonZero() {
			if existing, found := seenKT[id]; found {
				errs = append(errs, fmt.Sprintf("Duplicate Kitsu ID %d found in '%s' and '%s'", id, e.Title, existing))
			} else {
				seenKT[id] = e.Title
			}
		}

		for _, id := range e.MangaUpdatesID.AllNonZero() {
			if existing, found := seenMU[id]; found {
				errs = append(errs, fmt.Sprintf("Duplicate MangaUpdates ID %d found in '%s' and '%s'", id, e.Title, existing))
			} else {
				seenMU[id] = e.Title
			}
		}

		for _, id := range e.MangaDexID.AllNonEmpty() {
			key := strings.ToLower(id)
			if existing, found := seenMD[key]; found {
				errs = append(errs, fmt.Sprintf("Duplicate MangaDex ID %s found in '%s' and '%s'", id, e.Title, existing))
			} else {
				seenMD[key] = e.Title
			}
		}
	}

	// 3. Verify generated sync (if generated files exist)
	mappingPath := filepath.Join(opts.GeneratedDir, "mapping.json")
	diskData, err := os.ReadFile(mappingPath)
	if err != nil {
		if os.IsNotExist(err) {
			return errs
		}
		errs = append(errs, fmt.Sprintf("Error reading %s: %s", mappingPath, err))
		return errs
	}

	var diskEntries []Entry
	if err := json.Unmarshal(diskData, &diskEntries); err != nil {
		errs = append(errs, fmt.Sprintf("Failed to parse %s: %s", mappingPath, err))
		return errs
	}

	if len(diskEntries) != len(merged) {
		errs = append(errs, fmt.Sprintf("generated/mapping.json count (%d) does not match master (%d). Run 'go run ./cmd/mapping build'", len(diskEntries), len(merged)))
	} else {
		for i := range merged {
			if merged[i].Title != diskEntries[i].Title {
				errs = append(errs, fmt.Sprintf("Mismatch at index %d: master '%s' vs generated '%s'", i, merged[i].Title, diskEntries[i].Title))
				break
			}
		}
	}

	return errs
}
