// Copyright (c) 2009-2022 The MathJax Consortium
// SPDX-License-Identifier: Apache-2.0
// Go translation of base/BaseMethods.Entry (MathJax 3.2.2).

package tex

import (
	"strings"

	"github.com/d2lang/mathjax-go/internal/mml"
)

// Entry scans the second cases column as text before ordinary TeX tokenization.
// In particular, percent is literal here, and a row command ends the scan even
// inside braces. close records the first complete group for the \text exception.
func matrixCasesTextEnd(source string, start int) (end, close int, err error) {
	braces, close := 0, -1
	i := start
	for i < len(source) {
		switch source[i] {
		case '{':
			braces++
			i++
		case '}':
			if braces == 0 {
				return i, close, nil
			}
			braces--
			if braces == 0 && close < 0 {
				close = i - start
			}
			i++
		case '&':
			if braces == 0 {
				return i, close, texError("ExtraAlignTab", "Extra alignment tab in \\cases text")
			}
			i++
		case '\\':
			rest := source[i:]
			if strings.HasPrefix(rest, `\\`) || strings.HasPrefix(rest, `\cr`) && len(rest) > 3 && !isASCIILetter(rune(rest[3])) {
				return i, close, nil
			}
			i += 2
		default:
			i++
		}
	}
	return len(source), close, nil
}

// BaseMethods.Entry reads a cases text column before returning to Parse. The
// raw scanner intentionally recognizes only the source's literal CR spellings.
func (p *parser) prepareMatrixCasesText() ([]*mml.Node, error) {
	// The captured environment has an implicit end token. The scanner's
	// trailing non-letter keeps a final literal \cr recognizable as in the
	// original uncut program, without placing that sentinel in math input.
	end, close, err := matrixCasesTextEnd(p.source+"}", p.pos)
	if err != nil {
		return nil, err
	}
	if end > len(p.source) {
		end = len(p.source)
	}
	raw := p.source[p.pos:end]
	leading := strings.TrimLeftFunc(raw, internalTextSpace)
	if strings.HasPrefix(leading, `\text`) && len(leading) > 5 && !isASCIILetter(rune(leading[5])) &&
		close == len(strings.TrimRightFunc(raw, internalTextSpace))-1 {
		return nil, nil
	}
	p.pos = end
	text := strings.TrimFunc(raw, internalTextSpace)
	if strings.HasSuffix(text, `\`) && strings.HasSuffix(raw, " ") {
		text += " "
	}
	return p.internalMath(text, "", true)
}
