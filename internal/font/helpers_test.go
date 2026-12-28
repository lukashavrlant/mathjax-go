// Copyright 2017-2022 The MathJax Consortium
// SPDX-License-Identifier: Apache-2.0

package font

// Variants returns the canonical variants in MathJax source order.
func Variants() []Variant { return append([]Variant(nil), variants[:]...) }

// LookupExact returns only a source-table entry, without variant inheritance
// or mathematical-alphanumeric remapping.
func LookupExact(variant Variant, codepoint rune) (Glyph, bool) {
	index := variantIndex(variant)
	if index < 0 {
		return Glyph{}, false
	}
	glyph := findGlyph(index, codepoint)
	if glyph < 0 {
		return Glyph{}, false
	}
	path, content := glyphStringsAt(glyph)
	return Glyph{Codepoint: codepoint, Variant: variant, Metrics: glyphMetricsAt(glyph), Path: path, Content: content}, true
}

// ExactGlyphCount returns the number of entries in the upstream source table.
func ExactGlyphCount(variant Variant) int {
	index := variantIndex(variant)
	if index < 0 {
		return 0
	}
	return int(glyphVariantStart[index+1]) - int(glyphVariantStart[index])
}

// DelimiterCount returns the number of entries in the upstream table.
func DelimiterCount() int { return len(delimiterCodepoints) }

// LookupPath is a convenience wrapper for SVG code. The boolean reports glyph
// presence; an empty path is valid for spaces and Content substitutions.
func LookupPath(variant Variant, codepoint rune) (path, content string, ok bool) {
	found, ok := locate(variant, codepoint)
	if !ok || found.glyph < 0 {
		return "", "", ok
	}
	path, content = glyphStringsAt(found.glyph)
	return path, content, true
}
