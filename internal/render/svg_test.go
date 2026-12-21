package render

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"testing"

	. "github.com/smartystreets/goconvey/convey"

	"github.com/zkrebbekx/go-mermaid/internal/layout"
	"github.com/zkrebbekx/go-mermaid/internal/lexer"
	"github.com/zkrebbekx/go-mermaid/internal/parser"
	"github.com/zkrebbekx/go-mermaid/internal/svgutil"
	"github.com/zkrebbekx/go-mermaid/internal/theme"
)

func laidOut(src string) *layout.Result {
	toks, err := lexer.Lex(src)
	if err != nil {
		panic(err)
	}
	g, err := parser.Parse(toks)
	if err != nil {
		panic(err)
	}
	res, err := layout.Compute(g, layout.Options{NodeSep: 50, RankSep: 50, FontSize: 14})
	if err != nil {
		panic(err)
	}
	return res
}

// testOpts are the render options the tests share.
func testOpts() Options {
	return Options{Palette: theme.For("default"), FontFace: "sans-serif", FontSize: 14, Padding: 16}
}

func TestSVG(t *testing.T) {
	Convey("Given a laid-out flowchart", t, func() {
		res := laidOut("graph TD\nA[Start] --> B((End))")
		out, err := SVG(res, testOpts())
		svg := string(out)

		Convey("Then it produces a well-formed SVG document", func() {
			So(err, ShouldBeNil)
			So(svg, ShouldStartWith, "<svg")
			So(svg, ShouldContainSubstring, "</svg>")
			So(svg, ShouldContainSubstring, "marker id=\"arrow\"")
			So(svg, ShouldContainSubstring, "<rect")   // rectangle node
			So(svg, ShouldContainSubstring, "<circle") // circle node
			So(svg, ShouldContainSubstring, "<path")   // edge
		})
	})

	Convey("Given each node shape", t, func() {
		cases := []struct{ name, src, want string }{
			{"round", "graph TD\nA(R)", "<rect"},
			{"stadium", "graph TD\nA([S])", "<rect"},
			{"diamond", "graph TD\nA{D}", "<polygon"},
		}
		for _, c := range cases {
			Convey("When rendering the "+c.name+" shape", func() {
				out, err := SVG(laidOut(c.src), testOpts())

				Convey("Then the expected SVG primitive appears", func() {
					So(err, ShouldBeNil)
					So(string(out), ShouldContainSubstring, c.want)
				})
			})
		}
	})

	Convey("Given different arrow styles", t, func() {
		Convey("When the arrow is dotted", func() {
			out, _ := SVG(laidOut("graph TD\nA -.-> B"), testOpts())
			Convey("Then the path is dashed", func() {
				So(string(out), ShouldContainSubstring, "stroke-dasharray")
			})
		})

		Convey("When the arrow is thick", func() {
			out, _ := SVG(laidOut("graph TD\nA ==> B"), testOpts())
			Convey("Then the stroke width increases", func() {
				So(string(out), ShouldContainSubstring, `stroke-width="3"`)
			})
		})

		Convey("When the link is open (no head)", func() {
			out, _ := SVG(laidOut("graph TD\nA --- B"), testOpts())
			Convey("Then no arrowhead marker is drawn", func() {
				So(string(out), ShouldNotContainSubstring, "marker-end")
			})
		})

		Convey("When a dotted or thick link has no head", func() {
			dotted, _ := SVG(laidOut("graph TD\nA -.- B"), testOpts())
			thick, _ := SVG(laidOut("graph TD\nA === B"), testOpts())
			Convey("Then no marker is drawn", func() {
				So(string(dotted), ShouldNotContainSubstring, "marker-end")
				So(string(thick), ShouldNotContainSubstring, "marker-end")
			})
		})

		Convey("When links end in crosses, circles and arrows on both ends", func() {
			out, _ := SVG(laidOut("graph LR\nA x--o B\nC <--> D"), testOpts())
			Convey("Then each end uses its marker", func() {
				So(string(out), ShouldContainSubstring, `marker-start="url(#cross)" marker-end="url(#circle)"`)
				So(string(out), ShouldContainSubstring, `marker-start="url(#arrow)" marker-end="url(#arrow)"`)
				So(string(out), ShouldContainSubstring, `<marker id="cross"`)
				So(string(out), ShouldContainSubstring, `<marker id="circle"`)
			})
		})

		Convey("When no link uses a cross or circle", func() {
			out, _ := SVG(laidOut("graph LR\nA --> B"), testOpts())
			Convey("Then only the arrowhead marker is defined", func() {
				So(string(out), ShouldContainSubstring, `<marker id="arrow"`)
				So(string(out), ShouldNotContainSubstring, `<marker id="cross"`)
				So(string(out), ShouldNotContainSubstring, `<marker id="circle"`)
			})
		})
	})

	Convey("Given an edge label", t, func() {
		Convey("When rendering", func() {
			out, _ := SVG(laidOut("graph TD\nA -->|go| B"), testOpts())
			Convey("Then the label text appears", func() {
				So(string(out), ShouldContainSubstring, ">go<")
			})
		})
	})

	Convey("Given the dark theme", t, func() {
		Convey("When rendering", func() {
			out, _ := SVG(laidOut("graph TD\nA --> B"), Options{Palette: theme.For("dark"), FontSize: 14, Padding: 16})
			Convey("Then the dark background color is used", func() {
				So(string(out), ShouldContainSubstring, "#1e1e1e")
			})
		})
	})

	Convey("Given an unknown theme", t, func() {
		Convey("When rendering", func() {
			out, _ := SVG(laidOut("graph TD\nA --> B"), Options{Palette: theme.For("nope"), FontSize: 14})
			Convey("Then it falls back to the default palette", func() {
				So(string(out), ShouldContainSubstring, "#ffffff")
			})
		})
	})

	Convey("Given a label with XML-special characters", t, func() {
		Convey("When rendering", func() {
			res := laidOut("graph TD\nA --> B")
			res.Graph.Nodes[0].Label = `a<b & "c"`
			out, _ := SVG(res, testOpts())
			Convey("Then the characters are escaped", func() {
				So(string(out), ShouldContainSubstring, "a&lt;b &amp; &quot;c&quot;")
			})
		})
	})
}

