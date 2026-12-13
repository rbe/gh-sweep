// id: ADR-0004

package project

import "testing"

func TestParse(t *testing.T) {
	p, err := Parse("acme/widgets")
	if err != nil {
		t.Fatal(err)
	}
	if p.Owner != "acme" || p.Name != "widgets" || p.NWO != "acme/widgets" || p.APIHost != "" {
		t.Fatalf("%+v", p)
	}
	p, err = Parse("github.com/acme/widgets")
	if err != nil || p.NWO != "acme/widgets" || p.APIHost != "" {
		t.Fatalf("github.com: %+v %v", p, err)
	}
	p, err = Parse("ghe.example.com/acme/widgets.git")
	if err != nil || p.APIHost != "ghe.example.com" || p.NWO != "ghe.example.com/acme/widgets" {
		t.Fatalf("enterprise: %+v %v", p, err)
	}
	if _, err := Parse("not a repo"); err == nil {
		t.Fatal("expected error")
	}
}

func TestParseAllDropsRepeatedRepository(t *testing.T) {
	list, err := ParseAll([]string{"acme/widgets", "github.com/acme/widgets", "other/lib"})
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 || list[0].NWO != "acme/widgets" || list[1].NWO != "other/lib" {
		t.Fatalf("%+v", list)
	}
	if _, err := ParseAll([]string{"acme/widgets", "bad"}); err == nil {
		t.Fatal("expected error")
	}
}

func TestMarkDeadTakesTheItemOutOfTheCounters(t *testing.T) {
	p := Project{Items: []Item{
		{Kind: Artifact, ID: "1", Name: "dist", Size: 10},
		{Kind: Artifact, ID: "2", Name: "dist", Size: 20, Expired: true},
		{Kind: Cache, ID: "3", Name: "node", Size: 5},
	}}
	p.RebuildGroups()
	for i := range p.Items {
		p.MarkDead(i)
		p.MarkDead(i)
	}
	if p.ArtN != 0 || p.ExpN != 0 || p.CacheN != 0 || p.ArtBytes != 0 || p.ExpBytes != 0 || p.CacheBytes != 0 {
		t.Fatalf("%+v", p)
	}
	again := p
	again.Recompute()
	if again.ArtN != p.ArtN || again.CacheBytes != p.CacheBytes {
		t.Fatalf("counters differ from Recompute: %+v", again)
	}
}
