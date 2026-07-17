package migrate

import (
	"io/fs"
	"sort"
	"strings"
)

type Migration struct {
	Name string
	SQL  string
}

// Pending devuelve las migraciones no aplicadas, en orden lexicográfico.
func Pending(all []Migration, applied []string) []Migration {
	done := make(map[string]bool, len(applied))
	for _, a := range applied {
		done[a] = true
	}
	out := make([]Migration, 0, len(all))
	for _, m := range all {
		if !done[m.Name] {
			out = append(out, m)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// LoadDir lee los .sql de fsys ordenados por nombre.
func LoadDir(fsys fs.FS) ([]Migration, error) {
	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return nil, err
	}
	var out []Migration
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".sql") {
			continue
		}
		data, err := fs.ReadFile(fsys, e.Name())
		if err != nil {
			return nil, err
		}
		out = append(out, Migration{Name: e.Name(), SQL: string(data)})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}
