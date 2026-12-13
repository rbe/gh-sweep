package ui

import (
	"fmt"
	"time"

	"github.com/rbe/gh-sweep/internal/format"
	"github.com/rbe/gh-sweep/internal/project"
)

// confirmGroup is one line of the groups on the confirm screen: the entries
// of one project.DeleteGroup, and whether the person skips them.
type confirmGroup struct {
	group project.DeleteGroup
	count int
	bytes int64
	skip  bool
}

// groupsOf counts the items by delete group, in the order of the confirm
// screen. A group with no item is left out.
func groupsOf(items []project.Item, now time.Time) []confirmGroup {
	counts := map[project.DeleteGroup]*confirmGroup{}
	for _, it := range items {
		g := project.DeleteGroupOf(it, now)
		if counts[g] == nil {
			counts[g] = &confirmGroup{group: g}
		}
		counts[g].count++
		counts[g].bytes += it.Size
	}
	var out []confirmGroup
	for _, g := range project.DeleteGroups {
		if c := counts[g]; c != nil {
			out = append(out, *c)
		}
	}
	return out
}

// kept gives the number and the bytes of the entries in the groups that the
// person confirms.
func (c confirmState) kept() (int, int64) {
	var n int
	var bytes int64
	for _, g := range c.groups {
		if !g.skip {
			n += g.count
			bytes += g.bytes
		}
	}
	return n, bytes
}

// skips tells whether the person skipped the group of the item.
func (c confirmState) skips(it project.Item, now time.Time) bool {
	g := project.DeleteGroupOf(it, now)
	for _, cg := range c.groups {
		if cg.group == g {
			return cg.skip
		}
	}
	return false
}

// moveGroup moves the cursor of the group list by one line, up or down.
func (m *model) moveGroup(delta int) {
	n := len(m.confirm.groups)
	if n == 0 {
		return
	}
	m.confirm.cursor = (m.confirm.cursor + delta + n) % n
}

// toggleGroup skips the group under the cursor, or confirms it again, and
// checks the typed confirmation again for the groups that stay.
func (m *model) toggleGroup() {
	if len(m.confirm.groups) == 0 {
		return
	}
	g := &m.confirm.groups[m.confirm.cursor]
	g.skip = !g.skip
	m.refreshStrict()
}

// refreshStrict decides again whether the delete needs the typed
// confirmation. Several repositories always need it. For one repository the
// preferences decide from the groups that the person confirms.
func (m *model) refreshStrict() {
	n, bytes := m.confirm.kept()
	strict := m.confirm.repos > 1 || project.Prefs().NeedsTypedConfirm(n, bytes)
	if strict && !m.confirm.strict {
		m.input = newInput(m.confirm.token)
	}
	m.confirm.strict = strict
}

// clearSkipped unchecks each entry of a skipped group, in every repository
// that the delete reaches, so the list does not show it as selected.
func (m *model) clearSkipped() {
	now := format.Now()
	for pi := range m.projects {
		if !m.reaches(pi) {
			continue
		}
		items := m.projects[pi].Items
		for ii := range items {
			if m.confirm.skips(items[ii], now) {
				items[ii].On = false
			}
		}
	}
}

// reaches tells whether the confirmed delete takes entries of project pi.
func (m model) reaches(pi int) bool {
	if m.confirm.scope == "projects" {
		return m.projects[pi].On
	}
	return pi == m.open
}

// groupLines draws one line for each group: the cursor, the mark, the
// title, the count, the size, and the word delete or skip, so the state
// does not depend on colour.
func (m model) groupLines() []string {
	lines := make([]string, 0, len(m.confirm.groups))
	for i, g := range m.confirm.groups {
		mark, word := "[x]", "delete"
		if g.skip {
			mark, word = "[ ]", "skip"
		}
		text := fmt.Sprintf("%s %-38s %6d  %10s  %s", mark, g.group.Title(), g.count, format.HumanSize(g.bytes), word)
		line := pointer(i == m.confirm.cursor) + format.Fit(text, m.width-3)
		if g.skip {
			line = pointer(i == m.confirm.cursor) + dimStyle.Render(format.Fit(text, m.width-3))
		}
		lines = append(lines, line)
	}
	return lines
}

// liveItems gives the items that a delete can take: the items that are not
// dead, and with onlyChecked set, the items that are checked.
func liveItems(items []project.Item, onlyChecked bool) []project.Item {
	var out []project.Item
	for _, it := range items {
		if it.Dead || (onlyChecked && !it.On) {
			continue
		}
		out = append(out, it)
	}
	return out
}

// repositoryLine is the line of one repository on the confirm screen: its
// artifacts, its caches, and their size, for the checked entries.
func repositoryLine(p project.Project, bytes int64) string {
	_, _, arts, caches := p.Selected()
	return fmt.Sprintf("  %s    %d artifacts    %d caches    %s", p.NWO, arts, caches, format.HumanSize(bytes))
}
