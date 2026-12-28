# AGENTS.md — community-mapping

Single source of truth for AI agents working in this repository.
Read this entire file before touching any code or data.

---

## 1. Project Purpose

**community-mapping** is a community-maintained dataset and Go toolchain
for cross-database identity mapping (MyAnimeList, AniList, Kitsu, MangaUpdates,
and MangaDex) and volume-to-chapter boundaries across manga, manhwa, manhua,
and light novels.

---

## 2. Go Style Rules

- Always wrap errors with `%w` (`fmt.Errorf("op: %w", err)`).
- Pass `context.Context` as the first parameter of every function performing I/O.
- Keep interfaces small and define them where they are consumed.
- Use table-driven tests with `t.Run`.
- Use `CGO_ENABLED=0` in production.

---

## 3. Commit Conventions

Format: `<type>(<scope>): <description>`
- Allowed types: `feat`, `fix`, `docs`, `style`, `refactor`, `perf`, `test`, `build`, `ci`, `chore`, `revert`.
- Description: English, imperative, lowercase, no trailing period, <= 72 characters.
- Never commit secrets, tokens, or personal data.

---

## 4. Forbidden Practices

- Emojis are strictly forbidden across all code, HTML, CSS, JavaScript, Go, commits, logs, documentation, and user responses. Use plain text or SVG vector icons only.
- Do not include scrapers or non-public extraction tools in the repository.
- Do not add manual synonym fields in `master/*.yaml` (synonyms are managed via the `data/titles.json.gz` snapshot).
- Do not integrate unofficial reader clients or scrapers (catalog IDs such as `mangadex_id`, `kitsu_id`, and `mangaupdates_id` are allowed as metadata identifiers).

---

## 5. Pre-completion Checklist

- [ ] Code compiles without errors (`go build ./...`).
- [ ] All tests pass (`go test ./...`).
- [ ] Dataset validation passes with zero errors (`go run ./cmd/mapping validate`).
- [ ] Zero emojis in code, commits, and documentation.
- [ ] No secrets or personal data in the commit.
