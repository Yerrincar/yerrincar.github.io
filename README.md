# Atrium

My personal website. A minimal black, antique-gold, and crimson writing archive.

## Build and preview

Requires Go 1.25 or newer. From the repository root:

```sh
go run ./cmd/atrium
python3 -m http.server 4173 --directory dist
```

Open `http://localhost:4173`. Deploy the contents of `dist/` to a static host.
The generator writes the archive at `/` and `/archive/`, and articles at
`/blog/<slug>/`. The shared page template and styles live in
`ui/web/templates/home.html.tmpl`.

## GitHub Pages deployment

The workflow in `.github/workflows/deploy.yml`, **Build and deploy Atrium**,
generates the site and publishes `dist/` to GitHub Pages. It runs automatically
on pushes to `main`, or manually from **Actions → Build and deploy Atrium → Run
workflow** once the workflow file is pushed to `main`.

Set **Settings → Pages → Build and deployment → Source** to **GitHub Actions**.
Only source files need to be committed; the workflow generates the site output.

## Typography and layout

The Writings archive and article pages share an 800px content column, aligned
headings, and a consistent spacing scale. Body text starts at 18px; article text
uses 20px.

The wordmark uses [Jupiter W00 Alternates](https://www.onlinewebfonts.com/download/9adc0c2b40f0919dc82339b7e10f656d),
loaded from OnlineWebFonts with `font-display: swap` and a serif fallback. This
font is a decorative alternate glyph set, not a complete reading alphabet, so
headings and body text use the same Palatino/Georgia serif stack instead. The
footer includes the provider's requested Web Fonts attribution. Font loading
requires access to `db.onlinewebfonts.com`.

## Writing

Add Markdown files under `posts/`, named `YYYY-MM-DD-slug.md`, with YAML front
matter containing a `title` and optional `description`. For example:

```md
---
title: "example"
description: "example"
---

example
```

Posts appear newest first. Markdown is rendered with Goldmark; embedded raw HTML
is disabled. Files in `drafts/` are not published. Run the generator again after
editing content or styles. Before publishing after a deletion or slug rename,
clear the generated `dist/` directory so old article pages are not retained.
