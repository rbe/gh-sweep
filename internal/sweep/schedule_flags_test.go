// id: ADR-0022

package sweep

import (
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func TestScheduleWriteFlagsAreTheWriteFlagsOfTheProgram(t *testing.T) {
	data, err := os.ReadFile("../../scripts/schedule.sh")
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`(?m)^write_flags="([^"]*)"$`).FindStringSubmatch(string(data))
	if m == nil {
		t.Fatal("scripts/schedule.sh has no write_flags line")
	}
	var want []string
	for _, a := range All() {
		if !a.ReadOnly {
			want = append(want, strings.TrimPrefix(a.Flag, "--"))
		}
	}
	got := strings.Fields(m[1])
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Fatalf("script %v\nprogram %v", got, want)
	}
}
