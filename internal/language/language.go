package language

import (
	"fmt"
	"strings"
)

var current = Default

func Set(lang string) {
	switch strings.ToLower(strings.TrimSpace(lang)) {
	case "en":
		current = En
	case "ja":
		current = Ja
	default:
		current = Default
	}
}

func T(key string, args ...any) string {
	s, ok := current[key]
	if !ok {
		s, ok = Default[key]
	}
	if !ok {
		return key
	}
	if len(args) > 0 {
		return fmt.Sprintf(s, args...)
	}
	return s
}
