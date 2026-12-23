package architecture

import (
	"strconv"
	"strings"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestParse(t *testing.T) {
	Convey("Given every statement form", t, func() {
		src := strings.Join([]string{
			"architecture-beta",
			"title Shop %% a comment",
			"group api(cloud)[\"Public API\"]",
			"group inner[Inner] in api",
			"service db(database)[My DB] in inner",
			"service web(internet)[Web]",
			"service bare",
			"junction j in api",
			"db{group}:R <-[reads]-> L:web",
			"web:B--T:j",
			"j:L -- R:bare",
			"align row web bare",
			"align column db j",
		}, "\n")

		Convey("When parsing", func() {
			d, err := Parse(src)

			Convey("Then nodes, groups, edges and aligns are all read", func() {
				So(err, ShouldBeNil)
				So(d.Title, ShouldEqual, "Shop")
				So(len(d.Nodes), ShouldEqual, 6)
				So(len(d.Roots), ShouldEqual, 3)
				api := d.byID["api"]
				So(api.Title, ShouldEqual, "Public API")
				So(api.Icon, ShouldEqual, "cloud")
				So(len(api.Children), ShouldEqual, 2)
				So(d.byID["db"].Parent, ShouldEqual, d.byID["inner"])
				So(d.byID["bare"].Title, ShouldEqual, "")

				e := d.Edges[0]
				So(e.From.Node.ID, ShouldEqual, "db")
				So(e.From.Side, ShouldEqual, Side('R'))
				So(e.From.Group, ShouldBeTrue)
				So(e.From.Arrow, ShouldBeTrue)
				So(e.To.Arrow, ShouldBeTrue)
				So(e.To.Group, ShouldBeFalse)
				So(e.Label, ShouldEqual, "reads")
				So(d.Edges[1].From.Arrow, ShouldBeFalse)

				So(len(d.Aligns), ShouldEqual, 2)
				So(d.Aligns[0].Row, ShouldBeTrue)
				So(d.Aligns[1].Row, ShouldBeFalse)
			})
		})
	})

	Convey("Given {group} on a node that is in no group", t, func() {
		Convey("When parsing", func() {
			d, err := Parse("architecture\nservice a\nservice b\na{group}:R -- L:b")

			Convey("Then the modifier is dropped", func() {
				So(err, ShouldBeNil)
				So(d.Edges[0].From.Group, ShouldBeFalse)
			})
		})
	})

	Convey("Given bad source", t, func() {
		cases := map[string]string{
			"no header":        "service a",
			"empty":            "",
			"other header":     "pie\nservice a",
			"duplicate":        "architecture-beta\nservice a\nservice a",
			"unknown parent":   "architecture-beta\nservice a in g",
			"parent not group": "architecture-beta\nservice b\nservice a in b",
			"self group":       "architecture-beta\ngroup g in g",
			"group cycle":      "architecture-beta\nservice s in a\ngroup a in b\ngroup b in a",
			"undeclared":       "architecture-beta\nservice a\na:R -- L:b",
			"group endpoint":   "architecture-beta\ngroup g\nservice a\na:R -- L:g",
			"bad service":      "architecture-beta\nservice a(b",
			"bad junction":     "architecture-beta\njunction",
			"short align":      "architecture-beta\nservice a\nalign row a",
			"bad align axis":   "architecture-beta\nservice a\nservice b\nalign diagonal a b",
			"align undeclared": "architecture-beta\nservice a\nalign row a b",
			"unknown":          "architecture-beta\nfoo bar",
			"bad side":         "architecture-beta\nservice a\nservice b\na:X -- L:b",
		}
		for name, src := range cases {
			Convey("When parsing the case "+name, func() {
				_, err := Parse(src)

				Convey("Then it returns an error", func() {
					So(err, ShouldNotBeNil)
				})
			})
		}
	})

	Convey("Given more nodes and edges than the caps", t, func() {
		var b strings.Builder
		b.WriteString("architecture-beta\n")
		for i := range maxNodes + 1 {
			b.WriteString("service s" + strconv.Itoa(i) + "\n")
		}
		edges := "architecture-beta\nservice a\nservice b\n" + strings.Repeat("a:R -- L:b\n", maxEdges+1)

		Convey("When parsing", func() {
			_, nodeErr := Parse(b.String())
			_, edgeErr := Parse(edges)

			Convey("Then both return an error", func() {
				So(nodeErr, ShouldNotBeNil)
				So(edgeErr, ShouldNotBeNil)
			})
		})
	})
}

func TestOffset(t *testing.T) {
	Convey("Given each kind of side pair", t, func() {
		cases := []struct {
			from, to Side
			dx, dy   int
		}{
			{'R', 'L', 1, 0},
			{'L', 'R', -1, 0},
			{'B', 'T', 0, 1},
			{'T', 'B', 0, -1},
			{'R', 'T', 1, 1},
			{'R', 'B', 1, -1},
			{'B', 'L', 1, 1},
			{'T', 'R', -1, -1},
		}
		for _, c := range cases {
			Convey("When the edge is "+string(c.from)+" to "+string(c.to), func() {
				dx, dy := offset(c.from, c.to)

				Convey("Then the far end moves by the expected cells", func() {
					So(dx, ShouldEqual, c.dx)
					So(dy, ShouldEqual, c.dy)
				})
			})
		}
	})
}

func TestCells(t *testing.T) {
	Convey("Given three units linked to the top of a fourth", t, func() {
		a, b, c, hub := &Node{ID: "a"}, &Node{ID: "b"}, &Node{ID: "c"}, &Node{ID: "hub"}
		links := []link{{a: a, b: hub, dy: 1}, {a: b, b: hub, dy: 1}, {a: c, b: hub, dy: 1}}

		Convey("When they are placed", func() {
			pos := cells([]*Node{a, b, c, hub}, links)

			Convey("Then the three share the row above the fourth, side by side", func() {
				So(pos[a].row, ShouldEqual, 0)
				So(pos[b].row, ShouldEqual, 0)
				So(pos[c].row, ShouldEqual, 0)
				So(pos[hub].row, ShouldEqual, 1)
				So(pos[hub].col, ShouldEqual, pos[a].col)
				seen := map[int]bool{pos[a].col: true, pos[b].col: true, pos[c].col: true}
				So(len(seen), ShouldEqual, 3)
			})
		})
	})

	Convey("Given two unlinked units and a diagonal pair", t, func() {
		a, b, c, d := &Node{ID: "a"}, &Node{ID: "b"}, &Node{ID: "c"}, &Node{ID: "d"}
		links := []link{{a: c, b: d, dx: 1, dy: 1}, {a: c, b: a, dx: 1, dy: 1}}

		Convey("When they are placed", func() {
			pos := cells([]*Node{a, b, c, d}, links)

			Convey("Then a contested diagonal cell moves further on, and b gets its own column", func() {
				So(pos[a], ShouldResemble, cell{col: 1, row: 1})
				So(pos[d], ShouldResemble, cell{col: 2, row: 2})
				So(pos[c], ShouldResemble, cell{col: 0, row: 0})
				So(pos[b].col, ShouldEqual, 3)
			})
		})
	})
}

func TestRender(t *testing.T) {
	Convey("Given a labeled edge with arrows at both ends and an unknown icon", t, func() {
		src := "architecture-beta\nservice a(logos:aws-s3)[A]\nservice b(server)[B]\na:R <-[calls]-> L:b\na:B -- T:a"

		Convey("When it is rendered", func() {
			out, err := renderDefault(src)
			svg := string(out)

			Convey("Then it has two arrowheads, the label and a question-mark icon", func() {
				So(err, ShouldBeNil)
				So(wellFormed(out), ShouldBeNil)
				So(strings.Count(svg, `Z" fill="`), ShouldEqual, 2)
				So(svg, ShouldContainSubstring, ">calls</text>")
				So(svg, ShouldContainSubstring, `stroke-width="6"`)
			})
		})
	})

	Convey("Given an empty diagram", t, func() {
		Convey("When it is rendered", func() {
			out, err := renderDefault("architecture-beta")

			Convey("Then it is a small, well-formed SVG", func() {
				So(err, ShouldBeNil)
				So(wellFormed(out), ShouldBeNil)
			})
		})
	})
}

func TestRoute(t *testing.T) {
	Convey("Given end points that do and do not line up", t, func() {
		Convey("When routing each side pair", func() {
			straight := route(point{0, 0}, 'R', point{100, 0}, 'L')
			zH := route(point{0, 0}, 'R', point{100, 50}, 'L')
			zV := route(point{0, 0}, 'B', point{50, 100}, 'T')
			upV := route(point{0, 0}, 'B', point{0, 100}, 'T')
			lH := route(point{0, 0}, 'R', point{100, 50}, 'T')
			lV := route(point{0, 0}, 'B', point{100, 50}, 'L')

			Convey("Then a lined-up pair is straight and the rest bend at right angles", func() {
				So(len(straight), ShouldEqual, 2)
				So(len(upV), ShouldEqual, 2)
				So(zH, ShouldResemble, []point{{0, 0}, {50, 0}, {50, 50}, {100, 50}})
				So(zV, ShouldResemble, []point{{0, 0}, {0, 50}, {50, 50}, {50, 100}})
				So(lH, ShouldResemble, []point{{0, 0}, {100, 0}, {100, 50}})
				So(lV, ShouldResemble, []point{{0, 0}, {0, 50}, {100, 50}})
			})
		})
	})

	Convey("Given a bent line", t, func() {
		Convey("When finding its midpoint", func() {
			m := midpoint([]point{{0, 0}, {10, 0}, {10, 30}})

			Convey("Then it is half the length along", func() {
				So(m, ShouldResemble, point{10, 10})
			})
		})
	})
}

func TestHostile(t *testing.T) {
	inj := `"><script>alert(1)</script><g onload="alert(2)`
	src := strings.Join([]string{
		"architecture-beta",
		"title " + inj,
		"group g(" + strings.ReplaceAll(inj, ")", "") + ")[" + strings.ReplaceAll(inj, "]", "") + "]",
		"service s(x)[" + strings.ReplaceAll(inj, "]", "") + "] in g",
		"service t",
		"s:R -[" + strings.ReplaceAll(inj, "]", "") + "]-> L:t",
	}, "\n")

	Convey("Given an injection payload in the title, names, icons and an edge label", t, func() {
		Convey("When it is rendered", func() {
			out, err := renderDefault(src)

			Convey("Then the SVG is well formed and holds no live markup", func() {
				So(err, ShouldBeNil)
				So(wellFormed(out), ShouldBeNil)
				So(string(out), ShouldNotContainSubstring, "<script")
				So(string(out), ShouldNotContainSubstring, "<g onload")
			})
		})
	})
}
