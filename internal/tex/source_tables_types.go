// Copyright 2017-2022 The MathJax Consortium
// SPDX-License-Identifier: Apache-2.0
// Go declarative registration model derived from MathJax 3.2.2 SymbolMap.ts
// and Configuration.ts. This file contains data only; parser integration lives
// elsewhere.

package tex

type mjSourceMapKind string

const (
	mjSourceCharacterMap   mjSourceMapKind = "CharacterMap"
	mjSourceCommandMap     mjSourceMapKind = "CommandMap"
	mjSourceDelimiterMap   mjSourceMapKind = "DelimiterMap"
	mjSourceEnvironmentMap mjSourceMapKind = "EnvironmentMap"
	mjSourceMacroMap       mjSourceMapKind = "MacroMap"
	mjSourceRegExpMap      mjSourceMapKind = "RegExpMap"
)

// mjSourceObject preserves JavaScript object property order. Values are
// strings, float64s, bools, nil, mjSourceList, or nested mjSourceObjects.
type mjSourceObject []mjSourceProperty

type mjSourceProperty struct {
	Name  string
	Value any
}

// mjSourceList preserves array order. Explicit JavaScript null is nil; omitted
// array elements and undefined use the distinct mjUndefined sentinel.
type mjSourceList []any

type mjSourceEntry struct {
	Name  string
	Value any
}

// mjSourceMap is one CharacterMap, CommandMap, DelimiterMap, EnvironmentMap,
// MacroMap, or RegExpMap constructor from the upstream source.
type mjSourceMap struct {
	Name     string
	Kind     mjSourceMapKind
	Source   string
	Line     int
	Parser   string
	Methods  string
	Pattern  string
	Flags    string
	Entries  []mjSourceEntry
	Dynamic  bool
	Priority int
}

// mjSourceInfinity represents JavaScript Infinity in command payloads.
type mjSourceInfinity int8

const mjPositiveInfinity mjSourceInfinity = 1

type mjSourceUndefined int8

const mjUndefined mjSourceUndefined = 1
