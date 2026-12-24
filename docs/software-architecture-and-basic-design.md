# Software Architecture Design with Basic Design

**sUML (simply handle IT UML)**

| Item | Value |
|---|---|
| Document | SUML-SAD-001, issue 1.0 |
| Date | 24 Dec 2026 |
| Software baseline | sUML 2.4, commit `b2da612`, tag `v2.4` |
| Author | Prepared for Pack Waris |
| Status | Draft, waiting for Pack's review |
| Related document | [Software Requirement Feasibility Record](software-requirement-feasibility-record.md) (FR, NFR, CON, DEF and RISK numbers) |

Part A describes the architecture: the parts of sUML and how they work together. Part B is the basic design: data, functions, interfaces, limits and error handling of each part. The older design notes in `web/design.html` describe version 1.1; where they differ, this document applies.

- **Part A:** [1 Overview](#1-overview) · [2 Decisions](#2-architecture-decisions) · [3 Static view](#3-static-view) · [4 Dynamic view](#4-dynamic-view) · [5 Security](#5-security-architecture) · [6 Build and release](#6-build-and-release)
- **Part B:** [7 Data](#7-data-design) · [8 Components](#8-component-design) · [9 Interfaces](#9-interface-design) · [10 Limits](#10-limits-and-constants) · [11 Errors](#11-error-handling) · [12 Tests](#12-test-design) · [13 Traceability](#13-traceability) · [14 Open points](#14-open-points)

---

# Part A: Architecture

## 1. Overview

The whole editor is one file, `web/app.html`. It runs in a browser, or inside `sUML.exe`, a small Go program that shows the same page in a Windows window.

![sUML with its user, files, storage and the blocked internet connection](diagrams/01-context.svg)

| Neighbour | Exchange |
|---|---|
| Diagram files | Reads and writes `.suml.json`; reads `.uxf` |
| Pictures | Writes PNG and SVG; places pictures on the canvas |
| Clipboard | Snips, pictures, copied objects |
| Browser storage | Autosaved tabs; settings when running in a browser |
| `sUML.config.json` | Settings when running as the Windows app |
| Internet | No data exchange. On the website, the page is loaded once from the server |

## 2. Architecture decisions

| ID | Decision | Reason | Price |
|---|---|---|---|
| AD-01 | One HTML file, no libraries | Offline, easy to copy and check (CON-01, CON-03) | One large file |
| AD-02 | The same page for website and exe | One code base (CON-02) | The copy must stay identical |
| AD-03 | Draw with SVG and rebuild the whole scene after a change | The screen always matches the data; export reuses the scene | Cost grows with diagram size |
| AD-04 | Selection, handles and markers are on a separate overlay | They can never appear in a picture | Two drawing steps |
| AD-05 | Store only the user's own bends; calculate routes when drawing | Lines adapt when shapes move | Routing time (RISK-01) |
| AD-06 | Undo stores whole snapshots | Simple and reliable | Memory, therefore capped |
| AD-07 | Serve the page from 127.0.0.1 on a fixed port | Browser storage stays the same between starts, and response headers can be set | A second window gets another port and does not show the autosaved tabs |
| AD-08 | Pin the script by its hash | Script hidden in a file cannot run | The hash changes with every edit |

## 3. Static view

![Components of the Windows program and of the editor page](diagrams/02-static-architecture.svg)

**Rules between the components**

1. Data from outside reaches the document only through Validation.
2. The Renderer reads the document. It writes back only one thing: the height of class boxes, which follows from their text.
3. The document stores the user's colours. A theme changes them only while drawing.
4. The page does not need the exe. It checks whether the native calls exist and uses browser storage if not.

| Component | Place | Task |
|---|---|---|
| Loopback server | `desktop/server.go` | Serves the page with security headers; checks settings |
| Window, closing, native calls | `desktop/main.go` | WebView2 window, settings file, safe closing |
| User interface | `app.html`: pointer interaction, keyboard, properties panel, palette, toolbar | Turns input into editing operations |
| Text front ends | `app.html`: Sequence writer, code panel | Build shapes and lines from text |
| Editing operations | `app.html`: selection & editing ops, smart, auto layer | Change the document |
| Document | `app.html`: state | The diagram in the active tab |
| Validation | `app.html`: history & persistence | Checks everything from outside |
| Undo and tabs | `app.html`: history & persistence | Snapshots, tab handling |
| Renderer | `app.html`: shape catalogue, rendering | Draws scene and overlay |
| Line router | `app.html`: geometry | Calculates routes |
| Export and Snip | `app.html`: file import / export, snip | SVG, PNG, clipboard |
| Files | `app.html`: file import / export, .uxf import | Save, open, import |
| Autosave and settings | `app.html`: history & persistence, shortcuts & config | Browser storage, settings |

The names after `app.html:` are the section headings inside the file, for example `/* ===== rendering ===== */`.

## 4. Dynamic view

### 4.1 Start of the Windows app

![Start sequence](diagrams/04-start.svg)

If the WebView2 Runtime is missing, the exe shows a message with the download address and ends. In a browser, the page starts with "run the page" and reads its settings from browser storage.

### 4.2 One edit

![Edit sequence](diagrams/05-edit.svg)

A drag is one undo step. The state before the drag is stored only if something really moved.

### 4.3 Opening a file

![Open sequence](diagrams/06-open.svg)

### 4.4 Closing

![Close sequence](diagrams/07-close.svg)

If the user cancels, or cancels the save dialog, the app stays open.

## 5. Security architecture

| Threat | Protection | Place |
|---|---|---|
| Diagram data leaves the computer | `connect-src 'none'` | Page policy, exe and website |
| Script hidden in a diagram file | Script pinned by SHA-256; no inline event handlers can run | Page policy |
| Markup hidden in text or ids | Text is escaped; unsafe ids are replaced and references follow | `esc`, `safeIds` |
| Extreme or wrong values | Limited or replaced by defaults | `normalize`, `cleanNode`, `cleanEdge`, `normPaths` |
| Another website talks to the local server | Exact host check, so DNS rebinding fails (reply 403) | `pageHandler` |
| Other computers reach the server | Listens on 127.0.0.1 only | `listen` |
| Reading other files through the server | Only `/` is served, everything else is 404 | `pageHandler` |
| Oversized or broken settings | JSON check and 4 MB limit; written to a temporary file, then renamed | `validConfig`, `sumlSaveConfig` |

The exe runs with the rights of the user (`asInvoker`). It is not signed (RISK-04).

## 6. Build and release

![Build and release flow](diagrams/08-build-and-release.svg)

| Package | Content |
|---|---|
| `sUML-vX.Y-windows.zip` | Exe, readme, release notes, manual |
| `sUML-vX.Y-netlify.zip` | The website |
| `sUML-vX.Y-source.zip` | The repository |

Text files must keep LF line ends. Other line ends change the script hash and the app is blocked.

---

# Part B: Basic design

## 7. Data design

### 7.1 Document

![Data model](diagrams/03-data-model.svg)

| Rule | Detail |
|---|---|
| Position and size | Canvas units. The visible grid is 20 units |
| Line end on a shape | Side, or `pt` with `fromAt` / `toAt` = fraction of width and height |
| Loose line end | `from` or `to` is `null` and `p1` or `p2` holds the point |
| Joints | `via`, only bends placed by the user |
| Lifeline | `h` = whole height, `hdr` = text box height, line length = `h − hdr`. `own` lists what the user sized: `w` box width, `b` box height, `l` line length |
| Sequence objects | Marked with `seq`, so building again replaces only them |
| Pictures | Embedded as data URLs, longest side at most 1000 px when added |

### 7.2 File `.suml.json`

JSON with `format`, `app`, `appVersion`, `version` (1), `title`, `savedAt`, `nodes`, `edges`, `ink`, `comments` and `paths`. When opening, only `nodes` and `edges` are required.

`seqSrc` and `seqAt` belong to the document but are **not** written to the file in 2.4 (DEF-01).

### 7.3 Storage

| Name | Place | Content |
|---|---|---|
| `suml.tabs.v1` | Browser storage | All open tabs and which one is active |
| `suml.config.v1` | Browser storage, browser only | Settings |
| `sUML.config.json` | Next to the exe | Settings: interface, shortcut slots, favourites, defaults |
| `%LOCALAPPDATA%\sUML` | Windows profile | WebView2 profile, including browser storage |

## 8. Component design

### 8.1 Renderer

| Function | Task |
|---|---|
| `renderAll` | Redraws scene, overlay and panels |
| `renderScene` | Rebuilds the scene from the document |
| `renderOverlay` | Selection, handles, line-end markers, snap position |
| `nodeSvg`, `edgeSvg` | SVG for one shape or one line |

Order of `renderScene`: set class heights, assign line ends to sides, sort by layer, bundle parallel lines, draw shapes and lines from the lowest layer up (on the same layer, shapes first), junction dots, thick overlaps (option), pen ink. Path lines and comments follow in groups of their own.

### 8.2 Line router

| Function | Task |
|---|---|
| `edgePoints` | Points of one line |
| `orthoRoute` | Shortest path around shapes |
| `bundleZ`, `avoidLines` | Keep parallel lines apart |
| `computeSlots`, `junctionDots` | Shared line ends |

`orthoRoute` builds a sparse grid from shape borders and runs a shortest-path search. Cost = length, plus 24 for each bend, plus 4 for each unit shared with another line, plus 4000 for each crossing when "Avoid crossing lines" is on. Shapes are enlarged by 12 units. The result is stored in `ROUTE_CACHE` with all inputs as its key.

With Smart off, "avoid object" is off and lines take the plain route.

### 8.3 Input

`pointerdown` chooses a mode, `pointermove` updates it, and `endDrag` finishes it.

| Group | Modes |
|---|---|
| Canvas | `pan`, `marquee`, `snip` |
| Shapes and lines | `move`, `resize`, `connect`, `reconnect`, `joint`, `draw` |
| Pen | `ink`, `inkmove` |
| Comments | `carea`, `cmove`, `cresize`, `cink` |

### 8.4 Lifeline sizing

| Handle | Changes | Stops at |
|---|---|---|
| Left, right | Box width, evenly on both sides | 40 units |
| Top | Box height, upward | 20 units, actor 36; at most 1000 |
| Bottom of the box | Box height, downward | Above the first message; 10 units before the line end |
| End of the line | Line length | The last message or activation bar |

`resizeLife` handles dragging and `setLife` handles typed values. `keepEnds` and `applyKeptEnds` put the messages back to their old height.

### 8.5 Snap position

`snapMark` finds the point for the current drag or drawing mode. `snapMarkSvg` draws a cross, a ring and the x and y values on the overlay. It shows only if Snap and Snap position are both on.

### 8.6 Sequence writer

`parseSeq` turns the text into participants, events and a list of errors. `buildSeq` calculates the layout and keeps sizes set by hand, matched by label and kind (box or actor). `applySeq` stores an undo step and replaces the old sequence objects. If there is any error, nothing changes.

### 8.7 Code panel

`docToCode` writes the diagram as text and `applyCode` applies it. Shapes keep their id and lines are matched by their ends, so attach points and joints survive. Errors are listed by line and nothing changes until they are fixed.

### 8.8 Export and Snip

`svgString` draws the scene without selection effects, removes helper elements and returns the SVG. `pngBlob` turns it into a PNG. Pictures saved with Save As have a white background unless the theme is chosen in Settings; a snip uses the colours on screen.

### 8.9 Undo, tabs and autosave

`pushUndo` stores a snapshot, clears redo and marks the tab as changed. `scheduleSave` waits 300 ms and `persistTabs` writes all tabs. The undo history is not stored.

## 9. Interface design

### 9.1 Page and exe

| Call | Direction | Input | Result |
|---|---|---|---|
| `sumlLoadConfig` | Page to exe | none | Settings text, or empty if missing, unreadable or over 4 MB |
| `sumlSaveConfig` | Page to exe | Settings text | Empty if saved, otherwise the error text |
| `sumlCloseAck` | Page to exe | none | Tells the exe that the page is handling the close |
| `sumlQuit` | Page to exe | none | Closes the window |
| `__sumlRequestClose` | Exe to page | none | Page asks about unsaved tabs, then calls `sumlQuit` |

### 9.2 Loopback server

| Request | Reply |
|---|---|
| GET or HEAD `/` with the exact host `127.0.0.1:<port>` | 200, page and security headers |
| Any other host | 403 |
| Any other method | 405 |
| Any other path | 404 |

### 9.3 Files

| Format | Open | Save | Detected by |
|---|---|---|---|
| `.suml.json`, `.json` | yes | yes | JSON with `nodes` and `edges` |
| `.uxf` | yes | no | XML starting with `<diagram>` |
| `.png`, `.svg` | as a picture on the canvas | yes | File type |

## 10. Limits and constants

| Item | Value | Place |
|---|---|---|
| Undo | 200 steps, about 24 MB for each diagram | `trimUndo` |
| Tab warning | When 10 tabs are already open | `openTab` |
| Autosave delay | 300 ms | `scheduleSave` |
| Route cache | Emptied after 3,000 entries | `orthoRoute` |
| Search steps for one route | 200,000 | `orthoRoute` |
| Shape and line layers | −1000 to 1000 | `cleanNode`, `cleanEdge` |
| Pen layers | 0 to 50 | `KL` |
| Text of one shape or line | 20,000 characters | `cleanNode`, `cleanEdge` |
| Sequence text | 200,000 characters | `normalize` |
| Lifeline box height | 10 to 1000 when a file is opened | `cleanNode` |
| Longer side of a PNG | 12,000 px | `pngBlob` |
| Settings | 4 MB | `maxConfigBytes` |
| Local port | 47391, or a free one | `listen` |
| Smallest window | 1100 × 700 | `main` |
| Close without an answer | after 2 s | `main` |

## 11. Error handling

| Situation | Behaviour |
|---|---|
| File is not a diagram | Message; open diagrams stay as they are |
| Wrong values in a file | Replaced by safe values, without a message |
| Unknown items in a `.uxf` file | Skipped and counted in the message |
| Error in sequence or code text | List with line numbers; nothing changes |
| No system save dialog | Saved as a download |
| Clipboard not available | Message, with Save PNG as the alternative |
| Settings cannot be written | Message with the reason |
| Browser storage full | Autosave fails **without a message** (RISK-02) |
| WebView2 missing | Message with the download address |

## 12. Test design

| Level | What | Where |
|---|---|---|
| Server | Allowed requests, headers, policy, settings limits, time limits | `desktop/server_test.go`, run with `go test .` |
| Code check | `go vet`, `govulncheck` | Run before a release |
| Editor | Real mouse input in Edge: sizing, markers, snap, themes, save and open | Scripts outside the repository (RISK-05) |
| Windows app | Start, close, autosaved tabs, sudden stop | Scripts outside the repository |
| Release | Zips compared with the repository, hash compared with the page | Before publishing |

## 13. Traceability

| Requirement | Component | Section |
|---|---|---|
| FR-01, FR-02, FR-07, FR-18 | Renderer | 8.1 |
| FR-03 | Line router | 8.2 |
| FR-04, FR-06 | Editing operations | 8.4 |
| FR-05 | Sequence writer | 8.6 |
| FR-08 | Input, overlay | 8.3, 8.5 |
| FR-09, FR-10, FR-11 | Editing operations, Renderer | 3, 7.1, 8.1 |
| FR-12, FR-13 | Undo, tabs, Files, Autosave | 4.3, 7.2, 7.3, 8.9 |
| FR-14, FR-15 | Export and Snip, Files | 8.8, 9.3 |
| FR-16 | Files | 4.3, 9.3 |
| FR-17 | Code panel | 8.7 |
| FR-19 | Autosave and settings | 7.3, 9.1 |
| NFR-01, NFR-02, NFR-03, NFR-06 | Page policy, Validation, Loopback server | 5, 9.2 |
| NFR-04, NFR-05 | Line router, Undo | 8.2, 10 |
| NFR-07, NFR-08 | Window and closing, Autosave | 4.4, 8.9 |
| NFR-09, NFR-10 | Exe and page | 1, 3 |

## 14. Open points

| Point | See |
|---|---|
| Write the sequence text to the file | DEF-01 |
| Copy a picture to other apps without `fetch()` | DEF-02 |
| Tell the user when autosave fails | RISK-02 |
| Limit the routing time | RISK-01 |
| Put the editor tests into the repository | RISK-05 |

## 15. About the diagrams

All diagrams were drawn with sUML 2.4. In [`diagrams/`](diagrams/), each `.svg` has a `.suml.json` file that opens in sUML. The sequence diagrams also have a `.seq.txt` file: paste it into the Sequence writer to change them.

## 16. Change history

| Issue | Date | Change |
|---|---|---|
| 1.0 | 24 Dec 2026 | First issue, based on sUML 2.4 |
