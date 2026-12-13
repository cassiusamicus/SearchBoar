# SearchBoar

A combined local and network file search tool for Linux, written in Go with
[Fyne](https://fyne.io). This merges two earlier Python/GTK3 tools —
**SearchBoar** (local file search: regex filename/content search, PDF/DOCX
extraction, favorites, stored searches) and **LanSearch** (network file
search: local drives, SMB shares, NFS exports) — into a single binary.

The original Python scripts (`searchboar.py`, `searchboar-cross-distro.py`,
`searchboarlan.py`) are kept in this repo for reference during the
transition and are superseded by the Go rewrite below.

## Build

```sh
go build -o searchboar ./cmd/searchboar
```

Requires a C toolchain (Fyne's desktop backend links GLFW/OpenGL/X11 via
cgo) and the usual Linux GUI dev libraries (X11, GL, Wayland, xkbcommon) —
the same runtime dependencies any native Linux GUI app has.

## Run

```sh
./searchboar
```

Or run a single search from the terminal without opening the GUI:

```sh
./searchboar -cli -dir . -file-pattern '\.go$' -content 'func New'
```

## Download

Pre-built Linux binaries (amd64, arm64, armv7) are published automatically
as [nightly releases](../../releases/tag/nightly) from the main branch.

## Features

Local and network search share one regex-based engine and one set of
result tabs — there's no separate "network search mode" with its own
glob patterns, the way the original two apps worked.

- **Start tab**: the app's one search page, laid out in two columns with a
  draggable divider between them, each section (Search Command/Search
  Locations/Result Preview) given a shaded, bordered box so they read as
  distinct at a glance. The left column (Search Command + Search Locations)
  scrolls vertically on its own, and so does the Workspace Builder tab's
  right-hand sidebar (Search In/Network Settings/Search button) -- so on a
  short display (a netbook, a laptop window that isn't maximized) the
  window can shrink well below either column's natural height and every
  control stays reachable by scrolling instead of being pushed off-screen.
  Left: a Search Command card with everything a
  search needs -- Containing/File Names regex fields (each with a
  graphical Expr. Wizard; Containing has no separate enable checkbox --
  leave it blank to search filenames only), whose Pattern Type list covers
  the common cases in plain language, no regex required to use them: "All
  of these words (AND)" and "Any of these words (OR)" take a comma-
  separated word list, and "These words near each other" takes two words
  plus a max-words-apart distance -- "Custom regex" is still there for
  anyone who wants to hand-write a pattern, and every option's generated
  regex is shown (and live-tested against sample text) so it's never a
  black box. A File Types field
  (a read-only summary, e.g. "MD, TXT" or "All types") with its own Type
  Wizard popup of file-type checkboxes rather than seven checkboxes
  permanently taking up their own row, plus a plain "Other extensions"
  field in that same popup for anything not in the checkbox list -- a
  comma- or |-separated list like "xls, doc, odt" (leading dot optional),
  no regex needed -- Exclude hidden files/Exclude ~
  backup files checkboxes (both
  unchecked by default -- hidden and Unix/Emacs-style `~` backup files are
  included unless you opt into excluding them), Search Now, a Saved
  Searches quick-select, and Clear History, then Options/Context Lines/
  File Size Filter/Exclude Patterns/Search Help tucked behind a
  collapsed-by-default "Advanced Options" disclosure -- then a Search
  Locations card with two sections, Included Paths (with the name of
  whichever saved workspace is currently loaded, if any, shown at the
  right of that same line) and Excluded Paths (every checked local root --
  shown with the same friendly drive names the Workspace Builder tree
  itself uses, not raw mount paths -- and checked SMB/NFS share, versus
  every subfolder explicitly unchecked underneath an otherwise-included
  root), plus a link to Workspace Builder for anything more elaborate and
  a Saved Workspaces quick-select. Right:
  your most recent search hits as full cards with
  Prev/Next, the same live view Detailed Results shows just laid out
  compactly, with its own sort dropdown (Number of Hits/Name/Location/
  Modified/Size) and jump-to-first/jump-to-last buttons alongside the nav
  buttons -- persisted across restarts. Each card here shows fewer context
  lines around a match than Detailed Results does, centered on the match
  itself -- enough for a quick glance, not a second full-detail view. A
  "Show first result only" checkbox next to the result count caps every
  card to just its first hit instead of one block per match, for files
  with many hits each -- Detailed Results keeps its own separate view, so
  this never affects what it shows.
- **Workspace Builder tab**: a workspace bar across the top (name +
  Load/Save Current as.../Delete -- prominent since switching or saving a
  workspace is one of the more common things to do here, not one more
  card buried in a sidebar column), then three columns -- **Selected**, a
  live flat list of every path currently checked, local and network alike,
  with a remove button on each row so you don't have to go hunting back
  through either tree to uncheck something; **Local**, a tree of local
  drives (labeled Internal/Removable/SD Card) and their subfolders, each
  with a checkbox -- checking a drive cascades to its expanded subfolders,
  but any subfolder can be individually re-checked/unchecked; and
  **Network**, discovered SMB shares and NFS exports. Scanning still needs
  an explicit "Scan for Shares" click, and mounting still needs explicitly
  checking a discovered share, so the SMB shares/NFS exports checkboxes
  (which just mean "look for these kinds of shares if I do scan") are
  checked by default -- an indeterminate progress bar and disabled button
  make clear a scan is actually working during a scan that can take up to
  two minutes, and if `nmap` isn't installed the scan still works (a slower
  TCP-connect fallback probe), with the status line saying so rather than
  an ambiguous "found nothing." Discovered SMB shares are themselves
  expandable trees -- browsing into one lists its real subfolders live, via
  `smbclient`'s unmounted, no-privilege "ls" command, so a specific
  subfolder of a share can be selected instead of only the whole share; NFS
  exports stay a single checkable line, since there's no equivalent
  unprivileged way to browse inside one. The Range field is pre-filled from
  whichever network your last successful scan actually found something on,
  falling back to an auto-detected local subnet if you've never scanned
  successfully -- detection prefers a real LAN-facing interface with a
  private (RFC 1918) address and an actual range to scan, skipping VPN/
  virtual interfaces (Tailscale, WireGuard, Docker bridges, etc.) that
  would otherwise produce a useless default (a VPN's own address is often a
  single host with no range at all). Only the shares/subfolders you
  actually check get mounted when you search -- there's no "mount
  everything discovered" fallback,
  since blindly mounting every share on every LAN host means a wall of
  privilege-escalation prompts. All shares selected for one search are
  mounted in a single elevated batch (one `pkexec`/`sudo` prompt per
  search, not one per share), and the SMB username/password fields are
  reused for every mount for the rest of the session (never written to
  disk). Local search has no on/off toggle of its own -- the tree already
  means "nothing checked" as "search everything," so a separate checkbox
  saying the same thing added nothing -- and there's no Search button here
  either; Start tab's Search Now is the only place a search actually
  launches from.
- **Workspaces**: save the current Workspace Builder selection (checked
  drives/folders, excluded subfolders, Local/SMB/NFS scope, and any
  checked SMB/NFS shares) under a name, then Load or Delete it later from
  the Workspace Builder tab's own workspace bar. A matching quick-select
  dropdown on the Start tab applies a saved workspace in one click without
  a trip to the full tab.
- **Detailed Results tab**: a compact list on the left for quick navigation
  (filename plus path/date/size on the same line, truncated rather than
  wrapped so one long path can't force the whole window wider), and every
  result as a full card (filename, every content match highlighted and
  wrapped -- path/date/size live on the list row, not repeated here)
  stacked in one scrolling column on the right, sortable by Number of
  Hits/Name/Location/Modified/
  Size (Number of Hits, most first, is the default). Clicking a name in
  the list, or the nav buttons in the header (above the list, since they
  page through every result found, not matches within one file), scrolls
  the matching card into view and highlights it. The header has two
  button pairs, tape-recorder style: the outer Rewind/Fast-Forward icons
  jump file-to-file, and the inner Back/Forward icons step through
  individual term instances one at a time (crossing into the next/
  previous file once the current one's are exhausted) -- each pairing has
  a hover tooltip. Up/down arrow buttons next to those jump straight to
  the first/last result, for a long result list where even fast-forwarding
  file-by-file is too slow to reach either end. The current file gets a bordered frame around the
  whole card; the specific term instance you've stepped to also gets its
  own bordered/tinted frame around just that match, so which one you're
  looking at stays obvious even with several files' worth of matches
  visible on screen at once. Every matched term itself is marked with an
  opaque background (not just colored text), for contrast regardless of
  accent color. Open/Actions buttons on each card cover the usual open/
  open-with/show-in-file-manager/copy-path/favorite/delete actions. A
  Stop button on the tab itself cancels a search mid-run -- there's also
  a Stop button right next to the progress bar at the bottom of the
  window, visible no matter which tab is open, so cancelling a slow
  search never means hunting for the
  right tab first. Recent results restored on startup (Start tab's Quick
  Results, and this tab) keep their real match content, not just
  path/size/date.
- **Favorite Results tab**: categorized favorites with add/rename/move/
  delete categories and reordering.
- **Favorite Searches tab**: save/load/delete named filename/content
  patterns. A matching "Saved Searches" quick-select dropdown on the Start
  tab loads one directly without a trip to the full tab.
- **Common Search Terms tab**: a short, user-curated list of content terms
  you search for often. Adding one runs a search for it right away (over
  the current Workspace Builder selection) and saves the matches to the cache
  database; a refresh button on each term reindexes it later, e.g. after
  files change. Nothing is indexed proactively — this is not a background
  filesystem indexer, only an on-demand shortcut for terms you've told it
  matter to you. A normal search from the Start tab whose content pattern
  exactly matches an indexed term shows that cached index
  immediately — before ripgrep or anything else runs — then swaps in the
  live results the moment the real search finds its own first match, so a
  term you search often shows something instantly instead of waiting out
  a full re-scan every time.
- PDF and DOCX content extraction are built in (no external dependency
  required); `ripgrep` and `pdftotext` are optional speed/quality boosts,
  auto-detected with a per-distro install-command dialog if missing.
  ripgrep can't see inside PDF/DOCX (it treats them as binary), so a
  content search always follows a ripgrep run with a second, targeted pass
  over just the PDF/DOCX files under the same search locations — no need
  to restrict the file pattern to `.pdf`/`.docx` to have them searched.
- A Nord-palette theme with a dark/light toggle (the sun/moon icon on the
  toolbar) and a user-configurable accent color (Settings dialog's
  Appearance tab, by hex code or a color picker) used for highlights,
  selection, and the toolbar background — readable in both modes: the
  foreground color used against the accent is chosen for contrast against
  whatever accent is picked, not assumed to always be light or dark.

Configuration (recent searches, window geometry, favorites, stored
searches) is stored at `~/.config/searchboar/config.ini`, compatible with
the original Python app's config file.

## Search result caching

A small SQLite database at `~/.config/searchboar/cache.db` caches the text
extracted from files you've searched (a plain read for text files, real
extraction for PDF/DOCX), keyed by path/modification time/size, so a repeat
search over an unchanged file skips re-extracting it. A cache entry is only
served back for a file whose mtime and size still match what was cached, so
a changed file is always re-read rather than served stale. Nothing is
cached until a file is actually searched — the cache only ever grows from
searches you've run (including via the Common Search Terms tab), never a
background index.

This cache has no effect on the plain-text files ripgrep handles directly
(ripgrep reads those itself and is already fast) — its benefit shows up
for the PDF/DOCX supplement pass, systems without ripgrep installed, and
repeat searches over slow storage like a network share. The
Settings dialog (the toolbar's gear icon) shows the cache's current size
and has a "Clear search cache" button, alongside custom "open with"
program associations. Every toolbar icon has a hover tooltip; a plain-text
`config.ini` is still there and directly editable if you want it, but the
Settings dialog is the normal way to change anything now.

## Network search and privileges

SMB/NFS mounting requires root. Rather than running the whole GUI as root
(what the original LanSearch did), only the `mount`/`umount` calls are
elevated via `pkexec` (falling back to `sudo`) — the rest of the app
always runs as your normal user. All mounts for a given search are
batched into one elevated shell script, so selecting several shares still
means only one authentication prompt, not one per share.

## Tests

```sh
go test ./...
```

## License

GNU General Public License v3.0 — see [LICENSE](LICENSE) for the full text.
