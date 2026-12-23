# go-mermaid

[![CI](https://github.com/zkrebbekx/go-mermaid/actions/workflows/ci.yml/badge.svg)](https://github.com/zkrebbekx/go-mermaid/actions/workflows/ci.yml)
[![codecov](https://codecov.io/gh/zkrebbekx/go-mermaid/branch/main/graph/badge.svg)](https://codecov.io/gh/zkrebbekx/go-mermaid)
[![Go Reference](https://pkg.go.dev/badge/github.com/zkrebbekx/go-mermaid.svg)](https://pkg.go.dev/github.com/zkrebbekx/go-mermaid)
[![Go Report Card](https://goreportcard.com/badge/github.com/zkrebbekx/go-mermaid)](https://goreportcard.com/report/github.com/zkrebbekx/go-mermaid)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

Render [Mermaid](https://mermaid.js.org) diagrams to SVG in **pure Go** — no
headless browser, no Node.js, no JavaScript runtime. Just a library and a
single static binary.

> **Status:** pre-1.0, actively developed. 23 diagram types supported (see
> the [table below](#diagram-types)). Not affiliated with the Mermaid project;
> this is an independent, compatible renderer.

## Gallery

Rendered by go-mermaid (PNG at 2x) from the fixtures in `testdata/golden`.
Regenerate them after any rendering change with
`go run ./internal/gallery/cmd`. CI checks that each image still matches the
diagram it came from. A change that alters PNG output must also bump
`raster.Version` and re-pin `raster/testdata` with
`go test ./raster -run TestPinnedPixels -update`.

| Flowchart | Sequence | Class |
| --- | --- | --- |
| ![flowchart](docs/gallery/simple.png) | ![sequence](docs/gallery/sequence.png) | ![class](docs/gallery/class.png) |

| State | ER | Pie |
| --- | --- | --- |
| ![state](docs/gallery/state.png) | ![er](docs/gallery/er.png) | ![pie](docs/gallery/pie.png) |

| Gantt | Git graph | Mindmap |
| --- | --- | --- |
| ![gantt](docs/gallery/gantt.png) | ![gitgraph](docs/gallery/gitgraph.png) | ![mindmap](docs/gallery/mindmap.png) |

| Radar | Treemap | Architecture |
| --- | --- | --- |
| ![radar](docs/gallery/radar.png) | ![treemap](docs/gallery/treemap.png) | ![architecture](docs/gallery/architecture.png) |

| ZenUML |
| --- |
| ![zenuml](docs/gallery/zenuml.png) |

## Why

Every existing Go path to Mermaid SVG shells out to headless Chrome or a Node
sidecar. That's heavy, slow, and hard to deploy. `go-mermaid` does the parse →
layout → SVG pipeline natively, so you can render diagrams inside any Go service
or CLI with zero external dependencies.

## Install

Library:

```bash
go get github.com/zkrebbekx/go-mermaid
```

CLI:

```bash
go install github.com/zkrebbekx/go-mermaid/cmd/mermaid@latest
```

Homebrew:

```bash
brew install zkrebbekx/tap/mermaid
```

Docker:

```bash
echo "graph LR; A-->B" | docker run -i --rm ghcr.io/zkrebbekx/go-mermaid > out.svg
```

Prebuilt binaries for Linux/macOS/Windows (amd64/arm64) are attached to each
[GitHub release](https://github.com/zkrebbekx/go-mermaid/releases).

## Usage

### Library

```go
package main

import (
	"os"

	mermaid "github.com/zkrebbekx/go-mermaid"
)

func main() {
	svg, err := mermaid.Render("graph TD\n  A[Start] --> B{OK?}\n  B -->|yes| C([Done])")
	if err != nil {
		panic(err)
	}
	os.WriteFile("diagram.svg", svg, 0o644)
}
```

With options:

```go
svg, err := mermaid.Render(src,
	mermaid.WithTheme(mermaid.Dark),
	mermaid.WithFont("Inter", 14),
	mermaid.WithPadding(24),
	mermaid.WithSpacing(50, 60),
)
```

### CLI

```bash
mermaid diagram.mmd > diagram.svg
echo "graph LR; A-->B-->C" | mermaid -theme dark -o out.svg
mermaid a.mmd b.mmd c.mmd      # batch: writes a.svg, b.svg, c.svg
mermaid -list-types            # list supported diagram types
mermaid -list-themes           # list themes
mermaid serve -addr :8080      # HTTP endpoint (POST source / GET ?src=, ?format=png)
mermaid -png -scale 2 -o d.png d.mmd   # PNG output (rasterized)
```

### PNG output

The core library is dependency-free and emits SVG. PNG rasterization lives in
a separate package so only PNG users pull the rasterizer dependency:

```go
import "github.com/zkrebbekx/go-mermaid/raster"

img, err := raster.PNG("graph TD\n A --> B", 2) // 2 = scale factor
```

PNG is also available from the CLI (`-png -scale N`) and the HTTP server
(`?format=png&scale=N`). Output formats: **SVG** (core) and **PNG** (raster).

A PNG has the same page colour as its SVG: white for the default theme, dark
for `Dark`. Text is drawn in the embedded Arimo font, which has the widths
that layout measures, so labels fill the room layout reserved for them.

## Error handling

`Render` wraps stage-specific sentinels so you can branch on the failure, and
parse errors carry source position:

```go
svg, err := mermaid.Render(src)
if errors.Is(err, mermaid.ErrParse) {
	var pe *mermaid.ParseError
	if errors.As(err, &pe) {
		log.Printf("syntax error at line %d col %d: %s", pe.Line, pe.Col, pe.Msg)
	}
}
```

Sentinels: `ErrParse`, `ErrLayout`, `ErrRender`, `ErrUnsupported`, `ErrOption`.

## Diagram types

The renderer dispatches on the diagram header. Status vs. Mermaid:

| Type | Header | Notes |
| --- | --- | --- |
| Flowchart | `graph` / `flowchart` | 12 shapes, subgraphs, styling, orthogonal edges |
| Sequence | `sequenceDiagram` | actors, boxes, notes, activations, create/destroy, loop/alt/opt/par/critical/break/rect frames, autonumber |
| Class | `classDiagram` | members, 6 relationship types |
| State | `stateDiagram-v2` | start/end, composite states |
| Entity-relationship | `erDiagram` | attributes, crow's-foot cardinality |
| Pie | `pie` | legend with percentages |
| User journey | `journey` | scored tasks, section bands |
| Quadrant | `quadrantChart` | axes, 4 quadrants, points |
| Git graph | `gitGraph` | branches, merges, tags |
| Timeline | `timeline` | sections, periods, events |
| Mindmap | `mindmap` | indentation hierarchy |
| Gantt | `gantt` | dates, durations, `after` deps |
| C4 | `C4Context` / `C4Container` | people, systems, relationships |
| Requirement | `requirementDiagram` | requirements, elements, typed relations |
| Sankey | `sankey-beta` | proportional flow bands |
| XY chart | `xychart-beta` | bar and line charts |
| Block | `block-beta` | column grid of labeled blocks |
| Kanban | `kanban` | columns of cards by indentation |
| Packet | `packet-beta` | bit/byte field table |
| Radar | `radar-beta` | polar chart with data curves |
| Treemap | `treemap` / `treemap-beta` | nested sections, squarified tiles, `classDef`, value formats |
| Architecture | `architecture-beta` / `architecture` | services, groups, junctions, side-anchored edges, `align` |
| ZenUML | `zenuml` | sync calls with blocks, async messages, replies, creation, fragments, comments |

Flowchart extras: curved edges (`WithCurvedEdges`), clickable nodes
(`click ID href`).

Unsupported types return `ErrUnsupported`. A `---`/`title:` front-matter block
and `accTitle:`/`accDescr:` (SVG `<title>`/`<desc>`) are honored for all types.
Themes: `default`, `dark`, `neutral`, `forest`, `base`, plus custom palettes (`WithCustomTheme`). A custom palette may leave
its group, note and sequence colors (`ClusterFill`, `ClusterStroke`,
`NoteFill`, `NoteStroke`, `NoteText`, `ActivationFill`, `ActivationStroke`,
`NumberText`) empty: they then come from the `dark` palette when the
background is dark, else from `default`. Background is configurable (`WithBackground`, `WithTransparentBackground`).

Every id in the SVG starts with a prefix, so several diagrams can share one
HTML page. A browser resolves `url(#arrow)` to the first `arrow` in the whole
page, so without a prefix a second diagram would draw its arrowheads from the
first one. The default prefix is a hash of the drawing, as in `m1a2b3c4d-arrow`:
two different drawings get different ids, also the same source in two themes.
Set your own prefix with `WithIDPrefix("light")` when the page must know the
ids in advance.

Rendering is fast — roughly 10–50µs per diagram with no external processes.

### Flowchart syntax

| Feature | Example |
| --- | --- |
| Directions | `graph TD`, `TB`, `BT`, `LR`, `RL` |
| Rectangle | `A[Label]` |
| Rounded | `A(Label)` |
| Stadium | `A([Label])` |
| Circle | `A((Label))` |
| Diamond | `A{Label}` |
| Hexagon | `A{{Label}}` |
| Subroutine | `A[[Label]]` |
| Cylinder | `A[(Label)]` |
| Parallelogram | `A[/Label/]`, `A[\Label\]` |
| Trapezoid | `A[/Label\]`, `A[\Label/]` |
| Arrow / open / dotted / thick | `A --> B`, `A --- B`, `A -.-> B`, `A ==> B` |
| Invisible link (layout only) | `A ~~~ B` |
| Cross / circle / both ends | `A --x B`, `A --o B`, `A x--x B`, `A <--> B` |
| Edge label | `A -->\|text\| B`, `A -- text --> B`, `A -- "text (quoted)" --> B` |
| Entity code in a label | `A["say #quot;hi#quot;"]`, `#35;`, `#9829;` |
| Subgraph | `subgraph T` … `end`, `subgraph "Two words"` |
| Styling | `classDef`, `class`, `style`, `A:::cls` |
| Link | `click A href "url"` |
| Separators / comments | `A-->B; B-->C`, `%% comment` |

### Sequence syntax

| Feature | Example |
| --- | --- |
| Participant | `participant A` / `actor A` (stick figure) |
| Alias | `participant A as Alice` |
| Message + arrowhead | `A->>B: text` |
| Reply (dashed) | `B-->>A: text` |
| Plain line | `A->B` / `A-->B` |
| Cross end | `A-xB` / `A--xB` |
| Open arrowhead (async) | `A-)B` / `A--)B` |
| Two-way | `A<<->>B` / `A<<-->>B` |
| Self-message | `A->>A: text` |
| Note | `Note right of A: text`, `Note over A,B: text` |
| Activation | `A->>+B: ...`, `B-->>-A: ...`, `activate`/`deactivate` |
| Frames | `loop`, `alt`/`else`, `opt`, `par`/`and`, `critical`/`option`, `break` … `end` |
| Highlight | `rect rgb(200, 220, 255)` … `end` |
| Box | `box Aqua Team` … `end` around participants |
| Create / destroy | `create participant C`, `destroy C` |
| Numbering | `autonumber`, `autonumber 10 5`, `autonumber off` |
| Title | `title Checkout` |

### Treemap syntax

| Feature | Example |
| --- | --- |
| Section | `"Products"` on a line of its own |
| Leaf and value | `"Phones": 50`, `"Share": 0.35` |
| Nesting | indent a node more than its section (spaces, or a tab as four) |
| Class | `"Phones": 50:::hot`, `"Clothing":::hot` |
| Class definition | `classDef hot fill:#991b1b,color:#fff,stroke:#f59e0b,stroke-width:2px;` |
| Title | `title Sales` |

A section's value is the sum of its children. Each top-level section gets its
own color, and a deeper section a lighter tint of it. A label that does not
fit its tile is left out. Set these front-matter keys under `config:`
`treemap:`:

| Key | Default | Effect |
| --- | --- | --- |
| `valueFormat` | `,` | d3-format subset: `$`, `,`, `.Nf`, `.N%`, `d`, `e`, `g`, `s`, `~`, and `$0,0` |
| `showValues` | `true` | `false` hides the values |
| `padding` | `10` | space between neighbouring tiles |
| `diagramPadding` | the render padding | space around the drawing |
| `labelFontSize` | the render font size | font size of names |
| `valueFontSize` | `12` | font size of values |
| `borderWidth` | `1` | width of each tile's border |

### Architecture syntax

| Feature | Example |
| --- | --- |
| Service | `service db(database)[My Database]` |
| Group | `group api(cloud)[API]`, nested with `in api` |
| Junction | `junction center`, optional `in api` |
| Edge | `db:R -- L:server`: leave the right side of `db`, enter the left side of `server` |
| Arrows | `a:R --> L:b`, `a:R <-- L:b`, `a:R <--> L:b` |
| Edge label | `a:R -[reads]- L:b`, `a:R -[reads]-> L:b` |
| Group edge | `a{group}:B --> T:b{group}`: the line meets the groups' frames |
| Align | `align row a b c`, `align column a b` |
| Title | `title Platform` |

The built-in icons are `cloud`, `database`, `disk`, `internet` and `server`.
Any other icon name, such as an icon-pack name like `logos:aws-s3`, draws as a
question mark: no icon pack is built in. The sides of each edge put the nodes
on a grid: `a:R -- L:b` puts `b` right of `a`, and `a:R -- T:b` puts `b` right
of `a` and below it. Each group lays out its own grid, so groups never
overlap. Several nodes joined to one side of a node fan out side by side.

### ZenUML syntax

ZenUML is a second syntax for sequence diagrams. The renderer turns it into a
sequence diagram, so it uses the same layout and look as `sequenceDiagram`.

| Feature | Example |
| --- | --- |
| Participant | `Bob`, `A as Alice`, `@Actor Alice`, `@Database Bob`, `<<BFF>> Api` |
| Async message | `Alice->Bob: How are you?` |
| Sync call | `A.method(args)`, `Client->A.method()` |
| Call with a body | `A.method() { B.nested() }`: `A` is active in the block, and calls in it come from `A` |
| Reply | `x = A.method()`, `return x` in a block, `@return` (or `@reply`) before an async message |
| Creation | `new A`, `a = new A(1)`, with an optional block |
| Alternatives | `if(c) { … } else if(d) { … } else { … }` |
| Loop | `while(c)`, `for(c)`, `forEach(c)`, `loop { … }` |
| Other fragments | `opt { … }`, `par { … }`, `critical(c) { … }`, `try { … } catch(e) { … } finally { … }` |
| Comment | `// text` above a message draws a note over it; Markdown marks are removed |
| Title | `title Checkout` |

A call with no sender at the top level comes from an actor with no name: ZenUML
draws such a call as coming from outside the diagram. An annotator other than
`@Actor`, and a stereotype, show above the participant's name. A color or a
width after a participant name has no effect. The text of an async message runs
to the end of its line.

## Roadmap

### Done

- [x] 23 diagram types (see table above)
- [x] Sugiyama flowchart layout: crossing minimization, dummy-node bends,
      barycenter positioning, orthogonal + curved edges
- [x] Flowchart: 12 shapes, subgraphs, `classDef`/`style`/`:::`, clickable nodes
- [x] Sequence: actors, boxes, notes, activations, create/destroy, every frame kind, autonumber
- [x] Front-matter titles, accessibility (`role`/title/desc/accTitle), 5 themes,
      configurable/transparent background
- [x] SVG + PNG output (PNG via the `raster` subpackage)
- [x] CLI (stdin/file/batch, `serve` HTTP, `-list-*`), `Render`/`RenderTo` API
- [x] goconvey BDD tests, golden SVGs, fuzz-tested parsers, ~92% coverage
- [x] README examples gallery (sample PNG per diagram type), regenerated by
      `./internal/gallery/cmd` and drift-checked in CI
- [x] Font-metric-aware label sizing (Helvetica advance widths)
- [x] Custom theme registration (`WithCustomTheme`)
- [x] Distribution: prebuilt binaries, Homebrew cask, ghcr.io Docker image

### Later

- [ ] Network-simplex ranking (tighter flowchart layouts)
- [ ] Spline edge routing
- [ ] Keep a subgraph's area clear on ranks where it has no member (two
      subgraphs that share ranks can overlap)
- [ ] Toward v1.0: freeze the public API

## Architecture

Each diagram type has a self-contained pipeline; the public `Render` dispatches
on the header. The flowchart pipeline is:

```
source → lexer → parser → domain.Graph → layout → render → SVG
```

`internal/domain` holds the flowchart model; `internal/sequence` is the
self-contained sequence pipeline; `internal/theme` and `internal/svgutil` are
shared by all renderers. See [CONTRIBUTING.md](CONTRIBUTING.md).

## Releasing

Releases are automated with release-please + GoReleaser, driven by Conventional
Commits. See [RELEASING.md](RELEASING.md) for the versioning policy and the
optional AI code-review setup.

## License

[MIT](LICENSE) © Zac Krebbekx

The `raster` package embeds the [Arimo](https://github.com/googlefonts/Arimo)
font to draw PNG text. Arimo is licensed under the
[SIL Open Font License 1.1](raster/fonts/OFL.txt).
