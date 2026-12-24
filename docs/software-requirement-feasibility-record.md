# Software Requirement Feasibility Record

**sUML (simply handle IT UML)**

| Item | Value |
|---|---|
| Document | SUML-SRFR-001, issue 1.0 |
| Date | 24 Dec 2026 |
| Software baseline | sUML 2.4, commit `b2da612`, tag `v2.4` |
| Author | Prepared for Pack Waris |
| Status | Draft, waiting for Pack's review |
| Related document | [Software Architecture Design with Basic Design](software-architecture-and-basic-design.md) |

## 1. Result in short

The requirements of sUML are feasible with the chosen technology: one offline HTML file, shown in a browser or in a small Windows program.

| Verdict | Count | Requirements |
|---|---|---|
| Feasible | 19 | all others in sections 4 and 5 |
| Feasible with limits | 8 | FR-03, FR-13, FR-14, FR-16, FR-17, NFR-04, NFR-05, NFR-09 |
| Feasible, but 2.4 has a defect | 2 | FR-05, FR-15 |
| Not feasible within the product rules | 3 | see section 6 |

Two defects were found while writing this record. Both can be fixed without changing the architecture (section 7).

## 2. How to read this record

This record was written after the software existed. The requirements were collected from the release notes, the manual and the 2.4 source code, so for most of them feasibility is shown by a working implementation and not by a forecast.

**Verdicts**

| Verdict | Meaning |
|---|---|
| Feasible | Works in 2.4 with no important limit |
| Feasible with limits | Works, but only up to a stated limit |
| Defect | The approach is feasible, but 2.4 does not fully meet the requirement |
| Not feasible | Conflicts with a product rule or with the platform |

**Evidence**

| Code | Meaning |
|---|---|
| T | Tested on the 2.4 build between 22 and 24 Dec 2026 |
| C | Confirmed by reading the 2.4 code, not tested again for this record |

## 3. Constraints

| ID | Constraint | Effect |
|---|---|---|
| CON-01 | Fully offline: no network calls, no CDN | Everything is inside one HTML file; the page policy blocks connections |
| CON-02 | One code base for website and Windows app | `desktop/web_index.html` is an identical copy of `web/app.html` |
| CON-03 | No framework and no build step for the editor | Plain JavaScript; the file can be read and checked directly |
| CON-04 | Opened and imported files are untrusted | Every field is checked before use |
| CON-05 | The Windows app runs as a normal user | No installer and no admin rights; settings are stored next to the exe |

## 4. Functional requirements

| ID | Requirement: sUML shall… | Since | Verdict | Basis and limits | Evidence |
|---|---|---|---|---|---|
| FR-01 | offer shapes for general, flowchart, architecture, use case, dataflow, activity, class, sequence and swimlane diagrams | 1.0, sequence 2.2 | Feasible | 30 shape types drawn as SVG | T: used for the diagrams in `docs/diagrams`; not every shape |
| FR-02 | connect shapes with UML line styles, straight or at right angles, with bends the user can place | 1.0 | Feasible | 10 line styles, 6 end shapes, joints, free lines | T: main styles |
| FR-03 | route right-angle lines around shapes automatically | 1.0, 1.5, 2.0 | With limits | Shortest-path search on a sparse grid, with a cache. Slow on large, tangled diagrams (section 5.1) | T |
| FR-04 | keep line ends in place when a shape is resized | 2.2 | Feasible | Ends are stored as a fraction of the shape's size and recalculated | T: lifelines |
| FR-05 | build a sequence diagram from text that can be edited and built again | 2.2 | **Defect** | Building works. The text is lost when a saved file is opened again (DEF-01) | T |
| FR-06 | size the text box and the line of a lifeline separately | 2.4 | Feasible | The box stops above the first message, the line at the last one | T |
| FR-07 | show whether a line end is connected or loose | 2.4 | Feasible | Shown on hover and selection only, never in a picture | T |
| FR-08 | snap to a grid, show guides, and show the snap position (ON/OFF) | 1.0, 2.1, 2.4 | Feasible | Grid steps of 5, 10 or 20 units | T: snap position; C: guides |
| FR-09 | align, distribute, order and tidy shapes and lines | 1.0 to 2.1 | Feasible | Works on the selection | C |
| FR-10 | group objects and place them on layers from −1000 to 1000 | 1.3, 2.2 | Feasible | Pen ink has its own layers, 0 to 50 | C |
| FR-11 | add marks, flow numbers, pen strokes, comments and path lines | 1.0, 1.2 | Feasible | Stored in the same document | C |
| FR-12 | work on several diagrams in tabs, with undo and redo | 1.0 | Feasible | Up to 200 undo steps and about 24 MB for each diagram; a warning from the 11th tab | T: tabs and undo |
| FR-13 | save, open and autosave diagrams | 1.0 | With limits | Needs the system file dialog, otherwise it falls back to a download. Autosave is limited by browser storage (RISK-02) | T |
| FR-14 | copy an area of the canvas to the clipboard and save SVG or PNG | 1.0, 1.4 | With limits | Clipboard access depends on the browser; a Save button is offered instead. The longer side of a PNG is limited to 12,000 px | T: SVG and snip; C: PNG limit |
| FR-15 | place pictures on the canvas and copy them to other apps | 1.5 | **Defect** | Placing works. Copying a single picture to another app is blocked by sUML's own policy (DEF-02) | T: copying; C: placing |
| FR-16 | import .uxf diagrams | 2.1 | With limits | One way only. Unknown items are skipped and counted for the user | C |
| FR-17 | show and edit the diagram as text (Code panel) | 1.1 | With limits | Covers shapes and connected lines. Comments, ink and path lines are not part of the text | C |
| FR-18 | offer colour themes, including a pure white canvas | 1.0, 2.3 | Feasible | Six themes; the user's own colours stay in the file | T |
| FR-19 | remember settings, favourites and shortcut slots | 1.0 | Feasible | `sUML.config.json` next to the exe, or browser storage | T: settings |

