package linkkey

import "sync"

type LinkKey struct {
	seen map[string]struct{}
	mu   sync.Mutex
}

func New() *LinkKey {
	return &LinkKey{
		seen: make(map[string]struct{}),
	}
}
