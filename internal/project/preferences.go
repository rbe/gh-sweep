package project

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"sync"
)

// Preferences are the values a person can change in the checklist: the
// limits of an old and a large artifact, the count of the advice, the
// defaults of the prompts and of the retention form, and the limits of the
// typed confirmation, the minutes of one image build, the numbers of
// workers and tries of a run, and the days that the deletion log keeps a
// line.
type Preferences struct {
	OldArtifactDays       int   `json:"old_artifact_days"`
	LargeArtifactBytes    int64 `json:"large_artifact_bytes"`
	AdviceTopRepositories int   `json:"advice_top_repositories"`
	KeepNewest            int   `json:"keep_newest"`
	RetentionDays         int   `json:"retention_days"`
	ConfirmEntries        int   `json:"confirm_entries"`
	ConfirmBytes          int64 `json:"confirm_bytes"`
	ImageBuildMinutes     int   `json:"image_build_minutes"`
	ScanWorkers           int   `json:"scan_workers"`
	DeleteWorkers         int   `json:"delete_workers"`
	RetryAttempts         int   `json:"retry_attempts"`
	RetryMaxWaitSeconds   int   `json:"retry_max_wait_seconds"`
	DeletionLogDays       int   `json:"deletion_log_days"`
}

// DefaultPreferences are the values before a person changes one.
func DefaultPreferences() Preferences {
	return Preferences{
		OldArtifactDays:       5,
		LargeArtifactBytes:    50 << 20,
		AdviceTopRepositories: 3,
		KeepNewest:            3,
		RetentionDays:         90,
		ConfirmEntries:        20,
		ConfirmBytes:          1 << 30,
		ImageBuildMinutes:     10,
		ScanWorkers:           8,
		DeleteWorkers:         3,
		RetryAttempts:         6,
		RetryMaxWaitSeconds:   16,
		DeletionLogDays:       90,
	}
}

// current holds the preferences in force. UsePreferences sets it, and
// Prefs reads it.
var current = DefaultPreferences()

// currentLock guards current, because a scan and a delete read it from
// several goroutines while the preferences screen may write it.
var currentLock sync.RWMutex

// Prefs gives the preferences in force.
func Prefs() Preferences {
	currentLock.RLock()
	defer currentLock.RUnlock()
	return current
}

// UsePreferences puts the preferences in force after it checks them.
func UsePreferences(p Preferences) error {
	if err := p.Check(); err != nil {
		return err
	}
	currentLock.Lock()
	current = p
	currentLock.Unlock()
	return nil
}

// NeedsTypedConfirm tells whether a deletion of the entries and the bytes
// asks the person to type the confirmation.
func (p Preferences) NeedsTypedConfirm(entries int, bytes int64) bool {
	return entries > p.ConfirmEntries || bytes >= p.ConfirmBytes
}

// PreferenceField is one value of Preferences as the checklist shows it:
// its key in the file, its label, and its text.
type PreferenceField struct {
	Key   string
	Label string
	Text  string
}

// preferenceSpec is one value of Preferences: its key in the file, its
// label, its range, and the field that holds it. A count is a whole
// number, and a size is a number of bytes. Exactly one of them is set.
type preferenceSpec struct {
	key, label string
	min, max   int64
	count      func(*Preferences) *int
	size       func(*Preferences) *int64
}

// preferenceSpecs are the values of Preferences in the order the checklist
// shows them.
var preferenceSpecs = []preferenceSpec{
	{key: "old_artifact_days", label: "old artifact, days", min: 1, max: 400,
		count: func(p *Preferences) *int { return &p.OldArtifactDays }},
	{key: "large_artifact_bytes", label: "large artifact, size", min: 1, max: 1 << 40,
		size: func(p *Preferences) *int64 { return &p.LargeArtifactBytes }},
	{key: "advice_top_repositories", label: "advice, repositories", min: 1, max: 50,
		count: func(p *Preferences) *int { return &p.AdviceTopRepositories }},
	{key: "keep_newest", label: "keep newest (t)", min: 1, max: 1000,
		count: func(p *Preferences) *int { return &p.KeepNewest }},
	{key: "retention_days", label: "retention, days", min: 1, max: 400,
		count: func(p *Preferences) *int { return &p.RetentionDays }},
	{key: "image_build_minutes", label: "image build, minutes", min: 1, max: 1440,
		count: func(p *Preferences) *int { return &p.ImageBuildMinutes }},
	{key: "scan_workers", label: "scan, repositories at once", min: 1, max: 32,
		count: func(p *Preferences) *int { return &p.ScanWorkers }},
	{key: "delete_workers", label: "delete, entries at once", min: 1, max: 16,
		count: func(p *Preferences) *int { return &p.DeleteWorkers }},
	{key: "retry_attempts", label: "gh calls, tries", min: 1, max: 20,
		count: func(p *Preferences) *int { return &p.RetryAttempts }},
	{key: "retry_max_wait_seconds", label: "gh retry, longest wait, s", min: 1, max: 300,
		count: func(p *Preferences) *int { return &p.RetryMaxWaitSeconds }},
	{key: "deletion_log_days", label: "deletion log, days, 0 off", min: 0, max: 3650,
		count: func(p *Preferences) *int { return &p.DeletionLogDays }},
	{key: "confirm_entries", label: "type to confirm, entries", min: 1, max: 100000,
		count: func(p *Preferences) *int { return &p.ConfirmEntries }},
	{key: "confirm_bytes", label: "type to confirm, size", min: 1, max: 1 << 50,
		size: func(p *Preferences) *int64 { return &p.ConfirmBytes }},
}

