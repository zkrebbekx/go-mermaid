package layout

import (
	"cmp"
	"math"
	"slices"

	"github.com/zkrebbekx/go-mermaid/internal/domain"
)

// lnode is a layout node: either a real graph node or a dummy inserted to
// route an edge that spans more than one rank. Dummies let long edges bend
// around intermediate ranks and make crossing counts meaningful.
type lnode struct {
	real  *domain.Node // nil for a dummy
	rank  int
	pos   int     // order within the rank (left to right in rank space)
	cross float64 // coordinate along the cross axis (set by positioning)
	pc    float64 // center along the primary/rank axis (set by positioning)
	w, h  float64 // domain box size (0 for dummies)

	// label is the edge whose label this dummy holds; its w, h are the label
	// box, so positioning reserves room for the text like any other node.
	label *domain.Edge
	// loops counts the node's self-loops, which nest one inside the next.
	// loop bounds their labels, stacked in a column beside the outermost
	// loop: the widest label by the sum of their heights. Positioning keeps
	// room for both.
	loops int
	loop  domain.Size
}

// lgraph is the layered working graph: nodes bucketed by rank, with up/down
// adjacency and a routing chain per edge.
type lgraph struct {
	layers [][]*lnode
	ups    map[*lnode][]*lnode // neighbors one rank up
	downs  map[*lnode][]*lnode // neighbors one rank down
	chains map[*domain.Edge][]*lnode
	// loopIdx is a self-loop's nesting depth on its node, 0 for the innermost.
	loopIdx map[*domain.Edge]int

	// cluster maps a node to the subgraph it belongs to, empty when it is
	// outside every subgraph. Ordering keeps a cluster's members together.
	cluster map[*lnode]string
}

// buildLGraph buckets nodes by rank and inserts dummies along edges that span
// multiple ranks. Self-edges keep a two-element chain and are routed specially.
//
// A labelled edge's middle dummy takes the size of its label, so ranking gaps
// and cross spacing make room for the text. Compute doubles the ranks of any
// graph with a labelled edge, so every such edge has a middle rank.
func buildLGraph(g *domain.Graph, ranks map[string]int, opts Options) *lgraph {
	maxRank := 0
	for _, r := range ranks {
		maxRank = max(maxRank, r)
	}
	lg := &lgraph{
		layers:  make([][]*lnode, maxRank+1),
		ups:     map[*lnode][]*lnode{},
		downs:   map[*lnode][]*lnode{},
		chains:  map[*domain.Edge][]*lnode{},
		loopIdx: map[*domain.Edge]int{},
		cluster: map[*lnode]string{},
	}
	nodeCluster := clusterOf(g)
	byID := make(map[string]*lnode, len(g.Nodes))
	for _, n := range g.Nodes {
		r := ranks[n.ID]
		ln := &lnode{real: n, rank: r, w: n.Size.W, h: n.Size.H}
		lg.layers[r] = append(lg.layers[r], ln)
		byID[n.ID] = ln
		if c := nodeCluster[n.ID]; c != "" {
			lg.cluster[ln] = c
		}
	}
	for _, e := range g.Edges {
		from, to := byID[e.From], byID[e.To]
		if from == nil || to == nil {
			continue
		}
		if e.From == e.To {
			lg.addLoop(e, from, opts)
		}
		// A dummy joins the cluster only when both ends share one, so a
		// long edge crossing a subgraph does not drag the box open.
		dummyCluster := ""
		if c := nodeCluster[e.From]; c != "" && c == nodeCluster[e.To] {
			dummyCluster = c
		}
		lg.chains[e] = lg.addChain(e, from, to, dummyCluster, opts)
	}
	lg.renumber()
	return lg
}

// clusterOf maps each node ID to the key of the subgraph that holds it.
func clusterOf(g *domain.Graph) map[string]string {
	nodeCluster := map[string]string{}
	for _, sg := range g.Subgraphs {
		key := sg.ID
		if key == "" {
			key = sg.Title
		}
		for _, id := range sg.NodeIDs {
			nodeCluster[id] = key
		}
	}
	return nodeCluster
}

// addLoop numbers the self-loop e on its node and grows the room the node
// keeps for loop labels.
func (lg *lgraph) addLoop(e *domain.Edge, ln *lnode, opts Options) {
	lg.loopIdx[e] = ln.loops
	ln.loops++
	if e.Label != "" {
		sz := labelSize(e.Label, opts.face(), opts.FontSize)
		ln.loop.W = math.Max(ln.loop.W, sz.W)
		ln.loop.H += sz.H
	}
}

