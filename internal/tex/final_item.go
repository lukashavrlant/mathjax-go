// Copyright 2017-2022 The MathJax Consortium
// SPDX-License-Identifier: Apache-2.0
// Based on Stack.Push and BaseItems.PositionItem.
package tex

import "github.com/d2lang/mathjax-go/internal/mml"

// presentNodes drops the empty slots.
func presentNodes(nodes []*mml.Node) []*mml.Node {
	items := make([]*mml.Node, 0, len(nodes))
	for _, n := range nodes {
		if n != nil {
			items = append(items, n)
		}
	}
	return items
}

func (item *positionItem) applyFinal(incoming *mml.Node) []*mml.Node {
	if item.left != nil {
		// Horizontal Position replays the identical incoming MmlItem.
		return []*mml.Node{item.left, incoming, item.right}
	}
	// Vertical Position creates a new item around mpadded; no item properties
	// are copied from the consumed incoming item.
	return presentNodes(item.apply(incoming))
}