// value gives the value of the spec in p.
func (s preferenceSpec) value(p *Preferences) int64 {
	if s.size != nil {
		return *s.size(p)
	}
	return int64(*s.count(p))
}

// text gives the value of the spec in p as text. A size is text such as
// 50MB, which ParseSize reads back.
func (s preferenceSpec) text(p *Preferences) string {
	if s.size != nil {
		return sizeText(*s.size(p))
	}
	return strconv.Itoa(*s.count(p))
}

// read sets the value of the spec in p from text.
func (s preferenceSpec) read(p *Preferences, text string) error {
	if s.size != nil {
		n, err := ParseSize(text)
		if err != nil {
			return fmt.Errorf("%s: %v", s.key, err)
		}
		*s.size(p) = n
		return nil
	}
	n, err := strconv.Atoi(text)
	if err != nil {
		return fmt.Errorf("%s: %q is not a whole number", s.key, text)
	}
	*s.count(p) = n
	return nil
}

// Fields gives the values in a fixed order as text. A size is text such
// as 50MB, which ParseSize reads back.
func (p Preferences) Fields() []PreferenceField {
	fields := make([]PreferenceField, 0, len(preferenceSpecs))
	for _, s := range preferenceSpecs {
		fields = append(fields, PreferenceField{Key: s.key, Label: s.label, Text: s.text(&p)})
	}
	return fields
}

// sizeText is a size without a fraction in the largest unit that fits, so
// that ParseSize reads the same number back.
func sizeText(b int64) string {
	for _, u := range sizeUnits {
		if u.bytes > 1 && b > 0 && b%u.bytes == 0 {
			return fmt.Sprintf("%d%s", b/u.bytes, u.suffix)
		}
	}
	return strconv.FormatInt(b, 10)
}

// WithField gives a copy with the value of the key read from text.
func (p Preferences) WithField(key, text string) (Preferences, error) {
	for _, s := range preferenceSpecs {
		if s.key == key {
			err := s.read(&p, text)
			return p, err
		}
	}
	return p, fmt.Errorf("no preference %q", key)
}

// Check refuses a value outside its range.
func (p Preferences) Check() error {
	for _, s := range preferenceSpecs {
		if v := s.value(&p); v < s.min || v > s.max {
			return fmt.Errorf("%s must be from %d to %d, not %d", s.key, s.min, s.max, v)
		}
	}
	return nil
}

// PreferencesPath is the file of the preferences:
// <user config directory>/gh-sweep/preferences.json.
func PreferencesPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "gh-sweep", "preferences.json"), nil
}

// LoadPreferences reads the file. A missing file gives the defaults. A key
// the file does not name keeps its default. An unknown key, bad JSON, and a
// value out of range are an error that names the file.
func LoadPreferences(path string) (Preferences, error) {
	p := DefaultPreferences()
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return p, nil
	}
	if err != nil {
		return p, err
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&p); err != nil {
		return DefaultPreferences(), fmt.Errorf("%s: %v", path, err)
	}
	if err := p.Check(); err != nil {
		return DefaultPreferences(), fmt.Errorf("%s: %v", path, err)
	}
	return p, nil
}

// SavePreferences writes the file with every key, indented by two spaces,
// with mode 0600 in a directory with mode 0700.
func SavePreferences(path string, p Preferences) error {
	if err := p.Check(); err != nil {
		return err
	}
	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o600)
}
