package project

import (
	"sort"
	"strings"
	"time"

	"github.com/rbe/gh-sweep/internal/format"
)

// Kind tells an artifact from a cache entry.
type Kind string

const (
	Artifact Kind = "artifact"
	Cache    Kind = "cache"
)

// Item is one artifact or one whole cache entry.
type Item struct {
	Kind    Kind
	ID      string
	Name    string
	Size    int64
	When    time.Time
	Meta    string
	Expired bool
	// Expires is the time GitHub deletes an artifact. It is zero for a cache.
	Expires time.Time
	Run     string
	// Workflow is the name of the workflow that made an artifact. It is
	// empty when the tool did not read it, and "-" when GitHub gave none.
	Workflow string
	On       bool
	Dead     bool
	Group    int
	// blob is the lowercase text that a filter searches. RebuildGroups
	// sets it once, so a search does not build it again for each key.
	blob string
}

// Group is every artifact of one name, or every cache entry of one key.
type Group struct {
	Kind  Kind
	Name  string
	Start int
	Len   int
	Open  bool
	Bytes int64
}

func (it Item) searchBlob() string {
	if it.blob != "" {
		return it.blob
	}
	b := strings.ToLower(it.Name + " " + it.Meta + " " + it.ID + " " + string(it.Kind))
	if it.Expired {
		b += " expired"
	}
	if it.Run != "" && it.Run != "0" {
		b += " " + strings.ToLower(it.Run)
	}
	return b
}

// normalizeFilter gives the text that matchesNormalized searches for.
func normalizeFilter(filter string) string {
	return strings.ToLower(strings.TrimSpace(filter))
}

func (it Item) matchesNormalized(needle string) bool {
	return needle == "" || strings.Contains(it.searchBlob(), needle)
}

func (it Item) Matches(filter string) bool {
	return it.matchesNormalized(normalizeFilter(filter))
}

// MarkDead marks the item i as deleted, clears its check, and takes it out
// of the counters of the repository. A deleted item changes nothing again.
func (p *Project) MarkDead(i int) {
	it := &p.Items[i]
	if it.Dead {
		return
	}
	it.Dead, it.On = true, false
	switch it.Kind {
	case Artifact:
		p.ArtN--
		p.ArtBytes -= it.Size
		if it.Expired {
			p.ExpN--
			p.ExpBytes -= it.Size
		}
	case Cache:
		p.CacheN--
		p.CacheBytes -= it.Size
	}
}

func (p *Project) Recompute() {
	p.ArtN, p.ExpN, p.CacheN = 0, 0, 0
	p.ArtBytes, p.ExpBytes, p.CacheBytes = 0, 0, 0
	for _, it := range p.Items {
		if it.Dead {
			continue
		}
		switch it.Kind {
		case Artifact:
			p.ArtN++
			p.ArtBytes += it.Size
			if it.Expired {
				p.ExpN++
				p.ExpBytes += it.Size
			}
		case Cache:
			p.CacheN++
			p.CacheBytes += it.Size
		}
	}
	p.Scanned = true
}

// rebuildGroups sorts artifacts and caches into name/key groups, largest
// group first. Groups with ten or fewer items start expanded.
func (p *Project) RebuildGroups() {
	open := map[string]bool{}
	for _, g := range p.Groups {
		if g.Open {
			open[groupKey(g.Kind, g.Name)] = true
		}
	}
	arts := filterKind(p.Items, Artifact)
	caches := filterKind(p.Items, Cache)
	expand := len(p.Items) > 0 && len(p.Items) <= 10
	var items []Item
	var groups []Group
	items, groups = appendKind(items, groups, arts, Artifact, expand, open)
	items, groups = appendKind(items, groups, caches, Cache, expand, open)
	p.Items = items
	p.Groups = groups
	p.ArtGroups = nil
	p.CacheGroups = nil
	for i, g := range groups {
		switch g.Kind {
		case Artifact:
			p.ArtGroups = append(p.ArtGroups, i)
		case Cache:
			p.CacheGroups = append(p.CacheGroups, i)
		}
	}
	order := func(idx []int) {
		sort.SliceStable(idx, func(a, b int) bool {
			ga, gb := groups[idx[a]], groups[idx[b]]
			if ga.Bytes != gb.Bytes {
				return ga.Bytes > gb.Bytes
			}
			return ga.Name < gb.Name
		})
	}
	order(p.ArtGroups)
	order(p.CacheGroups)
	p.Recompute()
}

func groupKey(kind Kind, name string) string {
	return string(kind) + "\x00" + name
}

func filterKind(items []Item, kind Kind) []Item {
	var out []Item
	for _, it := range items {
		if it.Kind == kind && !it.Dead {
			out = append(out, it)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Name != out[j].Name {
			return out[i].Name < out[j].Name
		}
		if !out[i].When.Equal(out[j].When) {
			return out[i].When.After(out[j].When)
		}
		return out[i].ID < out[j].ID
	})
	return out
}

