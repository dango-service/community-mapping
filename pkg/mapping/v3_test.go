package mapping

import (
	"os"
	"path/filepath"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestValidateVolumeMapForType(t *testing.T) {
	tests := []struct {
		name      string
		vols      VolumeMap
		entryType string
		want      bool
	}{
		{
			name:      "novel allows volume 1 ending at chapter 1",
			vols:      VolumeMap{"1": 1, "2": 2},
			entryType: "novel",
			want:      true,
		},
		{
			name:      "oneshot allows volume 1 ending at chapter 1",
			vols:      VolumeMap{"1": 1},
			entryType: "oneshot",
			want:      true,
		},
		{
			name:      "manga still rejects volume 1 ending at chapter 1",
			vols:      VolumeMap{"1": 1, "2": 5},
			entryType: "manga",
			want:      false,
		},
		{
			name:      "novel rejects non-increasing volumes",
			vols:      VolumeMap{"1": 2, "2": 2},
			entryType: "novel",
			want:      false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := ValidateVolumeMapForType(tc.vols, tc.entryType); got != tc.want {
				t.Errorf("ValidateVolumeMapForType(%v, %q) = %v, want %v", tc.vols, tc.entryType, got, tc.want)
			}
		})
	}
}

func TestV3EntryYAMLUnmarshalAndBuild(t *testing.T) {
	rawYAML := `
- title: Split Test Work
  type: novel
  mal_id: 100
  anilist_id: [200, 201]
  kitsu_id: 300
  mangaupdates_id: 73255118594
  mangadex_id: 7c7e605b-3122-4be1-a14b-940729570d3e
  start_year: 2026
  status: releasing
  merged_from:
    mal: [99]
  splits:
    - provider: anilist
      id: 200
      volumes: [1, 5]
      chapters: [1, 50]
    - provider: anilist
      id: 201
      volumes: [6, 10]
      chapters: [51, 100]
      chapter_offset: -50
  provider_volumes:
    mal:
      1: 10
      2: 20
    anilist:
      1: 12
      2: 24
- title: Split Test Work
  type: manga
  mal_id: 101
  anilist_id: 202
`
	var entries []Entry
	if err := yaml.Unmarshal([]byte(rawYAML), &entries); err != nil {
		t.Fatalf("yaml.Unmarshal failed: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("got %d entries, want 2", len(entries))
	}
	e := entries[0]
	if e.MangaUpdatesID.First() != 73255118594 {
		t.Errorf("MangaUpdatesID = %d, want 73255118594", e.MangaUpdatesID.First())
	}
	if e.MangaDexID.First() != "7c7e605b-3122-4be1-a14b-940729570d3e" {
		t.Errorf("MangaDexID = %q", e.MangaDexID.First())
	}
	if len(e.Splits) != 2 || e.Splits[1].ChapterOffset != -50 {
		t.Errorf("unexpected Splits: %+v", e.Splits)
	}

	tmp := t.TempDir()
	masterDir := filepath.Join(tmp, "master")
	genDir := filepath.Join(tmp, "generated")
	if err := os.MkdirAll(masterDir, 0755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(masterDir, "novel.yaml"), []byte(rawYAML), 0644); err != nil {
		t.Fatalf("write novel.yaml: %v", err)
	}

	if errs := Validate(ValidateOptions{MasterDir: masterDir, GeneratedDir: genDir}); len(errs) != 0 {
		t.Fatalf("Validate returned unexpected errors: %v", errs)
	}
	if err := Build(BuildOptions{MasterDir: masterDir, GeneratedDir: genDir}); err != nil {
		t.Fatalf("Build failed: %v", err)
	}
	for _, fname := range []string{"manifest.json", "by-kitsu.json", "by-mangaupdates.json", "by-mangadex.json", "by-title-all.json"} {
		if _, err := os.Stat(filepath.Join(genDir, fname)); err != nil {
			t.Errorf("expected generated file %s: %v", fname, err)
		}
	}
}
