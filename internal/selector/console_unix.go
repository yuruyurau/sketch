//go:build unix

package selector

func ensureUTF8Console() func() {
	return func() {}
}
