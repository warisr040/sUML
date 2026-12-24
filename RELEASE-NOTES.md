# sUML (simply handle IT UML) — release notes

## Version 2.4.2
- **Fix: a line that ends inside a swimlane, frame or package goes straight to that point.** Before, it could run out over the top of the frame and come back in. The end also stays in place when the frame is resized. Saved diagrams with this detour are drawn correctly when you open them.
- **Arrow keys follow the snap grid**: with Snap on, an arrow key moves shapes and lines to the next snap line (¼, ½ or 1 grid, as set in View). Several selected objects move together: the first one lands on the grid and the others keep their distance to it.
  - Shift + arrow now moves 1 px while Snap is on. With Snap off nothing changes: 1 px, or one grid step with Shift.

## Version 2.4.1
- **Fix: the sequence text is saved in the file.** After you open a saved diagram, the Sequence writer shows its text again, ready to edit and rebuild. Files saved with 2.2 to 2.4 still open, but they don't contain the text.
- **Fix: a copied picture can be pasted into other apps**, for example Word. Select one picture and press Ctrl+C. If the picture can't be copied, sUML now says so.
- **Fix: the Sequence writer follows the open tab.** Before, it kept the text of the first tab, and Build could put it into the wrong diagram. Text you have typed but not built stays with its tab when you switch.
- **Documents**: the feasibility record and the architecture / basic design are in the `docs` folder of the source.

## Version 2.4
- **Lifelines: text box and line sized separately**. Drag the square handles to size the text box and the round handle at the bottom for the length of the line, or type both in Properties → *Text box & line* (also for several lifelines at once).
  - The box widens evenly on both sides, so the line and its messages stay in place. The box stops above the first message and the line can't get shorter than the last one.
  - Sizes set by hand are kept when the sequence is built again from its text. The actor figure grows with its box.
- **Line-end markers**: hover or select a line to see its ends. A dot in the theme's colour is connected to a shape, a white dot is loose. They never appear in a snip or an exported picture.
- **Snap position** (View, on by default): a small cross with x and y shows where a shape or line end will land while you drag, resize or draw. It shows while Snap is on.
- Fix: long hints in the View menu stay inside the menu.

## Version 2.3
- **New theme: Classic White** (Settings → Theme): like Basic, but with a pure white canvas, so a snip pasted into a document has no coloured background. The colour is in the menus only: a blue-to-purple top bar and light lavender panels.
  - The grid dots start switched off in this theme; View → Grid shows them again. Your grid choice comes back when you change to another theme.
  - Group boxes with the default pale tint are shown white. Colours you picked yourself stay.
- **For builders**: text files now always keep LF line ends (`.gitattributes`). A copy checked out with Windows line ends would have been blocked by the app's own security policy.

## Version 2.2
- **Sequence writer**: Shapes → Sequence → *Write sequence as text…*. Type participants (`participant`, `actor`, `"Long name" as N`), messages (`A -> B` call, `A ->> B` async, `A --> B` reply, `A -> A` to itself), `activate` / `deactivate` (or `->+` / `-->-`), `note over / left of / right of`, `alt … else … end`, `opt`, `loop`, `par`, `== section ==`, `autonumber`, `title`, then **Build** (Ctrl+Enter). sUML draws lifelines, activation bars, notes and fragments; the text is saved with the diagram and can be rebuilt any time, other shapes are kept. Mistakes are listed by line.
- **Sequence shapes**: Lifeline, Actor lifeline, Activation and Fragment (alt / loop tab). A line dropped on a lifeline attaches at that height.
- **Free line** (Connectors): click point by point for a line at any angle (Shift = 45°); double-click or Enter finishes, Backspace removes the last point.
- **Joints merge by themselves**: a joint dragged onto the straight line between its neighbours clicks onto it and is removed when dropped.
- **Paste where you click**: copy, click a spot, Ctrl+V — the copy is centred there; pasting again steps down-right.
- **Resizing a box keeps its lines in place**: each line end stays where it is and only moves with the side it sits on.
- **Layers from −1000 to 1000**: 0 is still the default; negative layers go underneath (Properties → Layer, right-click → Move layer −1, Code panel `layer=-5`).
- **Boxes with no fill are hollow**: only the outline can be clicked, so shapes and lines inside stay clickable.
- **Security hardening** (reviewed for 2.2):
  - Diagram files are treated as untrusted: every field is checked when a file opens, ids are cleaned, and nothing in a file can inject markup or script (tested with crafted files).
  - The app's own script is pinned by its SHA-256 in the Content-Security-Policy (Windows app and website), so injected inline handlers can never run; every network request stays blocked.
  - The Windows app's local page server answers only `GET /` from `127.0.0.1:<port>` (other hosts, paths and methods are refused, which stops DNS-rebinding tricks), with timeouts and header limits.
  - The settings file accepts only valid JSON up to 4 MB. The exe runs as the normal user (asInvoker) and never asks for admin rights.
  - Files or links dropped outside the canvas can no longer navigate the window away from the app.
  - On close the app stops its local server, releases WebView2 and exits immediately, so no sUML thread or socket is left running.
  - Memory: undo history is capped at about 24 MB per diagram, and a dialog opened over another one now cancels the old one instead of leaving it waiting in memory.
