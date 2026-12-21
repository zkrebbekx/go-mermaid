package layout

import "github.com/zkrebbekx/go-mermaid/internal/domain"

// positionLG assigns coordinates in rank space: pc is the center along the
// rank (primary) axis, cross is the coordinate along the order (cross) axis.
// The cross axis is aligned with a barycenter heuristic so parents sit over
// their children and edges run as straight as possible. Returns the total
// primary extent. Mapping to screen x/y (and direction flips) happens later.
func positionLG(lg *lgraph, dir domain.Direction, opts Options) float64 {
	ax := axisOf(dir)
	primary := stackRanks(lg, ax, opts)

	// Cross axis: initial left pack, then barycenter sweeps.
	for _, layer := range lg.layers {
		var c float64
		for _, ln := range layer {
			ln.cross = c + crossSize(ln, ax)/2
			c = ln.cross + crossAfter(ln, ax) + opts.NodeSep
		}
	}
	for iter := range 8 {
		if iter%2 == 0 {
			for r := 1; r < len(lg.layers); r++ {
				alignRank(lg.layers[r], lg.ups, ax, opts)
			}
			continue
		}
		for r := len(lg.layers) - 2; r >= 0; r-- {
			alignRank(lg.layers[r], lg.downs, ax, opts)
		}
	}

	normalizeCross(lg, ax)
	return primary
}

// stackRanks sets pc, the primary coordinate, of every node, centring each
// node in the band of its rank. It returns the total primary extent.
func stackRanks(lg *lgraph, ax axis, opts Options) float64 {
	var primary float64
	for _, layer := range lg.layers {
		var band float64
		for _, ln := range layer {
			band = max(band, primarySize(ln, ax), loopExtent(ln, ax))
		}
		for _, ln := range layer {
			ln.pc = primary + band/2
		}
		primary += band + opts.RankSep
	}
	if primary > 0 {
		primary -= opts.RankSep // drop trailing gap
	}
	return primary
}

// loopExtent is the room along the primary axis that the self-loop label
// column of ln needs. The column can be taller (TD) or wider (LR) than the
// node itself.
func loopExtent(ln *lnode, ax axis) float64 {
	if ax == axisVertical {
		return ln.loop.H
	}
	return ln.loop.W
}

// alignRank pulls each node toward the average cross of its neighbors, then
// resolves overlaps while preserving the rank's order.
func alignRank(layer []*lnode, adj map[*lnode][]*lnode, ax axis, opts Options) {
	for _, ln := range layer {
		ns := adj[ln]
		if len(ns) == 0 {
			continue
		}
		var sum float64
		for _, nb := range ns {
			sum += nb.cross
		}
		ln.cross = sum / float64(len(ns))
	}
	// Resolve overlaps both ways and average. A one-way push leaves a crowded
	// group lopsided: two dummies that want the same spot end up right of it,
	// and the node they share follows them out of line.
	sep := func(i int) float64 {
		return crossAfter(layer[i-1], ax) + opts.NodeSep + crossSize(layer[i], ax)/2
	}
	fwd := make([]float64, len(layer))
	bwd := make([]float64, len(layer))
	for i, ln := range layer {
		fwd[i], bwd[i] = ln.cross, ln.cross
	}
	for i := 1; i < len(layer); i++ {
		fwd[i] = max(fwd[i], fwd[i-1]+sep(i))
	}
	for i := len(layer) - 2; i >= 0; i-- {
		bwd[i] = min(bwd[i], bwd[i+1]-sep(i+1))
	}
	for i, ln := range layer {
		ln.cross = (fwd[i] + bwd[i]) / 2
	}
}

// normalizeCross shifts all nodes so the left-most box edge is at 0.
func normalizeCross(lg *lgraph, ax axis) {
	minLeft := 0.0
	first := true
	for _, layer := range lg.layers {
		for _, ln := range layer {
			left := ln.cross - crossSize(ln, ax)/2
			if first || left < minLeft {
				minLeft, first = left, false
			}
		}
	}
	if minLeft == 0 {
		return
	}
	for _, layer := range lg.layers {
		for _, ln := range layer {
			ln.cross -= minLeft
		}
	}
}

func crossSize(ln *lnode, ax axis) float64 {
	if ax == axisVertical {
		return ln.w
	}
	return ln.h
}

// crossAfter is the room a node needs past its cross center: half its box,
// plus its self-loops and their labels, which sit on that side. A lone
// unlabelled loop fits in NodeSep and reserves nothing.
func crossAfter(ln *lnode, ax axis) float64 {
	after := crossSize(ln, ax) / 2
	if ln.loops > 1 || ln.loop.W > 0 {
		after += loopReach(ln.loops)
	}
	if ln.loop.W > 0 {
		after += labelGap
		if ax == axisVertical {
			after += ln.loop.W
		} else {
			after += ln.loop.H
		}
	}
	return after
}

func primarySize(ln *lnode, ax axis) float64 {
	if ax == axisVertical {
		return ln.h
	}
	return ln.w
}
