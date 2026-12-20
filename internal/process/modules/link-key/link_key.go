package linkkey

func (l *LinkKey) Generate() string {
	l.mu.Lock()
	defer l.mu.Unlock()

	for {
		linkKey := GenerateRandomString()
		if _, ok := l.seen[linkKey]; !ok {
			l.seen[linkKey] = struct{}{}
			return linkKey
		}
	}

}