func TestNum(t *testing.T) {
	Convey("Given numbers to format for SVG", t, func() {
		cases := []struct {
			in   float64
			want string
		}{
			{12, "12"},
			{12.5, "12.5"},
			{12.25, "12.25"},
			{0, "0"},
			{math.Copysign(0, -1), "0"}, // negative zero must normalize to "0"
			{1.200, "1.2"},
		}
		for _, c := range cases {
			Convey(fmt.Sprintf("When formatting %v (want %q)", c.in, c.want), func() {
				Convey("Then trailing zeros and negative zero are normalized", func() {
					So(num(c.in), ShouldEqual, c.want)
				})
			})
		}
	})
}

func TestEscPlain(t *testing.T) {
	Convey("Given text with no special characters", t, func() {
		Convey("When escaped", func() {
			Convey("Then it is returned unchanged", func() {
				So(strings.Contains(esc("plain"), "&"), ShouldBeFalse)
			})
		})
	})
}

func TestParallelEdgeLabelsSVG(t *testing.T) {
	Convey("Given opposite labeled edges between the same node pair (issue #27)", t, func() {
		out, err := SVG(laidOut("flowchart TD\nClient -->|request| API\nAPI -->|response| Client"), testOpts())
		svg := string(out)

		Convey("Then both labels are emitted", func() {
			So(err, ShouldBeNil)
			So(svg, ShouldContainSubstring, ">request<")
			So(svg, ShouldContainSubstring, ">response<")
		})

		Convey("Then no label background rect starts at a negative x", func() {
			So(err, ShouldBeNil)
			So(svg, ShouldNotContainSubstring, `<rect x="-`)
		})

		Convey("Then the two label rects sit at different heights", func() {
			So(err, ShouldBeNil)
			var ys []string
			for ln := range strings.SplitSeq(svg, "\n") {
				if !strings.Contains(ln, `fill="#ffffff"/>`) || !strings.Contains(ln, `height="18"`) {
					continue
				}
				_, after, found := strings.Cut(ln, `y="`)
				So(found, ShouldBeTrue)
				ys = append(ys, after)
			}
			So(len(ys), ShouldEqual, 2)
			So(ys[0], ShouldNotEqual, ys[1])
		})
	})
}

