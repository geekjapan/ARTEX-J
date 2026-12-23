package server

import (
	"sort"
	"strings"
	"sync"

	"github.com/Autumn-27/artex/config"
)

// errCatalogPrefixes lists the catalog keys that end in ": " (a fixed lead-in
// followed by a lower-layer detail), longest first.
var errCatalogPrefixes = sync.OnceValue(func() []string {
	var out []string
	for k := range errCatalog {
		if strings.HasSuffix(k, ": ") {
			out = append(out, k)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if len(out[i]) != len(out[j]) {
			return len(out[i]) > len(out[j])
		}
		return out[i] < out[j]
	})
	return out
})

// trMsg translates a server message into the active language. A message that
// is not in the catalog as a whole but starts with a catalog key ending in
// ": " gets that lead-in translated and keeps its detail as is.
func trMsg(message string) string {
	lang := config.ActiveLanguage()
	if m, ok := errCatalog[message]; ok {
		if v := m[lang]; v != "" {
			return v
		}
		return message
	}
	if lang == "" || lang == "en" {
		return message
	}
	for _, p := range errCatalogPrefixes() {
		if strings.HasPrefix(message, p) {
			if v := errCatalog[p][lang]; v != "" {
				return v + message[len(p):]
			}
			return message
		}
	}
	return message
}

// logT translates an operator-facing console log template (config.T) so server
// log.Printf sites can wrap a template without each file importing config.
func logT(message string) string { return config.T(message) }

// loadOutputLanguage resolves the user-facing output language from the source of
// truth: the runtime setting (settings table) over config.Language() (ARTEX_LANG >
// config file > en). Call it only to (re)fill the cache; it does a DB query and a
// config file read.
func (s *Server) loadOutputLanguage() string {
	if s.m != nil && s.m.pg != nil {
		if v, ok, _ := s.m.pg.GetSetting(settingOutputLanguage); ok {
			if nv := config.NormalizeLanguage(v); nv != "" {
				return nv
			}
		}
	}
	return config.Language()
}

// outputLanguage returns the cached output language, resolving it on first use.
func (s *Server) outputLanguage() string {
	if v, ok := s.outputLang.Load().(string); ok && v != "" {
		return v
	}
	v := s.loadOutputLanguage()
	s.outputLang.Store(v)
	return v
}
