package sweep

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/rbe/gh-sweep/internal/project"
)

// FilterSpec describes one filter once, for the command line flag, the help
// text, and the form of the action screen.
type FilterSpec struct {
	Name string
	// Arg is the placeholder of the value in the help text. It is empty
	// for a flag that takes no value.
	Arg string
	// Label names the filter for a reader of the action screen.
	Label string
	// Help is the line of the command line help. A second line follows
	// a line break.
	Help string
	// Default is the value that the filter has when nobody gives one.
	Default string
	set     func(f *project.Filter, value string) error
}

var filterSpecs = []FilterSpec{
	{Name: "older-than", Arg: "n", Label: "older than, in days",
		Help: "only entries more than n days old",
		set: func(f *project.Filter, value string) error {
			days, err := strconv.Atoi(value)
			if err != nil || days < 1 {
				return fmt.Errorf("give a number of days of 1 or more")
			}
			f.OlderThan = days
			return nil
		}},
	{Name: "branch", Arg: "name", Label: "branch",
		Help: "only workflow runs or caches of this branch",
		set:  func(f *project.Filter, value string) error { f.Branch = value; return nil }},
	{Name: "status", Arg: "value", Label: "run status or conclusion, such as failure",
		Help: "only workflow runs with this status or conclusion, such as failure",
		set:  func(f *project.Filter, value string) error { f.Status = value; return nil }},
	{Name: "key-prefix", Arg: "text", Label: "cache key starts with",
		Help: "only caches whose key starts with this text",
		set:  func(f *project.Filter, value string) error { f.KeyPrefix = value; return nil }},
	{Name: "keep", Arg: "n", Label: "keep the newest",
		Help: "keep the newest n releases, package versions, or deployments of each environment,\n" +
			"or with a -clean flag the newest n artifacts of each name and image versions",
		set: func(f *project.Filter, value string) error {
			n, err := strconv.Atoi(value)
			if err != nil || n < 0 {
				return fmt.Errorf("give a number of 0 or more")
			}
			f.Keep = n
			return nil
		}},
	{Name: "untagged", Label: "only untagged versions: yes or no",
		Help: "only package versions with no tag",
		set: func(f *project.Filter, value string) error {
			switch value {
			case "yes":
				f.Untagged = true
			case "no":
				f.Untagged = false
			default:
				return fmt.Errorf("give yes or no")
			}
			return nil
		}},
	{Name: "package", Arg: "name", Label: "package name",
		Help: "the package of -delete-package-versions",
		set:  func(f *project.Filter, value string) error { f.Package = value; return nil }},
	{Name: "package-type", Arg: "type", Label: "package type", Default: "container",
		Help: "container (the default), npm, maven, rubygems, docker, or nuget",
		set:  func(f *project.Filter, value string) error { f.PackageType = value; return nil }},
}

// Filters are the filters of the write flags, in the order of the help text.
func Filters() []FilterSpec {
	return append([]FilterSpec(nil), filterSpecs...)
}

// FilterByName gives the filter of the flag name.
func FilterByName(name string) (FilterSpec, bool) {
	for _, s := range filterSpecs {
		if s.Name == name {
			return s, true
		}
	}
	return FilterSpec{}, false
}

// HelpLines write the filter section of the command line help, one flag for
// each filter, with the text of each filter aligned at the same column.
func HelpLines(indent string) string {
	const width = 21
	var b strings.Builder
	for _, s := range filterSpecs {
		flag := "-" + s.Name
		if s.Arg != "" {
			flag += " " + s.Arg
		}
		pad := strings.Repeat(" ", max(width-len(flag), 1))
		hanging := strings.Repeat(" ", 2+width)
		b.WriteString(indent + flag + pad + strings.ReplaceAll(s.Help, "\n", "\n"+hanging) + "\n")
	}
	return b.String()
}

// FieldLabel names a field of the form of the action screen: a filter or
// the value of a settings action.
func FieldLabel(name string) string {
	if label, ok := SettingLabels[name]; ok {
		return label
	}
	if s, ok := FilterByName(name); ok {
		return s.Label
	}
	return ""
}

// FieldDefault is the value that a field of the form starts with.
func FieldDefault(name string) string {
	if name == "retention-days" {
		return strconv.Itoa(project.Prefs().RetentionDays)
	}
	if s, ok := FilterByName(name); ok {
		return s.Default
	}
	return ""
}

// SetFilter parses the value of one filter into f. The command line and
// the action screen use it, so both refuse the same values.
func SetFilter(f *project.Filter, name, value string) error {
	s, ok := FilterByName(name)
	if !ok {
		return fmt.Errorf("--%s is not a filter", name)
	}
	return s.set(f, value)
}
