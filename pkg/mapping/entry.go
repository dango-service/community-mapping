package mapping

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// SchemaVersion is the current generated distribution schema version.
const SchemaVersion = 3

// IDVal represents a service identifier which can be either a single integer
// or a list of integers (for split database entries). 0 represents unmapped.
type IDVal []int

// First returns the first non-zero ID, or 0 if none.
func (id IDVal) First() int {
	for _, v := range id {
		if v > 0 {
			return v
		}
	}
	return 0
}

// Has returns true if the specified target ID is present in IDVal.
func (id IDVal) Has(target int) bool {
	for _, v := range id {
		if v == target {
			return true
		}
	}
	return false
}

// AllNonZero returns all positive integers in this ID value.
func (id IDVal) AllNonZero() []int {
	var res []int
	for _, v := range id {
		if v > 0 {
			res = append(res, v)
		}
	}
	return res
}

// UnmarshalYAML handles both a single integer (e.g. 12345) and a list ([123, 456]).
func (id *IDVal) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind == yaml.ScalarNode {
		val, err := strconv.Atoi(node.Value)
		if err != nil {
			return fmt.Errorf("invalid integer ID '%s': %w", node.Value, err)
		}
		*id = IDVal{val}
		return nil
	}

	if node.Kind == yaml.SequenceNode {
		var list []int
		for _, child := range node.Content {
			val, err := strconv.Atoi(child.Value)
			if err != nil {
				return fmt.Errorf("invalid integer ID '%s' in list: %w", child.Value, err)
			}
			list = append(list, val)
		}
		*id = list
		return nil
	}

	return fmt.Errorf("unexpected YAML node kind for ID: %d", node.Kind)
}

// MarshalYAML serializes single IDs as integers and multiple IDs as sequences.
func (id IDVal) MarshalYAML() (interface{}, error) {
	if len(id) == 0 {
		return 0, nil
	}
	if len(id) == 1 {
		return id[0], nil
	}
	return []int(id), nil
}

// UnmarshalJSON handles both single integers and arrays of integers.
func (id *IDVal) UnmarshalJSON(data []byte) error {
	var single int
	if err := json.Unmarshal(data, &single); err == nil {
		*id = IDVal{single}
		return nil
	}

	var list []int
	if err := json.Unmarshal(data, &list); err == nil {
		*id = list
		return nil
	}

	return fmt.Errorf("failed to unmarshal ID value from JSON: %s", string(data))
}

// MarshalJSON outputs a single int if length <= 1, else array.
func (id IDVal) MarshalJSON() ([]byte, error) {
	if len(id) == 0 {
		return json.Marshal(0)
	}
	if len(id) == 1 {
		return json.Marshal(id[0])
	}
	return json.Marshal([]int(id))
}

// ID64Val represents a 64-bit integer identifier (e.g. MangaUpdates API v1 series IDs).
type ID64Val []int64

// First returns the first non-zero 64-bit ID, or 0 if none.
func (id ID64Val) First() int64 {
	for _, v := range id {
		if v > 0 {
			return v
		}
	}
	return 0
}

// AllNonZero returns all positive 64-bit IDs.
func (id ID64Val) AllNonZero() []int64 {
	var res []int64
	for _, v := range id {
		if v > 0 {
			res = append(res, v)
		}
	}
	return res
}

// UnmarshalYAML handles both a single int64 and a sequence of int64.
func (id *ID64Val) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind == yaml.ScalarNode {
		val, err := strconv.ParseInt(node.Value, 10, 64)
		if err != nil {
			return fmt.Errorf("invalid int64 ID '%s': %w", node.Value, err)
		}
		*id = ID64Val{val}
		return nil
	}
	if node.Kind == yaml.SequenceNode {
		var list []int64
		for _, child := range node.Content {
			val, err := strconv.ParseInt(child.Value, 10, 64)
			if err != nil {
				return fmt.Errorf("invalid int64 ID '%s' in list: %w", child.Value, err)
			}
			list = append(list, val)
		}
		*id = list
		return nil
	}
	return fmt.Errorf("unexpected YAML node kind for int64 ID: %d", node.Kind)
}

// MarshalYAML serializes single IDs as scalars and multiple IDs as sequences.
func (id ID64Val) MarshalYAML() (interface{}, error) {
	if len(id) == 0 {
		return nil, nil
	}
	if len(id) == 1 {
		return id[0], nil
	}
	return []int64(id), nil
}

// UnmarshalJSON handles both single int64 and arrays of int64.
func (id *ID64Val) UnmarshalJSON(data []byte) error {
	var single int64
	if err := json.Unmarshal(data, &single); err == nil {
		*id = ID64Val{single}
		return nil
	}
	var list []int64
	if err := json.Unmarshal(data, &list); err == nil {
		*id = list
		return nil
	}
	return fmt.Errorf("failed to unmarshal int64 ID value from JSON: %s", string(data))
}

