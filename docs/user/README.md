# User documentation

This is a [Hugo](https://gohugo.io/) site using [Hugo Book](https://github.com/alex-shpak/hugo-book).
The site has left navigation and search, article content, and a page table of contents on the right.
The main page and Getting started section are complete. Other sections contain title-only articles for future work.
Developer documentation stays in the parent `docs/` directory.

## Preview

Install Hugo **extended**, Go, and Git. The site uses Hugo v0.167.0 and Go v1.27.1.
The theme is pinned in `go.mod` with checksums in `go.sum`; the first build needs internet access.
The documentation site needs no Python or npm dependencies.

From the repository root:

```sh
cd docs/user
hugo server --buildDrafts --disableFastRender
```

Open <http://localhost:1313/>. Hugo reloads pages when you save them. Stop the server with Ctrl+C.

## Content and layout

| Path | Purpose |
| --- | --- |
| `content/_index.md` | Main page introduction and the infrastructure buffet meaning. |
| `content/guide/getting-started/` | Installation, quick start, and core concepts. |
| `content/guide/preparing-infrastructure/` | Owner guides and form field reference. |
| `content/guide/using-infrastructure/` | Consumer workflows, filters, and jobs. |
| `content/guide/advanced/` | Validation, module relationships, API access, and permissions. |
| `content/guide/administration/` | Deployment, configuration, and operations. |
| `hugo.yaml` | Theme, navigation, search, table of contents, and asset mounts. |
| `layouts/home.html` | Main page layout, audience introduction, workflow, and guide links. |
| `layouts/_partials/docs/brand.html` | Wordmark and logo. |
| `assets/styles/custom.css` | Typography, sidebar, cards, and responsive styles. |
| `flow_main.png` | Original main page illustration, mounted as a Hugo asset. |
| `static/images/entity-relationships.svg` | Nested entity diagram for the concepts article. |
| `static/fonts/` | Locally served Inter font and its license. |
| `go.mod`, `go.sum` | Pinned theme dependency and checksums. |
| `public/` | Generated static site, ignored by Git. |

Pages use Markdown with YAML front matter between `---` lines.
`title` sets the article title; `weight` sets its sidebar order, lowest first.
Pages under `content/guide/` appear in the sidebar automatically. Each group has a weighted `_index.md`.
Sections collapse in the sidebar and expand when viewing their articles. The root guide index is hidden from the menu.
The `menu.before` entry in `hugo.yaml` adds the main page link.
The home page's lead comes from `content/_index.md`; its other content is in `layouts/home.html`.

To add a page, create a Markdown file in the appropriate section, for example
`content/guide/using-infrastructure/my-page.md`:

```markdown
---
title: My page
weight: 5
---

# My page

## First topic

Write your documentation here.
```

Use Hugo `relref` links between articles so the build catches missing references.
The entity diagram uses an image path relative to the concepts article so it works under a deployment subdirectory.

## Build for publishing

From `docs/user`, replace the example address with your public URL, including any subdirectory:

```sh
hugo --minify --baseURL https://docs.example.com/infrabuf/
```

Upload the **contents** of `public/` to a static host. The host does not need Go or Hugo.
You can also set `baseURL` in `hugo.yaml` once you choose the final address.
This directory does not configure hosting or publish the site.

To update the theme, run `hugo mod get -u github.com/alex-shpak/hugo-book`, then `hugo mod tidy` and rebuild.
Keep the updated `go.mod` and `go.sum` together.
