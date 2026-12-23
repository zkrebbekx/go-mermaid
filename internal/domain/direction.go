package domain

// DirectionOf returns the direction that s names (TB, TD, BT, LR or RL), or
// TopBottom for TB, TD and any other text.
func DirectionOf(s string) Direction {
	switch s {
	case "BT":
		return BottomTop
	case "LR":
		return LeftRight
	case "RL":
		return RightLeft
	default:
		return TopBottom
	}
}