func TestSubgraphTitleFitsBox(t *testing.T) {
	Convey("Given a subgraph whose title is wider than its member nodes", t, func() {
		src := "flowchart TD\nsubgraph s [A Very Long Subgraph Title That Is Wide]\na --> b\nend"
		out, err := SVG(laidOut(src), testOpts())
		svg := string(out)

		Convey("Then the whole title is inside the canvas", func() {
			So(err, ShouldBeNil)
			m := regexp.MustCompile(`viewBox="0 0 ([0-9.]+) `).FindStringSubmatch(svg)
			So(m, ShouldNotBeNil)
			width, convErr := strconv.ParseFloat(m[1], 64)
			So(convErr, ShouldBeNil)
			title := "A Very Long Subgraph Title That Is Wide"
			So(svg, ShouldContainSubstring, title)
			tm := regexp.MustCompile(`<text x="([-0-9.]+)"[^>]*>` + title).FindStringSubmatch(svg)
			So(tm, ShouldNotBeNil)
			x, convErr2 := strconv.ParseFloat(tm[1], 64)
			So(convErr2, ShouldBeNil)
			// The group is translated by the padding, so add it back.
			So(x+testOpts().Padding, ShouldBeGreaterThanOrEqualTo, 0)
			So(x+testOpts().Padding+svgutil.TextWidth(title, testOpts().FontSize), ShouldBeLessThanOrEqualTo, width)
		})
	})

	Convey("Given a subgraph whose title is narrower than its member nodes", t, func() {
		wide, err := SVG(laidOut("flowchart TD\nsubgraph s [S]\na[A very wide node label] --> b\nend"), testOpts())

		Convey("Then the box is still sized by the nodes", func() {
			So(err, ShouldBeNil)
			So(string(wide), ShouldContainSubstring, "A very wide node label")
		})
	})
}

func TestInvisibleLink(t *testing.T) {
	Convey("Given a flowchart with an invisible link and a normal link", t, func() {
		res := laidOut("flowchart LR\nA ~~~ B\nC --> D\nE ~~~|kept| F")

		Convey("When it is rendered", func() {
			out, err := SVG(res, testOpts())
			So(err, ShouldBeNil)
			svg := string(out)

			Convey("Then only the normal link is drawn", func() {
				// One path for the arrow marker in <defs>, one for C --> D.
				So(strings.Count(svg, "<path d="), ShouldEqual, 2)
			})

			Convey("Then the invisible link still places its nodes and label", func() {
				So(svg, ShouldContainSubstring, ">A<")
				So(svg, ShouldContainSubstring, ">B<")
				So(svg, ShouldContainSubstring, ">kept<")
			})
		})
	})
}

func TestSubgraphHoldsMemberEdgeLabels(t *testing.T) {
	Convey("Given a subgraph with a label wider than its member nodes", t, func() {
		res := laidOut("flowchart TD\nsubgraph S [Checks]\nA[lint] -- a very long label indeed --> B[test]\nend\nB --> C[deploy]")

		Convey("When the box is computed", func() {
			box, ok := subgraphBox(res.Graph.Subgraphs[0], res.Graph, testOpts())
			So(ok, ShouldBeTrue)

			Convey("Then the label box is inside the subgraph box", func() {
				e := res.Graph.Edges[0]
				So(e.Label, ShouldEqual, "a very long label indeed")
				lb := svgutil.LabelBox(e.Label, e.LabelPos.X, e.LabelPos.Y, svgutil.FaceFor(testOpts().FontFace), testOpts().FontSize)
				So(lb.X, ShouldBeGreaterThan, box.X)
				So(lb.Y, ShouldBeGreaterThan, box.Y)
				So(lb.X+lb.W, ShouldBeLessThan, box.X+box.W)
				So(lb.Y+lb.H, ShouldBeLessThan, box.Y+box.H)
			})
		})
	})

	Convey("Given a labelled edge that leaves the subgraph", t, func() {
		res := laidOut("flowchart TD\nsubgraph S [S]\nA\nend\nA -- an extremely long outgoing label --> B")

		Convey("When the box is computed", func() {
			box, ok := subgraphBox(res.Graph.Subgraphs[0], res.Graph, testOpts())

			Convey("Then the box does not grow to hold that label", func() {
				So(ok, ShouldBeTrue)
				n := res.Graph.NodeByID("A")
				So(box.W, ShouldBeLessThan, n.Size.W+2*14+1)
			})
		})
	})
}

func TestSubgraphTitleEntities(t *testing.T) {
	Convey("Given a subgraph title with entity codes", t, func() {
		res := laidOut("flowchart LR\nsubgraph S [#91;root#93; #quot;x#quot;]\nA\nend")

		Convey("When it is rendered", func() {
			out, err := SVG(res, testOpts())
			So(err, ShouldBeNil)

			Convey("Then the title is drawn decoded", func() {
				So(string(out), ShouldContainSubstring, `>[root] &quot;x&quot;</text>`)
			})

			Convey("Then the box fits the decoded title", func() {
				box, ok := subgraphBox(res.Graph.Subgraphs[0], res.Graph, testOpts())
				So(ok, ShouldBeTrue)
				want := svgutil.FaceFor(testOpts().FontFace).Width(`[root] "x"`, testOpts().FontSize) + titleInset*2
				So(box.W, ShouldBeGreaterThanOrEqualTo, want)
			})
		})
	})
}
