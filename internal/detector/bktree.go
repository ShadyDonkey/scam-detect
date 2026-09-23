package detector

import (
	"github.com/MatthewSH/pdq"
)

type node struct {
	hash     pdq.Hash256
	children map[int]*node
}

type bkTree struct {
	root  *node
	count int
}

type MatchResult struct {
	Hash     pdq.Hash256
	Distance int
}

func newBKTree() *bkTree {
	return &bkTree{
		root:  nil,
		count: 0,
	}
}

func (t *bkTree) insert(hash pdq.Hash256) {
	if t.root == nil {
		t.root = &node{
			hash: hash,
		}
		t.count++

		return
	}

	cur := t.root
	for {
		d := cur.hash.Distance(hash)
		if d == 0 {
			return
		}

		if cur.children == nil {
			cur.children = make(map[int]*node)
		}

		child, ok := cur.children[d]
		if !ok {
			cur.children[d] = &node{
				hash: hash,
			}
			t.count++
			return
		}

		cur = child
	}
}

func (t *bkTree) within(target pdq.Hash256, threshold int) (results []MatchResult) {
	if t.root == nil {
		return nil
	}

	var visit func(n *node)

	visit = func(n *node) {
		d := n.hash.Distance(target)

		if d <= threshold {
			results = append(
				results, MatchResult{
					Hash:     n.hash,
					Distance: d,
				},
			)
		}

		lo := d - threshold
		hi := d + threshold

		for dist, child := range n.children {
			if dist >= lo && dist <= hi {
				visit(child)
			}
		}
	}

	visit(t.root)

	return results
}

func (t *bkTree) nearest(target pdq.Hash256, threshold int) (nearest *MatchResult, found bool) {
	if t.root == nil {
		return nil, false
	}

	var visit func(n *node)
	visit = func(n *node) {
		d := n.hash.Distance(target)

		if d <= threshold && (!found || d < nearest.Distance) {
			nearest = &MatchResult{
				Hash:     n.hash,
				Distance: d,
			}
			found = true
		}

		bound := threshold
		if found {
			bound = nearest.Distance
		}

		lo := d - bound
		hi := d + bound

		for dist, child := range n.children {
			if dist >= lo && dist <= hi {
				visit(child)
			}
		}
	}

	visit(t.root)

	return nearest, found
}
