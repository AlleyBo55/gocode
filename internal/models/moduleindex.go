package models

import (
	"fmt"
	"strings"
)

// ModuleIndex is the shared lookup structure behind the command and tool
// registries: the module slice plus a case-insensitive name index. Both
// registries used to spell out the index build, the name lookup, the
// query/limit search and the Markdown index rendering separately, so a
// change to any of them had to be made (and remembered) twice.
type ModuleIndex struct {
	modules []PortingModule
	index   map[string]*PortingModule
}

// NewModuleIndex indexes modules by lower-cased name. If two modules share
// a name case-insensitively, the later one wins the lookup, matching the
// registries' previous hand-written index builds.
func NewModuleIndex(modules []PortingModule) ModuleIndex {
	idx := make(map[string]*PortingModule, len(modules))
	for i := range modules {
		idx[strings.ToLower(modules[i].Name)] = &modules[i]
	}
	return ModuleIndex{modules: modules, index: idx}
}

// Modules returns the indexed modules in registry order.
func (m *ModuleIndex) Modules() []PortingModule {
	return m.modules
}

// Get returns the module matching name (case-insensitive), or an error
// wrapping notFound.
func (m *ModuleIndex) Get(name string, notFound error) (*PortingModule, error) {
	mod, ok := m.index[strings.ToLower(name)]
	if !ok {
		return nil, fmt.Errorf("%w: %s", notFound, name)
	}
	return mod, nil
}

// Find returns modules whose name or source_hint contain query
// (case-insensitive), limited to at most limit results. If limit <= 0, all
// matches are returned. An empty query returns a copy of every module (or
// of the first limit modules).
func (m *ModuleIndex) Find(query string, limit int) []PortingModule {
	if query == "" {
		if limit > 0 && limit < len(m.modules) {
			result := make([]PortingModule, limit)
			copy(result, m.modules[:limit])
			return result
		}
		result := make([]PortingModule, len(m.modules))
		copy(result, m.modules)
		return result
	}

	q := strings.ToLower(query)
	var results []PortingModule
	for _, mod := range m.modules {
		if limit > 0 && len(results) >= limit {
			break
		}
		if strings.Contains(strings.ToLower(mod.Name), q) ||
			strings.Contains(strings.ToLower(mod.SourceHint), q) {
			results = append(results, mod)
		}
	}
	return results
}

// RenderIndex returns a Markdown-formatted index of the modules matching
// query, headed by heading and showing emptyMessage when nothing matches.
// limit controls the max number of entries (0 = unlimited).
func (m *ModuleIndex) RenderIndex(heading, emptyMessage string, limit int, query string) string {
	mods := m.Find(query, limit)

	var sb strings.Builder
	sb.WriteString(heading)
	if len(mods) == 0 {
		sb.WriteString(emptyMessage)
		return sb.String()
	}

	for _, mod := range mods {
		sb.WriteString(fmt.Sprintf("- **%s** — %s (source: %s)\n", mod.Name, mod.Responsibility, mod.SourceHint))
	}
	return sb.String()
}