// MarshalJSON outputs a single int64 if length == 1, else array (omits if empty via omitempty).
func (id ID64Val) MarshalJSON() ([]byte, error) {
	if len(id) == 0 {
		return json.Marshal(0)
	}
	if len(id) == 1 {
		return json.Marshal(id[0])
	}
	return json.Marshal([]int64(id))
}

// IDStrVal represents a string identifier (e.g. MangaDex UUID) or list of strings.
type IDStrVal []string

// First returns the first non-empty string ID, or "" if none.
func (id IDStrVal) First() string {
	for _, v := range id {
		if t := strings.TrimSpace(v); t != "" {
			return t
		}
	}
	return ""
}

// AllNonEmpty returns all trimmed non-empty string IDs.
func (id IDStrVal) AllNonEmpty() []string {
	var res []string
	for _, v := range id {
		if t := strings.TrimSpace(v); t != "" {
			res = append(res, t)
		}
	}
	return res
}

// UnmarshalYAML handles both a single string and a list of strings.
func (id *IDStrVal) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind == yaml.ScalarNode {
		val := strings.TrimSpace(node.Value)
		if val == "" {
			*id = nil
			return nil
		}
		*id = IDStrVal{val}
		return nil
	}
	if node.Kind == yaml.SequenceNode {
		var list []string
		for _, child := range node.Content {
			if val := strings.TrimSpace(child.Value); val != "" {
				list = append(list, val)
			}
		}
		*id = list
		return nil
	}
	return fmt.Errorf("unexpected YAML node kind for string ID: %d", node.Kind)
}

// MarshalYAML serializes single string IDs as scalars and lists as sequences.
func (id IDStrVal) MarshalYAML() (interface{}, error) {
	vals := id.AllNonEmpty()
	if len(vals) == 0 {
		return nil, nil
	}
	if len(vals) == 1 {
		return vals[0], nil
	}
	return vals, nil
}

// UnmarshalJSON handles both a single string and an array of strings.
func (id *IDStrVal) UnmarshalJSON(data []byte) error {
	var single string
	if err := json.Unmarshal(data, &single); err == nil {
		if t := strings.TrimSpace(single); t != "" {
			*id = IDStrVal{t}
		}
		return nil
	}
	var list []string
	if err := json.Unmarshal(data, &list); err == nil {
		*id = list
		return nil
	}
	return fmt.Errorf("failed to unmarshal string ID value from JSON: %s", string(data))
}

// MarshalJSON outputs a single string if length == 1, else array.
func (id IDStrVal) MarshalJSON() ([]byte, error) {
	vals := id.AllNonEmpty()
	if len(vals) == 0 {
		return json.Marshal("")
	}
	if len(vals) == 1 {
		return json.Marshal(vals[0])
	}
	return json.Marshal(vals)
}

// FlexID stores an external catalog ID (numeric or UUID string) uniformly as a string.
type FlexID string

// UnmarshalYAML accepts integer or string YAML scalars.
func (f *FlexID) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind != yaml.ScalarNode {
		return fmt.Errorf("unexpected YAML node kind for FlexID: %d", node.Kind)
	}
	*f = FlexID(strings.TrimSpace(node.Value))
	return nil
}

// UnmarshalJSON accepts JSON numbers or strings.
func (f *FlexID) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err == nil {
		*f = FlexID(strings.TrimSpace(s))
		return nil
	}
	var n json.Number
	if err := json.Unmarshal(data, &n); err == nil {
		*f = FlexID(strings.TrimSpace(n.String()))
		return nil
	}
	return fmt.Errorf("failed to unmarshal FlexID from JSON: %s", string(data))
}

// SplitMapping describes a 1:N catalog split range when one catalog splits what another merges.
type SplitMapping struct {
	Provider      string  `json:"provider" yaml:"provider"`
	ID            FlexID  `json:"id" yaml:"id"`
	Volumes       *[2]int `json:"volumes,omitempty" yaml:"volumes,omitempty"`
	Chapters      *[2]int `json:"chapters,omitempty" yaml:"chapters,omitempty"`
	ChapterOffset int     `json:"chapter_offset,omitempty" yaml:"chapter_offset,omitempty"`
}

// VolumeMap maps volume numbers (e.g. "1") to their integer ending chapter numbers (e.g. 7).
type VolumeMap map[string]int

