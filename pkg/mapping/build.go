package mapping

import (
	"bufio"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// BuildOptions holds paths for compiling distributions.
type BuildOptions struct {
	MasterDir    string
	GeneratedDir string
}

// Manifest describes the generated distribution bundle and schema version.
type Manifest struct {
	SchemaVersion int            `json:"schema_version"`
	EntryCount    int            `json:"entry_count"`
	ByType        map[string]int `json:"by_type"`
	ByProvider    map[string]int `json:"by_provider"`
}

// LoadYAMLFile loads entries from a YAML file.
func LoadYAMLFile(path string) ([]Entry, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("reading %s: %w", path, err)
	}

	if len(strings.TrimSpace(string(data))) == 0 {
		return nil, nil
	}

	var entries []Entry
	if err := yaml.Unmarshal(data, &entries); err != nil {
		return nil, fmt.Errorf("parsing YAML from %s: %w", path, err)
	}

	return entries, nil
}

// SaveYAMLFile writes entries to a YAML file in clean sorted order.
func SaveYAMLFile(path string, entries []Entry) error {
	sort.Slice(entries, func(i, j int) bool {
		return strings.ToLower(entries[i].Title) < strings.ToLower(entries[j].Title)
	})
	data, err := yaml.Marshal(entries)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

// MergeEntries combines datasets, allowing overrides to supersede base entries.
func MergeEntries(baseEntries []Entry, overrides []Entry) []Entry {
	overrideIndex := make(map[string]Entry)
	for _, ov := range overrides {
		for _, id := range ov.MALID.AllNonZero() {
			overrideIndex[fmt.Sprintf("mal:%d", id)] = ov
		}
		for _, id := range ov.AniListID.AllNonZero() {
			overrideIndex[fmt.Sprintf("al:%d", id)] = ov
		}
		for _, id := range ov.KitsuID.AllNonZero() {
			overrideIndex[fmt.Sprintf("kt:%d", id)] = ov
		}
		for _, id := range ov.MangaUpdatesID.AllNonZero() {
			overrideIndex[fmt.Sprintf("mu:%d", id)] = ov
		}
		for _, id := range ov.MangaDexID.AllNonEmpty() {
			overrideIndex[fmt.Sprintf("md:%s", strings.ToLower(id))] = ov
		}
	}

	seen := make(map[string]bool)
	var result []Entry

	for _, item := range baseEntries {
		finalItem := item

		if ov, ok := findOverride(item, overrideIndex); ok {
			finalItem = ov
		}

		key := fmt.Sprintf("%s:%s", finalItem.Type, strings.ToLower(strings.TrimSpace(finalItem.Title)))
		if !seen[key] {
			seen[key] = true
			result = append(result, finalItem)
		}
	}

	sort.Slice(result, func(i, j int) bool {
		return strings.ToLower(result[i].Title) < strings.ToLower(result[j].Title)
	})

	return result
}

func findOverride(item Entry, overrideIndex map[string]Entry) (Entry, bool) {
	for _, id := range item.MALID.AllNonZero() {
		if ov, ok := overrideIndex[fmt.Sprintf("mal:%d", id)]; ok {
			return ov, true
		}
	}
	for _, id := range item.AniListID.AllNonZero() {
		if ov, ok := overrideIndex[fmt.Sprintf("al:%d", id)]; ok {
			return ov, true
		}
	}
	for _, id := range item.KitsuID.AllNonZero() {
		if ov, ok := overrideIndex[fmt.Sprintf("kt:%d", id)]; ok {
			return ov, true
		}
	}
	for _, id := range item.MangaUpdatesID.AllNonZero() {
		if ov, ok := overrideIndex[fmt.Sprintf("mu:%d", id)]; ok {
			return ov, true
		}
	}
	for _, id := range item.MangaDexID.AllNonEmpty() {
		if ov, ok := overrideIndex[fmt.Sprintf("md:%s", strings.ToLower(id))]; ok {
			return ov, true
		}
	}
	return Entry{}, false
}

// Build compiles master YAML files to generated JSON and SQLite distribution packages.
func Build(opts BuildOptions) error {
	mangaPath := filepath.Join(opts.MasterDir, "manga.yaml")
	manhwaPath := filepath.Join(opts.MasterDir, "manhwa.yaml")
	manhuaPath := filepath.Join(opts.MasterDir, "manhua.yaml")
	novelPath := filepath.Join(opts.MasterDir, "novel.yaml")
	overridesPath := filepath.Join(opts.MasterDir, "overrides.yaml")

	manga, _ := LoadYAMLFile(mangaPath)
	manhwa, _ := LoadYAMLFile(manhwaPath)
	manhua, _ := LoadYAMLFile(manhuaPath)
	novels, _ := LoadYAMLFile(novelPath)
	overrides, _ := LoadYAMLFile(overridesPath)

	allBase := append(append(append(manga, manhwa...), manhua...), novels...)
	allEntries := MergeEntries(allBase, overrides)

	// Load official titles/metadata snapshot
	snapshotPath := filepath.Join(opts.MasterDir, "..", "data", "titles.json.gz")
	snapIndex, _ := loadSnapshot(snapshotPath)

	// Enrich allEntries with snapshot synonyms and optional metadata (kt, mu, md, start_year, status)
	for i := range allEntries {
		e := &allEntries[i]
		seen := make(map[string]bool)
		for _, s := range e.Synonyms {
			seen[strings.ToLower(strings.TrimSpace(s))] = true
		}

		rec, found := lookupSnapshot(e, snapIndex)
		if !found {
			continue
		}

		cleanMain := strings.ToLower(strings.TrimSpace(e.Title))
		for _, s := range rec.Synonyms {
			ts := strings.TrimSpace(s)
			low := strings.ToLower(ts)
			if ts != "" && !seen[low] && low != cleanMain {
				seen[low] = true
				e.Synonyms = append(e.Synonyms, ts)
			}
		}

		if e.KitsuID.First() == 0 && rec.KT > 0 {
			e.KitsuID = IDVal{rec.KT}
		}
		if e.MangaUpdatesID.First() == 0 && rec.MU > 0 {
			e.MangaUpdatesID = ID64Val{rec.MU}
		}
		if e.MangaDexID.First() == "" && strings.TrimSpace(rec.MD) != "" {
			e.MangaDexID = IDStrVal{strings.TrimSpace(rec.MD)}
		}
		if e.StartYear == 0 && rec.StartYear > 0 {
			e.StartYear = rec.StartYear
		}
		if e.Status == "" && AllowedStatuses[strings.ToLower(rec.Status)] {
			e.Status = strings.ToLower(rec.Status)
		}
	}

	_ = os.RemoveAll(opts.GeneratedDir)
	if err := os.MkdirAll(opts.GeneratedDir, 0755); err != nil {
		return fmt.Errorf("creating generated dir: %w", err)
	}

	// 1. Separate into groups
	var comics []Entry
	var novelList []Entry
	var mangaList []Entry
	var manhwaList []Entry
	var manhuaList []Entry
	var leanEntries []LeanEntry
	byType := make(map[string]int)
	byProvider := map[string]int{
		"mal_id":          0,
		"anilist_id":      0,
		"kitsu_id":        0,
		"mangadex_id":     0,
		"mangaupdates_id": 0,
	}

	for _, e := range allEntries {
		leanEntries = append(leanEntries, e.ToLean())

		if len(e.MALID.AllNonZero()) > 0 {
			byProvider["mal_id"]++
		}
		if len(e.AniListID.AllNonZero()) > 0 {
			byProvider["anilist_id"]++
		}
		if len(e.KitsuID.AllNonZero()) > 0 {
			byProvider["kitsu_id"]++
		}
		if len(e.MangaDexID.AllNonEmpty()) > 0 {
			byProvider["mangadex_id"]++
		}
		if len(e.MangaUpdatesID.AllNonZero()) > 0 {
			byProvider["mangaupdates_id"]++
		}

		t := strings.ToLower(e.Type)
		byType[t]++
		if t == "novel" {
			novelList = append(novelList, e)
		} else {
			comics = append(comics, e)
		}

		switch t {
		case "manga", "oneshot":
			mangaList = append(mangaList, e)
		case "manhwa":
			manhwaList = append(manhwaList, e)
		case "manhua":
			manhuaList = append(manhuaList, e)
		}
	}

	manifest := Manifest{
		SchemaVersion: SchemaVersion,
		EntryCount:    len(allEntries),
		ByType:        byType,
		ByProvider:    byProvider,
	}
	if err := writeJSON(filepath.Join(opts.GeneratedDir, "manifest.json"), manifest, false); err != nil {
		return err
	}

	// 2. mapping.json & mapping.min.json (Full dataset: comics + novels)
	if err := writeJSON(filepath.Join(opts.GeneratedDir, "mapping.json"), allEntries, false); err != nil {
		return err
	}
	if err := writeJSON(filepath.Join(opts.GeneratedDir, "mapping.min.json"), allEntries, true); err != nil {
		return err
	}

	// 3. mapping.lean.json & mapping.lean.min.json (Lean dataset: IDs + volumes without heavy synonyms)
	if err := writeJSON(filepath.Join(opts.GeneratedDir, "mapping.lean.json"), leanEntries, false); err != nil {
		return err
	}
	if err := writeJSON(filepath.Join(opts.GeneratedDir, "mapping.lean.min.json"), leanEntries, true); err != nil {
		return err
	}

	// 4. comics.json & comics.min.json (The visual formats: manga + manhwa + manhua)
	if err := writeJSON(filepath.Join(opts.GeneratedDir, "comics.json"), comics, false); err != nil {
		return err
	}
	if err := writeJSON(filepath.Join(opts.GeneratedDir, "comics.min.json"), comics, true); err != nil {
		return err
	}

	// 5. novels.json & novels.min.json (Novels only)
	if err := writeJSON(filepath.Join(opts.GeneratedDir, "novels.json"), novelList, false); err != nil {
		return err
	}
	if err := writeJSON(filepath.Join(opts.GeneratedDir, "novels.min.json"), novelList, true); err != nil {
		return err
	}

	// 6. Granular format distributions
	if err := writeJSON(filepath.Join(opts.GeneratedDir, "manga.json"), mangaList, false); err != nil {
		return err
	}
	if err := writeJSON(filepath.Join(opts.GeneratedDir, "manga.min.json"), mangaList, true); err != nil {
		return err
	}
	if err := writeJSON(filepath.Join(opts.GeneratedDir, "manhwa.json"), manhwaList, false); err != nil {
		return err
	}
	if err := writeJSON(filepath.Join(opts.GeneratedDir, "manhwa.min.json"), manhwaList, true); err != nil {
		return err
	}
	if err := writeJSON(filepath.Join(opts.GeneratedDir, "manhua.json"), manhuaList, false); err != nil {
		return err
	}
	if err := writeJSON(filepath.Join(opts.GeneratedDir, "manhua.min.json"), manhuaList, true); err != nil {
		return err
	}

	// 7. Lookups by service ID and title
	byMAL := make(map[string]Entry)
	byAniList := make(map[string]Entry)
	byKitsu := make(map[string]Entry)
	byMU := make(map[string]Entry)
	byMD := make(map[string]Entry)
	byTitle := make(map[string]Entry)
	byTitleAll := make(map[string][]Entry)
	titleSeenEntry := make(map[string]map[int]bool)
	var unmapped []Entry

	addTitleEntry := func(key string, idx int, e Entry) {
		if key == "" {
			return
		}
		if _, exists := byTitle[key]; !exists {
			byTitle[key] = e
		}
		if titleSeenEntry[key] == nil {
			titleSeenEntry[key] = make(map[int]bool)
		}
		if !titleSeenEntry[key][idx] {
			titleSeenEntry[key][idx] = true
			byTitleAll[key] = append(byTitleAll[key], e)
		}
	}

	for idx, e := range allEntries {
		malIDs := e.MALID.AllNonZero()
		alIDs := e.AniListID.AllNonZero()
		ktIDs := e.KitsuID.AllNonZero()
		muIDs := e.MangaUpdatesID.AllNonZero()
		mdIDs := e.MangaDexID.AllNonEmpty()

		for _, id := range malIDs {
			byMAL[strconv.Itoa(id)] = e
		}
		for _, id := range alIDs {
			byAniList[strconv.Itoa(id)] = e
		}
		for _, id := range ktIDs {
			byKitsu[strconv.Itoa(id)] = e
		}
		for _, id := range muIDs {
			byMU[strconv.FormatInt(id, 10)] = e
		}
		for _, id := range mdIDs {
			byMD[id] = e
		}

		addTitleEntry(CleanTitle(e.Title), idx, e)
		for _, syn := range e.Synonyms {
			addTitleEntry(CleanTitle(syn), idx, e)
		}

		if len(malIDs) == 0 || len(alIDs) == 0 {
			unmapped = append(unmapped, e)
		}
	}

	lookups := []struct {
		name string
		data interface{}
	}{
		{"by-mal", byMAL},
		{"by-anilist", byAniList},
		{"by-kitsu", byKitsu},
		{"by-mangaupdates", byMU},
		{"by-mangadex", byMD},
		{"by-title", byTitle},
		{"by-title-all", byTitleAll},
	}
	for _, lk := range lookups {
		if err := writeJSON(filepath.Join(opts.GeneratedDir, lk.name+".json"), lk.data, false); err != nil {
			return err
		}
		if err := writeJSON(filepath.Join(opts.GeneratedDir, lk.name+".min.json"), lk.data, true); err != nil {
			return err
		}
	}

	// 8. unmapped.yaml
	unmappedYAML, err := yaml.Marshal(unmapped)
	if err != nil {
		return fmt.Errorf("marshaling unmapped.yaml: %w", err)
	}
	if err := os.WriteFile(filepath.Join(opts.GeneratedDir, "unmapped.yaml"), unmappedYAML, 0644); err != nil {
		return err
	}

	// 9. SQLite databases & SQL dumps
	if err := buildSingleSQLite(opts.GeneratedDir, "mapping", allEntries); err != nil {
		return fmt.Errorf("building mapping sqlite: %w", err)
	}
	if err := buildSingleSQLite(opts.GeneratedDir, "comics", comics); err != nil {
		return fmt.Errorf("building comics sqlite: %w", err)
	}
	if err := buildSingleSQLite(opts.GeneratedDir, "manga", mangaList); err != nil {
		return fmt.Errorf("building manga sqlite: %w", err)
	}
	if err := buildSingleSQLite(opts.GeneratedDir, "manhwa", manhwaList); err != nil {
		return fmt.Errorf("building manhwa sqlite: %w", err)
	}
	if err := buildSingleSQLite(opts.GeneratedDir, "manhua", manhuaList); err != nil {
		return fmt.Errorf("building manhua sqlite: %w", err)
	}
	if err := buildSingleSQLite(opts.GeneratedDir, "novels", novelList); err != nil {
		return fmt.Errorf("building novels sqlite: %w", err)
	}

	return nil
}

func buildSingleSQLite(generatedDir string, baseName string, entries []Entry) error {
	sqlPath := filepath.Join(generatedDir, baseName+".sql")
	dbPath := filepath.Join(generatedDir, baseName+".db")

	f, err := os.Create(sqlPath)
	if err != nil {
		return fmt.Errorf("creating %s.sql: %w", baseName, err)
	}
	defer f.Close()

	w := bufio.NewWriter(f)
	w.WriteString("PRAGMA synchronous = OFF;\n")
	w.WriteString("PRAGMA journal_mode = MEMORY;\n")
	w.WriteString("BEGIN TRANSACTION;\n\n")

	w.WriteString("DROP TABLE IF EXISTS meta;\n")
	w.WriteString("CREATE TABLE meta (\n")
	w.WriteString("    key TEXT PRIMARY KEY,\n")
	w.WriteString("    value TEXT NOT NULL\n")
	w.WriteString(");\n")
	w.WriteString(fmt.Sprintf("INSERT INTO meta VALUES ('schema_version', '%d');\n\n", SchemaVersion))

	w.WriteString("DROP TABLE IF EXISTS entries;\n")
	w.WriteString("CREATE TABLE entries (\n")
	w.WriteString("    id INTEGER PRIMARY KEY,\n")
	w.WriteString("    title TEXT NOT NULL,\n")
	w.WriteString("    type TEXT NOT NULL,\n")
	w.WriteString("    mal_id INTEGER,\n")
	w.WriteString("    anilist_id INTEGER,\n")
	w.WriteString("    kitsu_id INTEGER,\n")
	w.WriteString("    mangaupdates_id INTEGER,\n")
	w.WriteString("    mangadex_id TEXT,\n")
	w.WriteString("    start_year INTEGER,\n")
	w.WriteString("    status TEXT\n")
	w.WriteString(");\n\n")

	w.WriteString("DROP TABLE IF EXISTS entry_ids;\n")
	w.WriteString("CREATE TABLE entry_ids (\n")
	w.WriteString("    entry_id INTEGER NOT NULL,\n")
	w.WriteString("    provider TEXT NOT NULL,\n")
	w.WriteString("    external_id TEXT NOT NULL,\n")
	w.WriteString("    is_merged_from INTEGER NOT NULL DEFAULT 0,\n")
	w.WriteString("    vol_start INTEGER,\n")
	w.WriteString("    vol_end INTEGER,\n")
	w.WriteString("    ch_start INTEGER,\n")
	w.WriteString("    ch_end INTEGER,\n")
	w.WriteString("    ch_offset INTEGER NOT NULL DEFAULT 0\n")
	w.WriteString(");\n\n")

	w.WriteString("DROP TABLE IF EXISTS synonyms;\n")
	w.WriteString("CREATE TABLE synonyms (\n")
	w.WriteString("    entry_id INTEGER NOT NULL,\n")
	w.WriteString("    title TEXT NOT NULL\n")
	w.WriteString(");\n\n")

	w.WriteString("DROP TABLE IF EXISTS volumes;\n")
	w.WriteString("CREATE TABLE volumes (\n")
	w.WriteString("    entry_id INTEGER NOT NULL,\n")
	w.WriteString("    volume INTEGER NOT NULL,\n")
	w.WriteString("    end_chapter INTEGER NOT NULL,\n")
	w.WriteString("    PRIMARY KEY (entry_id, volume)\n")
	w.WriteString(");\n\n")

	w.WriteString("DROP TABLE IF EXISTS entry_volumes;\n")
	w.WriteString("CREATE TABLE entry_volumes (\n")
	w.WriteString("    entry_id INTEGER NOT NULL,\n")
	w.WriteString("    provider TEXT NOT NULL,\n")
	w.WriteString("    volume INTEGER NOT NULL,\n")
	w.WriteString("    end_chapter INTEGER NOT NULL,\n")
	w.WriteString("    PRIMARY KEY (entry_id, provider, volume)\n")
	w.WriteString(");\n\n")

	escapeSQL := func(s string) string {
		return strings.ReplaceAll(s, "'", "''")
	}
	nullableInt64 := func(v int64) string {
		if v <= 0 {
			return "NULL"
		}
		return strconv.FormatInt(v, 10)
	}
	nullableText := func(s string) string {
		t := strings.TrimSpace(s)
		if t == "" {
			return "NULL"
		}
		return "'" + escapeSQL(t) + "'"
	}

	for i, e := range entries {
		entryID := i + 1
		w.WriteString(fmt.Sprintf("INSERT INTO entries VALUES (%d, '%s', '%s', %d, %d, %s, %s, %s, %s, %s);\n",
			entryID,
			escapeSQL(e.Title),
			escapeSQL(e.Type),
			e.MALID.First(),
			e.AniListID.First(),
			nullableInt64(int64(e.KitsuID.First())),
			nullableInt64(e.MangaUpdatesID.First()),
			nullableText(e.MangaDexID.First()),
			nullableInt64(int64(e.StartYear)),
			nullableText(e.Status),
		))

		splitByKey := make(map[string]SplitMapping)
		for _, sp := range e.Splits {
			splitByKey[strings.ToLower(sp.Provider)+":"+string(sp.ID)] = sp
		}

		writeIDRow := func(prov, extID string, merged int) {
			vs, ve, cs, ce := "NULL", "NULL", "NULL", "NULL"
			offset := 0
			if merged == 0 {
				if sp, ok := splitByKey[prov+":"+extID]; ok {
					if sp.Volumes != nil {
						vs = strconv.Itoa(sp.Volumes[0])
						ve = strconv.Itoa(sp.Volumes[1])
					}
					if sp.Chapters != nil {
						cs = strconv.Itoa(sp.Chapters[0])
						ce = strconv.Itoa(sp.Chapters[1])
					}
					offset = sp.ChapterOffset
				}
			}
			w.WriteString(fmt.Sprintf("INSERT INTO entry_ids VALUES (%d, '%s', '%s', %d, %s, %s, %s, %s, %d);\n",
				entryID, escapeSQL(prov), escapeSQL(extID), merged, vs, ve, cs, ce, offset))
		}

		for _, id := range e.MALID.AllNonZero() {
			writeIDRow("mal", strconv.Itoa(id), 0)
		}
		for _, id := range e.AniListID.AllNonZero() {
			writeIDRow("anilist", strconv.Itoa(id), 0)
		}
		for _, id := range e.KitsuID.AllNonZero() {
			writeIDRow("kitsu", strconv.Itoa(id), 0)
		}
		for _, id := range e.MangaUpdatesID.AllNonZero() {
			writeIDRow("mangaupdates", strconv.FormatInt(id, 10), 0)
		}
		for _, id := range e.MangaDexID.AllNonEmpty() {
			writeIDRow("mangadex", id, 0)
		}
		for prov, ids := range e.MergedFrom {
			for _, id := range ids {
				if strings.TrimSpace(string(id)) != "" {
					writeIDRow(strings.ToLower(prov), string(id), 1)
				}
			}
		}

		for _, syn := range e.Synonyms {
			cleanSyn := strings.TrimSpace(syn)
			if cleanSyn != "" {
				w.WriteString(fmt.Sprintf("INSERT INTO synonyms VALUES (%d, '%s');\n", entryID, escapeSQL(cleanSyn)))
			}
		}

		for volStr, ch := range e.Volumes {
			vNum, err := strconv.Atoi(volStr)
			if err == nil {
				w.WriteString(fmt.Sprintf("INSERT INTO volumes VALUES (%d, %d, %d);\n", entryID, vNum, ch))
			}
		}

		for prov, vm := range e.ProviderVolumes {
			p := strings.ToLower(prov)
			for volStr, ch := range vm {
				vNum, err := strconv.Atoi(volStr)
				if err == nil {
					w.WriteString(fmt.Sprintf("INSERT INTO entry_volumes VALUES (%d, '%s', %d, %d);\n", entryID, escapeSQL(p), vNum, ch))
				}
			}
		}
	}

	w.WriteString("\nCREATE INDEX idx_entries_title ON entries(title);\n")
	w.WriteString("CREATE INDEX idx_entries_mal ON entries(mal_id);\n")
	w.WriteString("CREATE INDEX idx_entries_anilist ON entries(anilist_id);\n")
	w.WriteString("CREATE INDEX idx_entries_kitsu ON entries(kitsu_id);\n")
	w.WriteString("CREATE INDEX idx_entries_mu ON entries(mangaupdates_id);\n")
	w.WriteString("CREATE INDEX idx_entries_md ON entries(mangadex_id);\n")
	w.WriteString("CREATE INDEX idx_entries_type ON entries(type);\n")
	w.WriteString("CREATE INDEX idx_entry_ids_lookup ON entry_ids(provider, external_id);\n")
	w.WriteString("CREATE INDEX idx_entry_ids_entry ON entry_ids(entry_id);\n")
	w.WriteString("CREATE INDEX idx_synonyms_title ON synonyms(title);\n")
	w.WriteString("CREATE INDEX idx_synonyms_entry ON synonyms(entry_id);\n")
	w.WriteString("CREATE INDEX idx_volumes_entry ON volumes(entry_id);\n")
	w.WriteString("CREATE INDEX idx_entry_volumes_entry ON entry_volumes(entry_id, provider);\n")
	w.WriteString("COMMIT;\n")

	if err := w.Flush(); err != nil {
		return fmt.Errorf("flushing %s.sql: %w", baseName, err)
	}

	if sqliteBin, err := exec.LookPath("sqlite3"); err == nil && sqliteBin != "" {
		_ = os.Remove(dbPath)
		cmd := exec.Command(sqliteBin, dbPath)
		cmd.Stdin = strings.NewReader(fmt.Sprintf(".read \"%s\"\n", filepath.ToSlash(sqlPath)))
		if out, err := cmd.CombinedOutput(); err != nil {
			fmt.Printf("Warning: sqlite3 execution error for %s: %v (%s)\n", baseName, err, string(out))
		} else {
			fmt.Printf("Generated SQLite database: %s\n", filepath.ToSlash(filepath.Join("generated", baseName+".db")))
		}
	}

	return nil
}

func writeJSON(path string, data interface{}, minified bool) error {
	var raw []byte
	var err error
	if minified {
		raw, err = json.Marshal(data)
	} else {
		raw, err = json.MarshalIndent(data, "", "  ")
	}
	if err != nil {
		return fmt.Errorf("marshaling %s: %w", path, err)
	}
	if !minified {
		raw = append(raw, '\n')
	}
	return os.WriteFile(path, raw, 0644)
}

type titleSnapshotRecord struct {
	Title     string   `json:"title"`
	MAL       int      `json:"mal,omitempty"`
	AL        int      `json:"al,omitempty"`
	KT        int      `json:"kt,omitempty"`
	MU        int64    `json:"mu,omitempty"`
	MD        string   `json:"md,omitempty"`
	StartYear int      `json:"start_year,omitempty"`
	Status    string   `json:"status,omitempty"`
	Synonyms  []string `json:"synonyms,omitempty"`
}

func lookupSnapshot(e *Entry, index map[string]titleSnapshotRecord) (titleSnapshotRecord, bool) {
	if malID := e.MALID.First(); malID > 0 {
		if rec, ok := index[fmt.Sprintf("mal:%d", malID)]; ok {
			return rec, true
		}
	}
	if alID := e.AniListID.First(); alID > 0 {
		if rec, ok := index[fmt.Sprintf("al:%d", alID)]; ok {
			return rec, true
		}
	}
	if rec, ok := index[fmt.Sprintf("title:%s", strings.ToLower(strings.TrimSpace(e.Title)))]; ok {
		return rec, true
	}
	return titleSnapshotRecord{}, false
}

func loadSnapshot(path string) (map[string]titleSnapshotRecord, error) {
	result := make(map[string]titleSnapshotRecord)
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return result, nil
		}
		return nil, err
	}
	defer f.Close()

	var reader io.Reader = f
	if strings.HasSuffix(path, ".gz") {
		gz, err := gzip.NewReader(f)
		if err != nil {
			return nil, err
		}
		defer gz.Close()
		reader = gz
	}

	var records []titleSnapshotRecord
	if err := json.NewDecoder(reader).Decode(&records); err != nil {
		return nil, err
	}

	for _, r := range records {
		if r.MAL > 0 {
			result[fmt.Sprintf("mal:%d", r.MAL)] = r
		}
		if r.AL > 0 {
			result[fmt.Sprintf("al:%d", r.AL)] = r
		}
		if r.KT > 0 {
			result[fmt.Sprintf("kt:%d", r.KT)] = r
		}
		if r.MU > 0 {
			result[fmt.Sprintf("mu:%d", r.MU)] = r
		}
		if md := strings.TrimSpace(r.MD); md != "" {
			result[fmt.Sprintf("md:%s", strings.ToLower(md))] = r
		}
		if r.Title != "" {
			result[fmt.Sprintf("title:%s", strings.ToLower(strings.TrimSpace(r.Title)))] = r
		}
	}

	return result, nil
}
