package detector

import (
	"context"
	"fmt"
	"sync"

	"github.com/MatthewSH/pdq"
)

type Detector struct {
	mu        sync.RWMutex
	tree      *bkTree
	threshold int
	loader    func(ctx context.Context) ([]pdq.Hash256, error)
}

func New(threshold int, loader func(ctx context.Context) ([]pdq.Hash256, error)) *Detector {
	return &Detector{
		tree:      newBKTree(),
		threshold: threshold,
		loader:    loader,
	}
}

func (d *Detector) Add(hash pdq.Hash256) {
	if hash.IsZero() {
		return
	}

	d.mu.Lock()
	defer d.mu.Unlock()

	d.tree.insert(hash)
}

func (d *Detector) Match(hash pdq.Hash256) (result *MatchResult, found bool) {
	if hash.IsZero() {
		return
	}

	d.mu.RLock()
	defer d.mu.RUnlock()

	return d.tree.nearest(hash, d.threshold)
}

func (d *Detector) Reload(ctx context.Context) error {
	if d.loader == nil {
		return fmt.Errorf("detector: no loader provided")
	}

	hashes, err := d.loader(ctx)
	if err != nil {
		return fmt.Errorf("detector: failed to load hashes: %w", err)
	}

	fresh := newBKTree()
	for _, hash := range hashes {
		fresh.insert(hash)
	}

	d.mu.Lock()
	d.tree = fresh
	d.mu.Unlock()

	return nil
}
