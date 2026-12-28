// Copyright 2017-2022 The MathJax Consortium
// SPDX-License-Identifier: Apache-2.0
// This file is a Go translation and modification of MathJax 3.2.2 behavior.

// Package ordered provides deterministic insertion-ordered string maps. They
// model the object-key and DOM-attribute ordering observable in MathJax 3.2.2.
package ordered

import (
	"cmp"
	"slices"
	"strconv"
	"strings"
)

// Map is an insertion-ordered map with string keys. Updating a key preserves
// its original position; deleting and reinserting it appends it at the end.
// The zero value is ready for use.
//
// Attribute sets hold a few entries, so a linear search beats a hash table and
// makes Clone a single copy.
type Map[V any] struct {
	entries []entry[V]
}

type entry[V any] struct {
	key   string
	value V
}

// New returns an empty map.
func New[V any]() *Map[V] { return &Map[V]{} }

func (m *Map[V]) index(key string) int {
	if m != nil {
		for i := range m.entries {
			if m.entries[i].key == key {
				return i
			}
		}
	}
	return -1
}

// Len returns the number of entries.
func (m *Map[V]) Len() int {
	if m == nil {
		return 0
	}
	return len(m.entries)
}

// Has reports whether key is present.
func (m *Map[V]) Has(key string) bool { return m.index(key) >= 0 }

// Get returns the value and whether key is present.
func (m *Map[V]) Get(key string) (V, bool) {
	if i := m.index(key); i >= 0 {
		return m.entries[i].value, true
	}
	var zero V
	return zero, false
}

// Set inserts or updates key.
func (m *Map[V]) Set(key string, value V) {
	if i := m.index(key); i >= 0 {
		m.entries[i].value = value
		return
	}
	m.entries = append(m.entries, entry[V]{key, value})
}

// Delete removes key and reports whether it was present.
func (m *Map[V]) Delete(key string) bool {
	i := m.index(key)
	if i < 0 {
		return false
	}
	m.entries = slices.Delete(m.entries, i, i+1)
	return true
}

// Keys returns a copy of the keys in insertion order.
func (m *Map[V]) Keys() []string {
	if m.Len() == 0 {
		return nil
	}
	keys := make([]string, len(m.entries))
	for i := range m.entries {
		keys[i] = m.entries[i].key
	}
	return keys
}

// JavaScriptKeys returns keys in Object.keys order: canonical array indices
// first in numeric order, then the remaining keys in insertion order.
// Keys and Range retain insertion order for DOM attributes and other callers.
func (m *Map[V]) JavaScriptKeys() []string {
	var indices, other []string
	for _, key := range m.Keys() {
		value, err := strconv.ParseUint(key, 10, 32)
		if err == nil && value < 1<<32-1 && strconv.FormatUint(value, 10) == key {
			indices = append(indices, key)
		} else {
			other = append(other, key)
		}
	}
	// Canonical indices order numerically by length, then by digits.
	slices.SortFunc(indices, func(a, b string) int { return cmp.Or(len(a)-len(b), strings.Compare(a, b)) })
	return append(indices, other...)
}

// Range calls yield in insertion order until it returns false. The map may be
// changed during the iteration, entries added meanwhile are not visited.
func (m *Map[V]) Range(yield func(key string, value V) bool) {
	if m == nil {
		return
	}
	for _, e := range m.entries {
		if !yield(e.key, e.value) {
			return
		}
	}
}

// Clone returns an independent shallow copy.
func (m *Map[V]) Clone() *Map[V] {
	if m == nil {
		return New[V]()
	}
	return &Map[V]{slices.Clone(m.entries)}
}
