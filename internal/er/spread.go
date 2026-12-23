package er

import (
	"cmp"
	"fmt"
	"math"
	"slices"

	"github.com/zkrebbekx/go-mermaid/internal/domain"
)

// lineEnd is one end of a relationship line on an entity box.
type lineEnd struct {
	e     *domain.Edge
	idx   int     // 0 or len(Points)-1
	along float64 // position along the side
	other float64 // the far end's position along the same axis
	flat  bool    // the end is on the top or bottom side
}

// endGroups gathers the line ends that meet one spot of one box side. It
// keeps the order in which each spot was first seen, so output stays
// deterministic.
type endGroups struct {
	keys   []string
	groups map[string][]lineEnd
}

// spreadEnds moves line ends that the layout put on the same spot of a
// box apart along that side, ordered by where their other ends lie, so two
// relationships never share one end and their glyphs never stack.
func spreadEnds(g *domain.Graph, edges []*domain.Edge) {
	eg := endGroups{groups: map[string][]lineEnd{}}
	for _, e := range edges {
		if e == nil || len(e.Points) < 2 {
			continue
		}
		eg.add(g, e, 0)
		eg.add(g, e, len(e.Points)-1)
	}
	for _, k := range eg.keys {
		if grp := eg.groups[k]; len(grp) >= 2 {
			spread(grp)
		}
	}
}

// add files end idx of edge e under the box side and spot it lies on. An
// end that is not on a side of its box is left out.
func (eg *endGroups) add(g *domain.Graph, e *domain.Edge, idx int) {
	id, far := e.From, e.Points[len(e.Points)-1]
	if idx > 0 {
		id, far = e.To, e.Points[0]
	}
	n := g.NodeByID(id)
	if n == nil {
		return
	}
	p := e.Points[idx]
	en := lineEnd{e: e, idx: idx}
	var side string
	switch {
	case math.Abs(p.Y-n.Pos.Y) < 1.5:
		side, en.along, en.other, en.flat = "t", p.X, far.X, true
	case math.Abs(p.Y-n.Pos.Y-n.Size.H) < 1.5:
		side, en.along, en.other, en.flat = "b", p.X, far.X, true
	case math.Abs(p.X-n.Pos.X) < 1.5:
		side, en.along, en.other = "l", p.Y, far.Y
	case math.Abs(p.X-n.Pos.X-n.Size.W) < 1.5:
		side, en.along, en.other = "r", p.Y, far.Y
	default:
		return
	}
	k := id + "\x00" + side + "\x00" + fmt.Sprint(math.Round(en.along/4))
	if _, ok := eg.groups[k]; !ok {
		eg.keys = append(eg.keys, k)
	}
	eg.groups[k] = append(eg.groups[k], en)
}

// spread moves the ends of one group apart along their side, 26 px from
// each other, keeping a first leg square to the side square.
func spread(grp []lineEnd) {
	slices.SortStableFunc(grp, func(a, b lineEnd) int { return cmp.Compare(a.other, b.other) })
	const gap = 26.0
	for i, en := range grp {
		off := (float64(i) - float64(len(grp)-1)/2) * gap
		pts := en.e.Points
		p := pts[en.idx]
		nb := 1
		if en.idx > 0 {
			nb = len(pts) - 2
		}
		if en.flat {
			if len(pts) > 2 && math.Abs(pts[nb].X-p.X) < 0.5 {
				pts[nb].X += off
			}
			pts[en.idx].X += off
			continue
		}
		if len(pts) > 2 && math.Abs(pts[nb].Y-p.Y) < 0.5 {
			pts[nb].Y += off
		}
		pts[en.idx].Y += off
	}
}