## 5. Quality requirements

| ID | Requirement: sUML shall… | Verdict | Basis and limits | Evidence |
|---|---|---|---|---|
| NFR-01 | never send diagram data over a network | Feasible | `connect-src 'none'` in the exe and on the website | T: a connection attempt was blocked |
| NFR-02 | run only its own script | Feasible | The script is pinned by its SHA-256 hash. The hash must be updated after every change to `app.html` | T: `go test`, and hash check of the zips |
| NFR-03 | open damaged or crafted files safely | Feasible | Every field is checked, ids are replaced if unsafe, and text is escaped | C; crafted files were tested for 2.2 |
| NFR-04 | react smoothly up to a few hundred shapes | With limits | See 5.1 | T |
| NFR-05 | keep memory use bounded | With limits | Undo and the route cache are capped. Diagram size and number of tabs are not, only a warning is shown | C |
| NFR-06 | keep the local page server unreachable for others | Feasible | Listens on 127.0.0.1 only, answers GET and HEAD for `/`, checks the host name, has time limits | T: `go test` |
| NFR-07 | close completely | Feasible | Server stopped, WebView2 released, process ended | T: no process left after closing |
| NFR-08 | keep work after closing or a sudden stop | Feasible | Autosave 300 ms after a change; see RISK-02 for its limit | T |
| NFR-09 | run on Windows as a single exe | With limits | About 8 MB. Needs the Microsoft WebView2 Runtime. The exe is not signed (RISK-04) | T: Windows 11 only |
| NFR-10 | run without the exe in a browser | Feasible | Edge was tested. Other browsers may lack the file dialog and use downloads | T: Edge; C: others |

### 5.1 Measured drawing speed

Time for one full redraw of the scene in sUML 2.4. Measured on 24 Dec 2026 in headless Edge on an Intel Core i7-14700 with 32 GB memory. Slower computers will need longer.

**Tidy diagram** (lines between neighbours only)

| Shapes / lines | Smart off | Smart on |
|---|---|---|
| 100 / 150 | 16 ms | 14 ms |
| 500 / 700 | 102 ms | 108 ms |

**Tangled diagram** (repeated lines and long lines across the page, the worst case tried)

| Shapes / lines | Smart off | Smart on, first time | Smart on, routes cached |
|---|---|---|---|
| 50 / 60 | 9 ms | 69 ms | 31 ms |
| 100 / 120 | 15 ms | 82 ms | 53 ms |
| 200 / 240 | 23 ms | 1.0 s | 75 ms |
| 500 / 600 | 70 ms | 6.8 s | 263 ms |

The tidy figures are the middle of two or three runs. The tangled figures are single runs, so read them as rough values.

**Conclusion:** drawing itself is fast enough. Automatic routing is the limit: with Smart on, a tangled diagram of about 200 shapes can pause for a second whenever the routes are calculated from scratch. Switching Smart off avoids this.

## 6. Not feasible within the product rules

| Topic | Why | What would have to change |
|---|---|---|
| Working together live, accounts, cloud storage | Conflicts with CON-01 | The offline rule |
| Checking a model against the UML standard | sUML stores drawings, not a UML model | A different data model |
| Windows app without WebView2 | The window is WebView2 | Another window technology, or a bundled browser and a much larger exe |

A macOS or Linux desktop app is possible in principle but not planned. The browser version is the way to use sUML there.

## 7. Open defects

| ID | Defect in 2.4 | Effect for the user | Cause | Way to fix it |
|---|---|---|---|---|
| DEF-01 | The sequence text is missing from saved `.suml.json` files | After saving, closing and opening the file, the shapes are there but the Sequence writer shows the example text. The manual says the text is saved with the diagram | `docJson()` does not write `seqSrc` and `seqAt`. Autosave does keep them, which hides the problem until the file is opened again | Write both fields; `normalize()` already reads them |
| DEF-02 | Copying one picture does not reach other apps | Ctrl+C on a picture, then paste in another app, does not give the picture | `onCopyEvent()` uses `fetch()` on the embedded picture, which `connect-src 'none'` blocks | Convert the embedded data without `fetch()`; keep the policy as it is |

Both were reproduced on 24 Dec 2026. Files saved by 2.2 to 2.4 have already lost their sequence text; a fix helps only files saved after it.

## 8. Risks

| ID | Risk | Effect | Handling today | Proposal |
|---|---|---|---|---|
| RISK-01 | Routing time on large, tangled diagrams | Pauses of seconds | Cache; Smart can be switched off | Set a time limit for one redraw |
| RISK-02 | Browser storage is full, for example with many pictures | Autosave stops **without a message** | Saving to a file still works | Tell the user when autosave fails |
| RISK-03 | The script hash is not updated after a change | The website shows a blocked app | `update-csp.ps1`, zip check before a release | Check the hash in `go test` |
| RISK-04 | The exe is not signed | Windows may warn when it is downloaded | None | Decide whether a signing certificate is worth its cost |
| RISK-05 | No automatic editor tests in the repository | A change can break the editor unnoticed | `go test` covers the local server and settings limits; the editor is checked with scripts kept outside the repository | Add the browser checks to the repository |
| RISK-06 | One file of about 5,500 lines | Changes need care | Marked sections, code map | Keep the sections and update the design document |

## 9. Review

| Role | Name | Date | Decision |
|---|---|---|---|
| Owner | Pack Waris | | |

## 10. Change history

| Issue | Date | Change |
|---|---|---|
| 1.0 | 24 Dec 2026 | First issue, based on sUML 2.4 |
