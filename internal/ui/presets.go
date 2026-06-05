package ui

// presetExpr maps a quick-filter preset name to a filter expression understood
// by tgc.ParseFilter. Returns "" for an unknown name.
func presetExpr(name string) string {
	switch name {
	case "unread":
		return "--unread"
	case "muted":
		return "--muted"
	case "groups":
		return "--type=group"
	case "channels":
		return "--type=channel"
	case "deleted":
		return "--deleted"
	default:
		return ""
	}
}

// applyPreset sets the filter to a preset expression and rebuilds the view.
func (m *Model) applyPreset(name string) {
	expr := presetExpr(name)
	if expr == "" {
		return
	}
	m.commitRange()
	m.filterStr = expr
	m.filter = tgcParse(expr)
	m.cursor, m.top = 0, 0
	m.recomputeView()
	m.status = "preset: " + name + " (" + expr + ")"
}
