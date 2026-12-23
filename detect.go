package mermaid

import "strings"

// kind identifies a Mermaid diagram type.
type kind int

const (
	kindUnknown kind = iota
	kindFlowchart
	kindSequence
	kindPie
	kindClass
	kindState
	kindER
	kindJourney
	kindQuadrant
	kindGit
	kindTimeline
	kindMindmap
	kindGantt
	kindC4
	kindRequirement
	kindSankey
	kindXYChart
	kindBlock
	kindKanban
	kindPacket
	kindRadar
	kindTreemap
	kindArchitecture
	kindZenUML

	// kindEnd marks the end of the list; keep it last.
	kindEnd
)

// detectKind inspects the first non-empty, non-comment line and maps its
// leading keyword to a diagram kind. Detection is case-insensitive on the
// keyword so "sequenceDiagram" and "flowchart" match regardless of casing.
func detectKind(src string) kind {
	for raw := range strings.SplitSeq(src, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "%%") {
			continue
		}
		word := strings.TrimRight(strings.ToLower(firstField(line)), ":")
		if strings.HasPrefix(word, "c4") {
			return kindC4
		}
		return headerKinds()[word]
	}
	return kindUnknown
}

// headerKinds maps each diagram header keyword, in lower case, to its kind.
func headerKinds() map[string]kind {
	return map[string]kind{
		"graph":              kindFlowchart,
		"flowchart":          kindFlowchart,
		"sequencediagram":    kindSequence,
		"pie":                kindPie,
		"classdiagram":       kindClass,
		"statediagram":       kindState,
		"statediagram-v2":    kindState,
		"erdiagram":          kindER,
		"journey":            kindJourney,
		"quadrantchart":      kindQuadrant,
		"gitgraph":           kindGit,
		"timeline":           kindTimeline,
		"mindmap":            kindMindmap,
		"gantt":              kindGantt,
		"requirementdiagram": kindRequirement,
		"sankey-beta":        kindSankey,
		"sankey":             kindSankey,
		"xychart-beta":       kindXYChart,
		"xychart":            kindXYChart,
		"block-beta":         kindBlock,
		"block":              kindBlock,
		"kanban":             kindKanban,
		"packet-beta":        kindPacket,
		"packet":             kindPacket,
		"radar-beta":         kindRadar,
		"radar":              kindRadar,
		"treemap-beta":       kindTreemap,
		"architecture":       kindArchitecture,
		"architecture-beta":  kindArchitecture,
		"zenuml":             kindZenUML,
		"treemap":            kindTreemap,
	}
}

func firstField(s string) string {
	if i := strings.IndexAny(s, " \t"); i >= 0 {
		return s[:i]
	}
	return s
}