// addChain links from to to, through one dummy per rank between them, and
// returns the chain of nodes the edge passes. The dummy at the middle rank
// of a labelled edge takes the size of the label.
func (lg *lgraph) addChain(e *domain.Edge, from, to *lnode, dummyCluster string, opts Options) []*lnode {
	chain := []*lnode{from}
	if to.rank <= from.rank+1 {
		if to.rank > from.rank {
			lg.link(from, to)
		}
		return append(chain, to)
	}
	mid := -1
	if e.Label != "" {
		mid = from.rank + (to.rank-from.rank)/2
	}
	prev := from
	for r := from.rank + 1; r < to.rank; r++ {
		d := &lnode{rank: r, w: 1}
		if r == mid {
			sz := labelSize(e.Label, opts.face(), opts.FontSize)
			d.w, d.h, d.label = sz.W, sz.H, e
		}
		if dummyCluster != "" {
			lg.cluster[d] = dummyCluster
		}
		lg.layers[r] = append(lg.layers[r], d)
		lg.link(prev, d)
		chain = append(chain, d)
		prev = d
	}
	lg.link(prev, to)
	return append(chain, to)
}

// link records an adjacency where a is one rank above b.
func (lg *lgraph) link(a, b *lnode) {
	lg.downs[a] = append(lg.downs[a], b)
	lg.ups[b] = append(lg.ups[b], a)
}

// renumber sets each node's pos to its index within its rank.
func (lg *lgraph) renumber() {
	for _, layer := range lg.layers {
		for i, ln := range layer {
			ln.pos = i
		}
	}
}

// reduceCrossings reorders nodes within each rank using the median heuristic,
// alternating downward and upward sweeps to lower edge crossings.
func reduceCrossings(lg *lgraph) {
	for iter := range 6 {
		if iter%2 == 0 {
			for r := 1; r < len(lg.layers); r++ {
				sortByMedian(lg.layers[r], lg.ups)
				groupByCluster(lg.layers[r], lg.cluster)
			}
		} else {
			for r := len(lg.layers) - 2; r >= 0; r-- {
				sortByMedian(lg.layers[r], lg.downs)
				groupByCluster(lg.layers[r], lg.cluster)
			}
		}
		lg.renumber()
	}
}

// sortByMedian orders a layer by the median position of each node's neighbors
// in the adjacent (already-ordered) rank. Nodes with no neighbors keep their
// current relative position.
func sortByMedian(layer []*lnode, adj map[*lnode][]*lnode) {
	med := make(map[*lnode]float64, len(layer))
	for i, ln := range layer {
		ns := adj[ln]
		if len(ns) == 0 {
			med[ln] = float64(i) // fixed: keep place
			continue
		}
		ps := make([]float64, len(ns))
		for j, nb := range ns {
			ps[j] = float64(nb.pos)
		}
		slices.Sort(ps)
		med[ln] = medianOf(ps)
	}
	slices.SortStableFunc(layer, func(a, b *lnode) int { return cmp.Compare(med[a], med[b]) })
	for i, ln := range layer {
		ln.pos = i
	}
}

func medianOf(sorted []float64) float64 {
	n := len(sorted)
	if n == 0 {
		return 0
	}
	if n%2 == 1 {
		return sorted[n/2]
	}
	return (sorted[n/2-1] + sorted[n/2]) / 2
}

// groupByCluster reorders a layer so the members of one subgraph sit next to
// each other, keeping their relative order. Each cluster is placed at the
// average position of its members, so the pass does not undo the crossing
// reduction it follows.
//
// Without it the ordering step is blind to subgraphs: members interleave with
// outside nodes, and the boxes drawn around them overlap.
func groupByCluster(layer []*lnode, cluster map[*lnode]string) {
	if len(layer) < 2 {
		return
	}
	type group struct {
		members []*lnode
		sum     float64
	}
	var groups []*group
	byKey := map[string]*group{}
	clustered := false
	for i, ln := range layer {
		key := cluster[ln]
		if key == "" {
			// An unclustered node keeps its own place.
			groups = append(groups, &group{members: []*lnode{ln}, sum: float64(i)})
			continue
		}
		clustered = true
		gr, ok := byKey[key]
		if !ok {
			gr = &group{}
			byKey[key] = gr
			groups = append(groups, gr)
		}
		gr.members = append(gr.members, ln)
		gr.sum += float64(i)
	}
	if !clustered {
		return
	}
	slices.SortStableFunc(groups, func(a, b *group) int {
		return cmp.Compare(a.sum/float64(len(a.members)), b.sum/float64(len(b.members)))
	})
	at := 0
	for _, gr := range groups {
		for _, ln := range gr.members {
			layer[at] = ln
			at++
		}
	}
	for i, ln := range layer {
		ln.pos = i
	}
}
