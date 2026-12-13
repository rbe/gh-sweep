package project

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// DeletionLogName is the file name of the deletion log. The file stands in
// the folder of the preferences file.
const DeletionLogName = "deletions.jsonl"

// Deletion is one entry that gh-sweep deleted. Bytes is 0 when the size is
// not known.
type Deletion struct {
	Repository string
	Kind       string
	Name       string
	ID         string
	Bytes      int64
}

// deletionLine is one line of the deletion log. It holds no token and no
// data of a person beyond the repository and the name of the entry.
type deletionLine struct {
	Time       string `json:"time"`
	Repository string `json:"repository"`
	Kind       string `json:"kind"`
	Name       string `json:"name"`
	ID         string `json:"id"`
	Bytes      int64  `json:"bytes,omitempty"`
	Source     string `json:"source"`
}

// DeletionLogPath is the deletion log that belongs to the preferences file
// at preferencesPath: the file deletions.jsonl in the same folder. An empty
// preferencesPath gives an empty path, which means no log.
func DeletionLogPath(preferencesPath string) string {
	if preferencesPath == "" {
		return ""
	}
	return filepath.Join(filepath.Dir(preferencesPath), DeletionLogName)
}

// DeletionLog appends one JSON line for each deleted entry. A nil log
// records nothing. The preference deletion_log_days says how many days a
// line stays, and 0 turns the log off. The first write of a run drops the
// lines that are older. After a failed write the log writes nothing more
// and keeps the first error for Err.
type DeletionLog struct {
	path string
	now  func() time.Time
	mu   sync.Mutex
	open bool
	err  error
}

// NewDeletionLog gives the log of the file at path, or nil when path is
// empty.
func NewDeletionLog(path string) *DeletionLog {
	if path == "" {
		return nil
	}
	return &DeletionLog{path: path, now: time.Now}
}

// Err is the first error of a write, or nil.
func (l *DeletionLog) Err() error {
	if l == nil {
		return nil
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.err
}

// Path is the file of the log.
func (l *DeletionLog) Path() string {
	if l == nil {
		return ""
	}
	return l.path
}

// Record appends the line of one deleted entry. The source is the flag
// that deleted it, or "checklist".
func (l *DeletionLog) Record(source string, d Deletion) {
	if l == nil {
		return
	}
	days := Prefs().DeletionLogDays
	if days == 0 {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.err != nil {
		return
	}
	now := l.now().UTC()
	if !l.open {
		if l.err = l.prepare(now.AddDate(0, 0, -days)); l.err != nil {
			return
		}
		l.open = true
	}
	l.err = l.append(deletionLine{
		Time: now.Format(time.RFC3339), Repository: d.Repository, Kind: d.Kind,
		Name: d.Name, ID: d.ID, Bytes: d.Bytes, Source: source,
	})
}

// prepare creates the folder and drops each line older than the cutoff.
// A line that it cannot read stays.
func (l *DeletionLog) prepare(cutoff time.Time) error {
	if err := os.MkdirAll(filepath.Dir(l.path), 0o700); err != nil {
		return err
	}
	data, err := os.ReadFile(l.path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var kept bytes.Buffer
	dropped := false
	scan := bufio.NewScanner(bytes.NewReader(data))
	scan.Buffer(nil, 1<<20)
	for scan.Scan() {
		if olderThan(scan.Bytes(), cutoff) {
			dropped = true
			continue
		}
		kept.Write(scan.Bytes())
		kept.WriteByte('\n')
	}
	if err := scan.Err(); err != nil {
		return err
	}
	if !dropped {
		return nil
	}
	tmp := l.path + ".tmp"
	if err := os.WriteFile(tmp, kept.Bytes(), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, l.path)
}

// olderThan is true when the line has a time before the cutoff.
func olderThan(line []byte, cutoff time.Time) bool {
	var l deletionLine
	if json.Unmarshal(line, &l) != nil {
		return false
	}
	t, err := time.Parse(time.RFC3339, l.Time)
	return err == nil && t.Before(cutoff)
}

// append writes one line to the end of the file, mode 0600.
func (l *DeletionLog) append(line deletionLine) error {
	data, err := json.Marshal(line)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(l.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	if _, err := f.Write(append(data, '\n')); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
