# Roadmap

Where resb is heading. resb is one Go binary, with no Node setup, that turns a JSON Resume file into a PDF. The goal is to be the easiest way to keep a resume as code: one file in git that builds every version you need.

Nothing here has a date. Want to help? Pick an item, open an issue to say you're on it, and see [CONTRIBUTING.md](CONTRIBUTING.md).

## Next

Small changes that keep releases safe and the CLI pleasant.

- [ ] **Chrome tests in CI.** CI runs `go test -short`, which skips every test that prints a PDF. GitHub's Ubuntu runners have Chrome, so they can run.
- [ ] **Warn when an image or font fails to load.** Today a photo that returns 403 is just missing from the PDF. resb should say `warning: https://... returned 403`.
- [ ] **Plain CLI output.** Drop the `[INFO] 09-12-2026 07:46:55 -` prefix. Print what was written and any warnings.
- [ ] **`make examples`** to regenerate the sample PDFs in `examples/`.
- [ ] **Letter paper size.** A4 is hard-coded. Add `--paper letter` and `meta.paper`.
- [ ] **JSON schema.** Publish one, so editors autocomplete and validate `resume.json` through `"$schema"`.

## Then

Features users notice.

- [ ] **Tailored variants.** Tag entries (`"tags": ["backend"]`) and build one version per job with `--tags backend`.
- [ ] **GitHub Action.** Push `resume.json`, get the PDF as a release asset or on GitHub Pages.
- [ ] **Markdown in text fields.** Bold and links in summaries and highlights, the same in every template. Replaces raw HTML through `evaluate`, which only 2 templates render.
- [ ] **Page limit check.** `--max-pages 1` warns when the resume spills onto another page.
- [ ] **Consistent dates.** An ongoing job reads "Since Oct 2020", "Oct 2020 - Current" or just "Oct 2020" depending on the template, and most print "Oct, 2020". Pick one style.
- [ ] **Remaining JSON Resume sections.** `awards`, `references`, and `projects` dates and keywords. Start with the most used templates.
- [ ] **More languages.** German, Spanish, Portuguese... One locale file and one entry in `mondayLocales` each. Good first issues.
- [ ] **`resb themes`** lists the built-in templates.
- [ ] **Works with AI agents.** A `docs/ai.md` with the schema and a prompt for Claude Code, Codex and others: "turn my old resume into resume.json", "tailor it to this job ad", "translate it". The agent writes the data and resb renders it, with no AI built into resb.

## Later

- [ ] **Content in several languages.** `"summary": {"en": "...", "fr": "..."}`, picked by `-l`. One file for every language.
- [ ] **Theme gallery.** Preview images in the README instead of PDF links.
- [ ] **Colors and fonts from data.** `"meta": {"accent": "#1f6feb", "font": "Inter"}` through CSS variables, so most people don't need a custom template.
- [ ] **PDF metadata.** Title and author from `basics`.
- [ ] **Faster rebuilds.** Keep one Chrome running instead of starting one per PDF (about 1.5s each).
- [ ] **Offline builds.** Bundle the fonts and icons that templates load from CDNs.
- [ ] **Live preview.** An HTML preview that reloads on save, next to `-w`.
- [ ] **MCP server.** `resb mcp` with `render_pdf`, `list_templates` and `validate` tools, for chat apps that have no shell, like Claude Desktop. A thin layer over the schema and `resb themes`.
- [ ] **Template coverage test.** Render every template with every section filled in, so a missing or empty section fails the tests.

## Ideas

Worth doing, not planned yet.

- LinkedIn import: `resb import linkedin export.zip` writes `resume.json`.
- `resb check` for ATS pitfalls: missing email, long bullets, inconsistent dates.
- Public web build with `--redact` to hide phone and email.
- YAML input.
- Cover letter template reusing `basics`.
- Prebuilt binaries and Homebrew.
- Hosted API hardening: authentication, rate limits, blocking requests to internal addresses. Until then, don't expose `resb server` publicly.
