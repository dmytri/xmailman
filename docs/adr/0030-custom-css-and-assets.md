# Custom CSS and assets

Operators can theme a self-hosted xMailman without rebuilding the binary or
putting a rewriting reverse proxy in front of it.

**Decision — a configured local stylesheet is served at `/custom.css` and
linked into the SPA shell.** `web.custom_css` names an optional CSS file. When
set, the Go server:

- validates at startup that it is a readable regular file;
- serves it at `/custom.css` (`text/css; charset=utf-8`, `Cache-Control:
  no-cache`, read per request so edits need no restart);
- injects `<link rel="stylesheet" href="/custom.css">` immediately before
  `</head>` on every SPA HTML response, after the embedded stylesheet.

**Decision — an optional local assets directory is served under `/custom/`.**
`web.custom_assets_dir` names a read-only directory for fonts/images
referenced by the custom stylesheet. It is served at `/custom/<path>` with
`Cache-Control: no-cache`; directory paths are never served or listed, and
only GET/HEAD are allowed. The path is validated at startup.

Known root-level brand files in `web.custom_assets_dir` — `favicon.ico`,
`favicon-16.png`, `favicon-32.png`, `apple-touch-icon.png`, `icon-192.png`,
`icon-512.png`, `og-image.png`, and `site.webmanifest` — override the embedded
files at their existing URLs, so a site can replace its favicon/app icons,
link-preview image, and manifest without rebuilding the SPA. Missing files
fall back to the embedded build. `web.theme_color` (`#RRGGBB`, optional)
overrides the browser `theme-color` metadata; empty keeps the built-in navy.

Per-list link-preview cards can be supplied as
`web.custom_assets_dir/lists/<list>@<domain>.png`; list pages then use that
image for `og:image`/`twitter:image` instead of the global `/og-image.png`.
List page titles/descriptions are derived from the list's description and
type.

Both settings are disabled by default and remain operator-owned files, so they
fit container volume mounts, backups, and the single-binary deployment model.
No JavaScript injection, database-stored CSS, or admin-editable theme endpoint
is added.

**Considered Options**:
- **Reverse-proxy HTML/CSS injection** — rejected: brittle against SvelteKit
  markup and hashed assets, and requires every operator to maintain proxy
  rules.
- **Admin-editable CSS stored in the database** — rejected: adds XSS/audit
  complexity to the web admin surface and breaks the file-oriented config
  model.
- **Overriding hashed `_app/immutable` assets** — rejected: fragile across
  upgrades; custom files stay at stable `/custom.css` and `/custom/…` URLs.
- **Custom JavaScript/templates** — rejected: not needed for theming and
  expands the security surface.
