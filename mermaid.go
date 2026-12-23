// Package mermaid renders Mermaid diagrams to SVG in pure Go, with no
// headless browser or JavaScript runtime required.
//
// The diagram type is detected from the source header, such as flowchart,
// sequenceDiagram or gantt. DiagramTypes lists every supported header.
// Unsupported types return ErrUnsupported.
//
// Render returns SVG. For PNG, use the github.com/zkrebbekx/go-mermaid/raster
// subpackage, which keeps the rasterizer dependency out of the core library.
//
// Basic use:
//
//	svg, err := mermaid.Render("graph TD\n  A --> B")
//	if err != nil {
//	    log.Fatal(err)
//	}
//	os.Stdout.Write(svg)
//
// Rendering is configured with functional options:
//
//	svg, err := mermaid.Render(src,
//	    mermaid.WithTheme(mermaid.Dark),
//	    mermaid.WithPadding(24),
//	)
package mermaid

import (
	"fmt"
	"io"

	"github.com/zkrebbekx/go-mermaid/internal/architecture"
	"github.com/zkrebbekx/go-mermaid/internal/block"
	"github.com/zkrebbekx/go-mermaid/internal/c4"
	"github.com/zkrebbekx/go-mermaid/internal/class"
	"github.com/zkrebbekx/go-mermaid/internal/diagram"
	"github.com/zkrebbekx/go-mermaid/internal/er"
	"github.com/zkrebbekx/go-mermaid/internal/gantt"
	gitgraph "github.com/zkrebbekx/go-mermaid/internal/git"
	"github.com/zkrebbekx/go-mermaid/internal/journey"
	"github.com/zkrebbekx/go-mermaid/internal/kanban"
	"github.com/zkrebbekx/go-mermaid/internal/layout"
	"github.com/zkrebbekx/go-mermaid/internal/lexer"
	"github.com/zkrebbekx/go-mermaid/internal/mindmap"
	"github.com/zkrebbekx/go-mermaid/internal/packet"
	"github.com/zkrebbekx/go-mermaid/internal/parser"
	"github.com/zkrebbekx/go-mermaid/internal/pie"
	"github.com/zkrebbekx/go-mermaid/internal/quadrant"
	"github.com/zkrebbekx/go-mermaid/internal/radar"
	"github.com/zkrebbekx/go-mermaid/internal/render"
	"github.com/zkrebbekx/go-mermaid/internal/requirement"
	"github.com/zkrebbekx/go-mermaid/internal/sankey"
	"github.com/zkrebbekx/go-mermaid/internal/sequence"
	"github.com/zkrebbekx/go-mermaid/internal/state"
	"github.com/zkrebbekx/go-mermaid/internal/syntax"
	"github.com/zkrebbekx/go-mermaid/internal/timeline"
	"github.com/zkrebbekx/go-mermaid/internal/treemap"
	"github.com/zkrebbekx/go-mermaid/internal/xychart"
	"github.com/zkrebbekx/go-mermaid/internal/zenuml"
)

// ParseError reports a lexing or parsing failure with its source position
// (Line, Col). When Render fails during the parse stage, the returned error
// wraps a *ParseError recoverable with errors.As.
type ParseError = syntax.Error

// Render parses a Mermaid source document and returns the rendered SVG.
//
// Errors are wrapped so callers can match the failing stage with
// errors.Is (ErrParse, ErrLayout, ErrRender, ErrUnsupported) and, for
// parse failures, recover source position with errors.As(&ParseError{}).
func Render(src string, opts ...Option) (out []byte, err error) {
	// Safety net: diagram source is untrusted, so a bug in any parser or
	// renderer must surface as an error, never a panic in the caller.
	defer func() {
		if r := recover(); r != nil {
			out, err = nil, fmt.Errorf("%w: internal panic: %v", ErrRender, r)
		}
	}()

	cfg := defaultConfig()
	for _, opt := range opts {
		opt(&cfg)
	}

	fm, body := parseFrontmatter(syntax.Clean(src))
	title := fm.title
	accTitle, accDescr, body := extractA11y(body)

	raw, err := renderBody(body, cfg, fm)
	if err != nil {
		return nil, err
	}

	a11yTitle := accTitle
	if a11yTitle == "" {
		a11yTitle = title
	}
	return prefixIDs(applyBackground(injectA11y(raw, a11yTitle, accDescr), cfg), cfg.idPrefix)
}