- **Fix**: a line to a block drawn on a bigger block (a "system" block) goes straight in instead of round to the far side.

## Version 2.1
- **Import .uxf diagrams**: Open (Ctrl+O) or drop a `.uxf` file on the canvas. It opens in a new tab: classes keep their name / attributes / methods; use cases, actors, notes, packages, frames, states, start / end / decision / fork, components and deployment nodes get the matching sUML shape; lines keep their arrow type, dashes, labels and end counts (m1 / m2). Line ends attach where the line meets a box outline — to the small box inside a big one, never to a text box lying over the end. Big shapes that hold others go underneath with their title at the top.
- **Smart guides** (View → Guides, on by default): while dragging, shapes line up with the edges and centres of other shapes and snap to equal gaps between two neighbours, like PowerPoint. Hold Alt to drag freely.
- **Snap level** (View): ¼, ½ or 1 grid step. Shift+arrow moves one snap step.
- **Select mode** (View → Select): Both / Objects / Lines. A tag in the status bar shows the mode; click it to go back to Both.
- **Arrow keys move lines** like shapes: joints and loose ends move, attached ends slide along their side.
- **New line tools in Align → Line**:
  - *Nearest Route*: keeps each line's start; moves its end on the destination — straight toward it when possible, otherwise the shortest route.
  - *Nearest Object*: attaches loose line ends to the closest shape.
  - *Line Lanes*: lines between side-by-side (or stacked) boxes become straight, evenly spaced lanes over the whole shared stretch of the sides, lined up along a row of boxes (forward lines first, then the ones going back).
  - *Straighten Line*: *Follow Head* keeps the arrow-head end and moves the tail; *Follow Tail* keeps the start and moves the head.
- **Shape type** (Properties): change a shape into another kind, e.g. a Box into a Frame. Frames never take lines (no connection dots; a line end dropped inside goes to the shape underneath) and are clicked only on their border or title.
- Distribute buttons show their labels on two lines; the Open dialog lists .json, .suml and .uxf together; the old .situml extension is no longer offered.
- New user manual for 2.x, included in the Windows zip.

## Version 2.0
sUML 2.0 is the first release since 1.1 and brings together everything in 1.2–1.6 below: Path lines, groups, Snip, pictures, smarter right-angle lines, the new name *simply handle IT UML* and the new icon. New in 2.0 itself:
- **Avoid crossing lines** (Settings, off by default): right-angle lines go round other lines instead of crossing them.
- Lines that end at the same point of a box join for the last stretch with a **junction dot** where they meet (Settings → *Spread shared line ends* gives each its own spot instead).
- Fix: moving boxes that were selected with a drag box no longer moves a line that was only caught by the box (its other end jumped to the far side of the box). A dragged line's ends now stay on their side.

## Version 1.5
- **Smarter right-angle lines** (checked against 195 test layouts: every pair of sides × 11 positions, plus objects in the way):
  - Lines with chosen sides take the fewest bends, then the shortest way (e.g. Bottom → Left to a box down-right is now a plain L).
  - When something is in the way, every pair of sides is tried and the cheapest clear route wins; lines no longer run through an object that sits close to a box.
  - The short stub at each end never starts inside a nearby object; no more hair-thin diagonal steps around obstacles.
  - Auto lines keep the Z shape with neat fan-out of parallel lines.
- **Pictures on the canvas:** paste a screenshot with Ctrl+V (Snipping Tool, Win+Shift+S), drop an image file, or use *Picture* in General shapes. Up to 1000 px; corners keep the proportions (Shift stretches); Replace picture, Original proportions, optional frame. Ctrl+C / Ctrl+V copy pictures inside sUML and to other apps.
- **Themes** in Settings: all five in one row.

## Version 1.4
- **New name:** sUML now stands for **simply handle IT UML**, with a new icon: a small UML diagram with an “s” badge.
- View, Pen and Path are icon-only buttons (names show on hover).
- **Snip** (top bar, replaces the SVG / PNG buttons): works like Snipping Tool. Drag over part of the canvas, or click once for the whole view; the picture goes straight to the clipboard (paste with Ctrl+V) and a card offers Save PNG…, Save SVG…, Copy again and New snip. "Whole diagram" snips everything. Snips use the colours you see on screen and include visible path lines. Can also go on a shortcut slot.
- **Save As** can now save the whole diagram as a **PNG** or **SVG** picture (pick the type in the dialog); the diagram's own .suml.json file is not changed by that.
- **Tidier top bar:**
  - **View** menu (beside zoom) holds Fit, Grid, Snap and Smart, each with ON / OFF; a dot on the button shows Smart is on.
  - **Theme** moved into ⚙ Settings (with the picture background choice).
  - **Path** sits right of Pen: Pen · Path · Comment.
  - Labels fold away step by step on narrower windows so every button stays reachable at the exe's minimum width.

