// Package menusearch matches Portuguese menu labels without changing identifiers.
package menusearch

import "strings"

var accents = strings.NewReplacer("á", "a", "à", "a", "ã", "a", "â", "a", "é", "e", "ê", "e", "í", "i", "ó", "o", "ô", "o", "õ", "o", "ú", "u", "ü", "u", "ç", "c")

func fold(s string) string { return accents.Replace(strings.ToLower(s)) }

func Matches(label, query string) bool {
	label = fold(label)
	for _, word := range strings.Fields(fold(query)) {
		if !strings.Contains(label, word) {
			return false
		}
	}
	return true
}