func appendKind(items []Item, groups []Group, src []Item, kind Kind, expand bool, open map[string]bool) ([]Item, []Group) {
	for i := 0; i < len(src); {
		j := i + 1
		for j < len(src) && src[j].Name == src[i].Name {
			j++
		}
		g := Group{
			Kind:  kind,
			Name:  src[i].Name,
			Start: len(items),
			Len:   j - i,
			Open:  expand || open[groupKey(kind, src[i].Name)],
		}
		gi := len(groups)
		for k := i; k < j; k++ {
			src[k].Group = gi
			g.Bytes += src[k].Size
			src[k].blob = ""
			src[k].blob = src[k].searchBlob()
			items = append(items, src[k])
		}
		groups = append(groups, g)
		i = j
	}
	return items, groups
}

type RowKind int

const (
	RowSection RowKind = iota
	RowGroup
	RowItem
)

type ViewRow struct {
	Kind RowKind
	Ref  int
}

func (p *Project) Rows(filter string, wantArt, wantCache bool) []ViewRow {
	needle := normalizeFilter(filter)
	live := p.liveCounts(needle)
	var rows []ViewRow
	if wantArt && p.sectionVisible(p.ArtGroups, live) {
		rows = append(rows, ViewRow{Kind: RowSection, Ref: 0})
		rows = append(rows, p.groupRows(p.ArtGroups, needle, live)...)
	}
	if wantCache && p.sectionVisible(p.CacheGroups, live) {
		rows = append(rows, ViewRow{Kind: RowSection, Ref: 1})
		rows = append(rows, p.groupRows(p.CacheGroups, needle, live)...)
	}
	return rows
}

// liveCounts counts, for each group, the items that are not deleted and
// match the filter. Rows reads each count twice, so it counts once.
func (p *Project) liveCounts(needle string) []int {
	live := make([]int, len(p.Groups))
	for gi, g := range p.Groups {
		for i := g.Start; i < g.Start+g.Len; i++ {
			it := p.Items[i]
			if !it.Dead && it.matchesNormalized(needle) {
				live[gi]++
			}
		}
	}
	return live
}

func (p *Project) sectionVisible(groups []int, live []int) bool {
	for _, gi := range groups {
		if live[gi] > 0 {
			return true
		}
	}
	return false
}

func (p *Project) groupRows(idx []int, needle string, live []int) []ViewRow {
	var rows []ViewRow
	for _, gi := range idx {
		if live[gi] == 0 {
			continue
		}
		rows = append(rows, ViewRow{Kind: RowGroup, Ref: gi})
		g := p.Groups[gi]
		if g.Open || needle != "" {
			for i := g.Start; i < g.Start+g.Len; i++ {
				it := p.Items[i]
				if it.Dead || !it.matchesNormalized(needle) {
					continue
				}
				rows = append(rows, ViewRow{Kind: RowItem, Ref: i})
			}
		}
	}
	return rows
}

func (p *Project) StateOf(pred func(Item) bool) (live, on int, bytes int64) {
	for _, it := range p.Items {
		if it.Dead || !pred(it) {
			continue
		}
		live++
		bytes += it.Size
		if it.On {
			on++
		}
	}
	return live, on, bytes
}

func BoxState(live, on int) string {
	if live > 0 && on == live {
		return "all"
	}
	if on > 0 {
		return "some"
	}
	return "none"
}

func (p *Project) ToggleMatching(pred func(Item) bool) {
	live, on, _ := p.StateOf(pred)
	next := true
	if live > 0 && on == live {
		next = false
	}
	for i := range p.Items {
		if p.Items[i].Dead || !pred(p.Items[i]) {
			continue
		}
		p.Items[i].On = next
	}
}

func (p *Project) ToggleItem(i int) {
	if i < 0 || i >= len(p.Items) || p.Items[i].Dead {
		return
	}
	p.Items[i].On = !p.Items[i].On
}

func (p *Project) SelectExpired(filter string) int {
	n := 0
	for i := range p.Items {
		it := &p.Items[i]
		if it.Kind != Artifact || it.Dead || !it.Expired || !it.Matches(filter) {
			continue
		}
		it.On = true
		n++
	}
	return n
}

func (p *Project) SelectOlder(days int, filter string) int {
	if days < 0 {
		days = 0
	}
	cutoff := format.Now().Add(-time.Duration(days) * 24 * time.Hour)
	n := 0
	for i := range p.Items {
		it := &p.Items[i]
		if it.Kind != Artifact || it.Dead || it.When.IsZero() || !it.Matches(filter) {
			continue
		}
		if it.When.After(cutoff) {
			continue
		}
		it.On = true
		n++
	}
	return n
}

// selectExceptNewest clears artifact checks, then selects every artifact
// except the newest keep copies of each name.
func (p *Project) SelectExceptNewest(keep int, filter string) int {
	for i := range p.Items {
		if p.Items[i].Kind == Artifact {
			p.Items[i].On = false
		}
	}
	if keep < 0 {
		keep = 0
	}
	n := 0
	for _, gi := range p.ArtGroups {
		g := p.Groups[gi]
		rank := 0
		for i := g.Start; i < g.Start+g.Len; i++ {
			it := &p.Items[i]
			if it.Dead || !it.Matches(filter) {
				continue
			}
			if rank >= keep {
				it.On = true
				n++
			}
			rank++
		}
	}
	return n
}

func (p *Project) Selected() (n int, bytes int64, arts, caches int) {
	for _, it := range p.Items {
		if it.Dead || !it.On {
			continue
		}
		n++
		bytes += it.Size
		switch it.Kind {
		case Artifact:
			arts++
		case Cache:
			caches++
		}
	}
	return n, bytes, arts, caches
}