## Version 1.3
- **Groups:** select objects → Ctrl+G (or right-click → Group). Click any member to select the whole group and move it together; Alt+click picks one member; Ctrl+Shift+G ungroups. Lines between grouped shapes join the group. Copy / paste / duplicate makes a separate group.
- **Groups in Favorites:** right-click → *Add to Favorites as a group*. Click the favourite (or drag it onto the canvas, or put it on a shortcut slot) to insert a copy.
- **Text position** for every shape with a text box and every line label: Top / Mid / Bottom × Left / Center / Right (Properties panel). For lines, Left / Center / Right = near the start, middle or end; Top / Bottom = above or below the line.

## Version 1.2
- **Path lines** (⟿ Path in the top bar): trace a route through the diagram on its own layer, with its own window.
  - Click objects in order; the route follows existing lines between them, otherwise it finds its own way around objects.
  - One path line holds many scenarios; click one to show it. Shown / Hidden per path line and for all.
  - Effects: Running colour, Highlight, Blink, None. Six colour themes, each with two toned-down levels (Soft, Muted). Direction Forward / Reverse / Both, three speeds, numbered steps.
  - Objects on the route light up with the same highlight and theme.
  - Optional: include visible path lines in PNG / SVG export (still image).
- **Highlight** shapes and lines from the right-click menu (5 colours); **Clear all highlights** from any right-click menu.
- **Shortcut actions:** Draw line, Comment mode, Highlight on/off, Clear highlights, Path line on/off, Next scenario and Path lines window can go on Ctrl / Alt slots.
- **Draw line:** the end now snaps onto the destination's border, like the start.
- **Snap** puts shapes on the visible grid dots (20 units).
- **Comment pictures** open in a zoomable viewer (double-click in the box, or click the thumbnail): wheel / pinch zoom up to 16×, drag to pan, Fit, 100%.

## Version 1.1
- **Code panel** (button at the bottom right, or Ctrl+`): the diagram as editable text.
  - Shapes: `n1: rect "Start" @100,80 120x50 fill=#dbeafe layer=1`
  - Lines: `n1 -> n2 "label" route=ortho width=thick`  (arrows `->  -->  ..>  --  -|>  ..|>  <->  *--  o--`)
  - Apply (Ctrl+Enter) adds / changes / deletes shapes and lines; errors are listed by line number and nothing changes until fixed; Ctrl+Z undoes an Apply.
  - The text follows the diagram automatically while you aren't editing it.
- **Draw arrow fix:** the start of a drawn line now snaps onto the shape (side centres, centre, or the nearest point on its edge), with a green preview before you press.

## Version 1.0

Offline UML & architecture diagram tool. Single-file web app + Windows exe. Nothing is uploaded.

## Diagrams
- Shapes for General, Flowchart, Architecture (software / hardware), Use case, Dataflow (DFD), Activity, Class, Swimlanes
- Favorites (right-click a shape), foldable and re-orderable shape sections
- Tabs for several diagrams, unsaved-changes prompt, warning above 10 open diagrams
- 5 themes: Basic, Dark, Starry Night, Forest, Burning (export in white or theme colours)

## Lines
- Connect by dragging connection dots; free arrows; Draw arrow; Shift+drag detaches
- Attach anywhere on a box edge, centre or side centres; grid snap; joints (Ctrl+drag adds, double-click removes)
- Straight or right-angle routing; line hops at crossings
- Line size Thin / Medium / Thick; solid / dashed / dotted; UML heads
- Smart routing: stubs, avoid objects, avoid line overlap, fan-out of parallel lines, optional thicker overlapped lines
- Dragging a line moves the whole line

## Smart mode
- Connection window, place-next-and-connect (centre-aligned), fade unrelated objects (optional)
- Auto-connect loose line ends touched by a moved box
- Auto increment layer on add / move; lines take the smaller layer of their two boxes
- Smart OFF pauses all automatic behaviour

## Arrange
- Align (left / centre / right / top / middle / bottom), Distribute horizontally / vertically
- Auto-order a flow in 8 directions (3×3 picker)
- Auto-line alignment: Auto-route (keeps ends) and Straight
- Ctrl + drag a resize handle: symmetric resize around the centre

## Layers, marks, comments
- Object layers 0–1000, ink layers 0–50 (Layers panel), Move layer ±1 on right-click
- Important marks (lightning, !, check, cross, red / green / blue circle) and flow-order numbers 1–99 at a chosen corner
- Pen (freehand ink) with colour palette
- Comment mode: highlighted area + comment box with images (≤1000 px, paste screenshots) and styled text, drawing on comments, mark as done (Open / Closed), Comments panel with Shown / Hidden

## Files & app
- Save / Save As (.suml.json) with the system dialog, Open, SVG / PNG export
- Shortcut menu: Ctrl / Alt + 1–0, Q–T slots; config file next to the exe
- Keyboard shortcuts work on any keyboard layout (Thai, English, Chinese, Japanese, …)
- F1 help, F2 edit text
