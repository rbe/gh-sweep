package ui

import (
	"fmt"
	"slices"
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
	groups := make([]confirmGroup, len(project.DeleteGroups))
	for i, g := range project.DeleteGroups {
		groups[i].group = g
	}
	for _, it := range items {
		g := &groups[project.DeleteGroupOf(it, now)]
		g.count++
		g.bytes += it.Size
	}
	return slices.DeleteFunc(groups, func(g confirmGroup) bool { return g.count == 0 })
}

// total gives the number of the entries in every group, skipped or not.
func (c confirmState) total() int {
	var n int
	for _, g := range c.groups {
		n += g.count
	}
	return n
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

// nothingKept tells whether the person skipped every group, and says so in the
// status line.
func (m *model) nothingKept() bool {
	if n, _ := m.confirm.kept(); n > 0 {
		return false
	}
	m.status = "Every group is skipped. Nothing to delete"
	return true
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

// refreshStrict decides whether the delete needs the typed confirmation, and
// gives it an empty input when it starts to need one. Several repositories
// always need it. For one repository the preferences decide from the groups
// that the person confirms.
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
		text = format.Fit(text, m.width-3)
		if g.skip {
			text = dimStyle.Render(text)
		}
		lines = append(lines, pointer(i == m.confirm.cursor)+text)
	}
	return lines
}

// takes tells whether a delete can take the item: it is not dead, and with
// onlyChecked set, it is checked.
func takes(it project.Item, onlyChecked bool) bool {
	return !it.Dead && (it.On || !onlyChecked)
}

// liveItems gives the items that a delete can take.
func liveItems(items []project.Item, onlyChecked bool) []project.Item {
	var out []project.Item
	for _, it := range items {
		if takes(it, onlyChecked) {
			out = append(out, it)
		}
	}
	return out
}

// repositoryLine is the line of one repository on the confirm screen: its
// artifacts, its caches, and their size.
func repositoryLine(nwo string, arts, caches int, bytes int64) string {
	return fmt.Sprintf("  %s    %d artifacts    %d caches    %s", nwo, arts, caches, format.HumanSize(bytes))
}