// RenderTo renders src and writes the SVG to w. It is a convenience over
// Render for HTTP handlers and file pipelines.
func RenderTo(w io.Writer, src string, opts ...Option) error {
	svg, err := Render(src, opts...)
	if err != nil {
		return err
	}
	_, err = w.Write(svg)
	return err
}

// renderBody renders a diagram body, without front matter or accessibility
// lines, with the renderer for its kind.
func renderBody(body string, cfg config, fm frontmatter) ([]byte, error) {
	k := detectKind(body)
	if k == kindFlowchart {
		// The flowchart stages wrap their own errors.
		return renderFlowchart(body, cfg, fm.title)
	}
	draw := renderer(k)
	if draw == nil {
		return nil, fmt.Errorf("%w: unrecognized diagram type", ErrUnsupported)
	}
	raw, err := draw(body, diagram.Options{
		Palette:  cfg.palette(),
		FontFace: cfg.fontFace,
		FontSize: cfg.fontSize,
		Padding:  cfg.padding,
		Title:    fm.title,
		Config:   fm.config,
	})
	if err != nil {
		return nil, wrapParse(err)
	}
	return raw, nil
}

// renderer returns the self-contained renderer for k, or nil for the
// flowchart, which runs as separate stages, and for an unknown kind.
func renderer(k kind) func(string, diagram.Options) ([]byte, error) {
	switch k {
	case kindSequence:
		return sequence.Render
	case kindPie:
		return pie.Render
	case kindClass:
		return class.Render
	case kindState:
		return state.Render
	case kindER:
		return er.Render
	case kindJourney:
		return journey.Render
	case kindQuadrant:
		return quadrant.Render
	case kindGit:
		return gitgraph.Render
	case kindTimeline:
		return timeline.Render
	case kindMindmap:
		return mindmap.Render
	case kindGantt:
		return gantt.Render
	case kindC4:
		return c4.Render
	case kindRequirement:
		return requirement.Render
	case kindSankey:
		return sankey.Render
	case kindXYChart:
		return xychart.Render
	case kindBlock:
		return block.Render
	case kindKanban:
		return kanban.Render
	case kindPacket:
		return packet.Render
	case kindRadar:
		return radar.Render
	case kindTreemap:
		return treemap.Render
	case kindArchitecture:
		return architecture.Render
	case kindZenUML:
		return zenuml.Render
	case kindFlowchart, kindUnknown, kindEnd:
		fallthrough
	default:
		return nil
	}
}

// wrapParse tags a sub-renderer error as a parse-stage failure.
func wrapParse(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%w: %w", ErrParse, err)
}

func renderFlowchart(src string, cfg config, title string) ([]byte, error) {
	src, ds := parser.Preprocess(src)
	styles := ds.Styles
	links := ds.Links
	linkStyles := ds.LinkStyles

	tokens, err := lexer.Lex(src)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrParse, err)
	}

	graph, err := parser.Parse(tokens)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrParse, err)
	}

	for id, st := range styles {
		if n := graph.NodeByID(id); n != nil {
			n.Style = st
		}
	}
	for id, url := range links {
		if n := graph.NodeByID(id); n != nil {
			n.Link = url
		}
	}
	for i, e := range graph.Edges {
		if st := linkStyles.For(i); st != nil {
			e.Style = st
		}
	}

	laid, err := layout.Compute(graph, cfg.layout())
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrLayout, err)
	}

	ro := cfg.render()
	ro.Title = title
	svg, err := render.SVG(laid, ro)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrRender, err)
	}

	return svg, nil
}