// MarshalYAML serializes VolumeMap with keys sorted numerically (1, 2, 3 ... 10).
func (vm VolumeMap) MarshalYAML() (interface{}, error) {
	if len(vm) == 0 {
		return nil, nil
	}
	type pair struct {
		keyInt int
		keyStr string
		val    int
	}
	var pairs []pair
	for k, v := range vm {
		ki, _ := strconv.Atoi(k)
		pairs = append(pairs, pair{keyInt: ki, keyStr: k, val: v})
	}
	sort.Slice(pairs, func(i, j int) bool {
		if pairs[i].keyInt != pairs[j].keyInt {
			return pairs[i].keyInt < pairs[j].keyInt
		}
		return pairs[i].keyStr < pairs[j].keyStr
	})

	node := &yaml.Node{
		Kind: yaml.MappingNode,
	}
	for _, p := range pairs {
		node.Content = append(node.Content,
			&yaml.Node{Kind: yaml.ScalarNode, Value: p.keyStr},
			&yaml.Node{Kind: yaml.ScalarNode, Value: strconv.Itoa(p.val)},
		)
	}
	return node, nil
}

// Entry represents a single mapping entry between catalogs.
type Entry struct {
	Title           string               `json:"title" yaml:"title"`
	Type            string               `json:"type" yaml:"type"` // manga, manhwa, manhua, novel, oneshot
	MALID           IDVal                `json:"mal_id" yaml:"mal_id"`
	AniListID       IDVal                `json:"anilist_id" yaml:"anilist_id"`
	KitsuID         IDVal                `json:"kitsu_id,omitempty" yaml:"kitsu_id,omitempty"`
	MangaUpdatesID  ID64Val              `json:"mangaupdates_id,omitempty" yaml:"mangaupdates_id,omitempty"`
	MangaDexID      IDStrVal             `json:"mangadex_id,omitempty" yaml:"mangadex_id,omitempty"`
	StartYear       int                  `json:"start_year,omitempty" yaml:"start_year,omitempty"`
	Status          string               `json:"status,omitempty" yaml:"status,omitempty"`
	MergedFrom      map[string][]FlexID  `json:"merged_from,omitempty" yaml:"merged_from,omitempty"`
	Splits          []SplitMapping       `json:"splits,omitempty" yaml:"splits,omitempty"`
	Volumes         VolumeMap            `json:"volumes,omitempty" yaml:"volumes,omitempty"`
	ProviderVolumes map[string]VolumeMap `json:"provider_volumes,omitempty" yaml:"provider_volumes,omitempty"`
	Synonyms        []string             `json:"synonyms,omitempty" yaml:"synonyms,omitempty"`
}

// LeanEntry represents a clean lightweight entry without heavy synonyms.
type LeanEntry struct {
	Title           string               `json:"title"`
	Type            string               `json:"type"`
	MALID           IDVal                `json:"mal_id"`
	AniListID       IDVal                `json:"anilist_id"`
	KitsuID         IDVal                `json:"kitsu_id,omitempty"`
	MangaUpdatesID  ID64Val              `json:"mangaupdates_id,omitempty"`
	MangaDexID      IDStrVal             `json:"mangadex_id,omitempty"`
	StartYear       int                  `json:"start_year,omitempty"`
	Status          string               `json:"status,omitempty"`
	MergedFrom      map[string][]FlexID  `json:"merged_from,omitempty"`
	Splits          []SplitMapping       `json:"splits,omitempty"`
	Volumes         VolumeMap            `json:"volumes,omitempty"`
	ProviderVolumes map[string]VolumeMap `json:"provider_volumes,omitempty"`
}

// ToLean converts an Entry to a LeanEntry.
func (e Entry) ToLean() LeanEntry {
	return LeanEntry{
		Title:           e.Title,
		Type:            e.Type,
		MALID:           e.MALID,
		AniListID:       e.AniListID,
		KitsuID:         e.KitsuID,
		MangaUpdatesID:  e.MangaUpdatesID,
		MangaDexID:      e.MangaDexID,
		StartYear:       e.StartYear,
		Status:          e.Status,
		MergedFrom:      e.MergedFrom,
		Splits:          e.Splits,
		Volumes:         e.Volumes,
		ProviderVolumes: e.ProviderVolumes,
	}
}

// AllowedTypes defines valid content types for the dataset.
var AllowedTypes = map[string]bool{
	"manga":   true,
	"manhwa":  true,
	"manhua":  true,
	"novel":   true,
	"oneshot": true,
}

// AllowedProviders defines valid catalog provider keys.
var AllowedProviders = map[string]bool{
	"mal":          true,
	"anilist":      true,
	"kitsu":        true,
	"mangaupdates": true,
	"mangadex":     true,
}

// AllowedStatuses defines valid normalized publication statuses.
var AllowedStatuses = map[string]bool{
	"releasing":        true,
	"finished":         true,
	"hiatus":           true,
	"cancelled":        true,
	"not_yet_released": true,
}
