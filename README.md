# community-mapping

Community-maintained cross-database identity and volume mapping dataset for manga, manhwa, manhua, and light novels across **MyAnimeList (MAL)**, **AniList (AL)**, **Kitsu**, **MangaUpdates**, and **MangaDex**.

This repository maps external catalog IDs and integer volume-to-chapter boundaries so media managers, scrobblers, and reader applications (such as Dango, Kavita, Komga, Mihon, Suwayomi, and AniSync) can match works across catalogs without ambiguity.

---

## Available Distributions

Pre-compiled distributions are automatically published on every release:

| Distribution | Format | Description |
|---|---|---|
| `mapping.db` | SQLite | Complete database with indexed tables for entries, volumes, and search titles |
| `mapping.lean.json` | JSON | Minimal JSON dataset (IDs and volume boundaries, no title index overhead) |
| `mapping.lean.min.json` | JSON | Minified version of `mapping.lean.json` |
| `manifest.json` | JSON | Schema version and entry counts by type and provider |
| `community-mapping-<tag>.tar.gz` / `.zip` | Archive | Full bundle containing all 42 generated SQLite databases, JSONs, lookup indexes, and SQL dumps |
| `checksums.sha256` | Text | SHA-256 checksums for verifying all release assets |

Distributions can be downloaded directly from the [latest Release](https://github.com/dango-service/community-mapping/releases/latest).

---

## Repository Structure

```text
community-mapping/
|-- master/                    Master YAML dataset (alphabetically ordered)
|   |-- manga.yaml             Japanese manga
|   |-- manhwa.yaml            Korean manhwa and webtoons
|   |-- manhua.yaml            Chinese and Taiwanese manhua
|   |-- novel.yaml             Light novels and web novels
|   `-- overrides.yaml         Manual overrides
|-- data/
|   `-- titles.json.gz         Snapshot of verified alternative titles
|-- pkg/mapping/               Dataset compilation, validation, and normalization
|-- cmd/mapping/               Go CLI entrypoint (build, validate, clean)
`-- schema/                    JSON Schema and content type definitions
```

---

## Data Model

Entries in `master/*.yaml` maintain a minimal, human-auditable structure:

```yaml
- title: Solo Leveling
  type: manhwa # manga | manhwa | manhua | novel | oneshot
  mal_id: 121496
  anilist_id: 105398
  kitsu_id: 54114
  mangaupdates_id: 15180124327
  mangadex_id: 32d76d19-8a05-4db0-9fc2-e0b0648fe9d0
  volumes:
    1: 12      # Volume 1 ends at chapter 12
    2: 26      # Volume 2 ends at chapter 26
    3: 44      # Volume 3 ends at chapter 44
```

### Fields
- `title`: Canonical romanized or English title of the work.
- `type`: Content format (`manga`, `manhwa`, `manhua`, `novel`, `oneshot`).
- `mal_id`: Numeric MyAnimeList ID (or list of IDs if catalog split; `0` if unindexed).
- `anilist_id`: Numeric AniList ID (or list of IDs; `0` if unindexed).
- `kitsu_id`: Optional numeric Kitsu ID.
- `mangaupdates_id`: Optional numeric MangaUpdates series ID.
- `mangadex_id`: Optional MangaDex UUID string.
- `volumes`: Optional key-value map specifying the ending chapter of each physical volume.

> Official alternative names (Romaji, English, and Native titles) are automatically injected from the verified metadata snapshot during distribution builds, keeping the master YAML files concise and free of redundant text.

---

## Local Tooling

The dataset compiler is written in Go:

### Build Distributions
```bash
go run ./cmd/mapping build
```
Compiles `master/*.yaml` into SQLite databases, partitioned subsets, and lookup indexes in `generated/`.

### Validate Integrity
```bash
go run ./cmd/mapping validate
```
Checks for ID uniqueness, required fields, strictly sequential volume ranges, and data consistency.

### Format and Lint
```bash
go run ./cmd/mapping clean
go run ./cmd/mapping clean --apply
```

---

## Contributing

Pull requests adding missing mappings or correcting volume boundaries are welcome.

1. Fork the repository.
2. Edit the relevant file in `master/` (`manga.yaml`, `manhwa.yaml`, `manhua.yaml`, or `novel.yaml`).
3. Ensure entries remain sorted alphabetically by `title`.
4. Run validation before committing:
   ```bash
   go run ./cmd/mapping build
   go run ./cmd/mapping validate
   ```
5. Submit your Pull Request. CI will verify the dataset automatically.

---

## License

This project is licensed under the [MIT License](LICENSE).
