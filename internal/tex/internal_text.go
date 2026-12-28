// Copyright 2017-2022 The MathJax Consortium
// SPDX-License-Identifier: Apache-2.0
// Go translation of MathJax 3.2.2 ParseUtil.internalText, HBox and the textmacros package.

package tex

import (
	"strings"
	"unicode/utf8"

	"github.com/d2lang/mathjax-go/internal/mml"
)

func (p *parser) hboxCommand(name, font string, levelZero bool) ([]*mml.Node, error) {
	raw, _, err := p.readArgument(name, false)
	if err != nil {
		return nil, err
	}
	return p.internalMath(raw, font, levelZero)
}

// internalMath is textmacros' replacement of ParseUtil.internalMath. A command
// outside the subset used on matweb.cz is an error, never silently dropped.
func (p *parser) internalMath(text, font string, levelZero bool) ([]*mml.Node, error) {
	t := &textParser{tex: p, source: text, font: font}
	if err := t.parse(); err != nil {
		return nil, err
	}
	if levelZero {
		style := node("mstyle", t.nodes...)
		style.Attributes.Set("displaystyle", false)
		style.Attributes.Set("scriptlevel", 0)
		return []*mml.Node{style}, nil
	}
	if len(t.nodes) == 1 {
		return t.nodes, nil
	}
	return []*mml.Node{node("mrow", t.nodes...)}, nil
}

// textParser is TextParser with TextMacrosMethods.
type textParser struct {
	tex    *parser
	source string
	pos    int
	text   strings.Builder
	font   string
	fonts  []string
	nodes  []*mml.Node
}

var textFonts = map[string]string{
	"rm": "normal", "it": "-tex-mathit", "bf": "bold", "sf": "sans-serif", "tt": "monospace",
}

var textFontCommands = map[string]string{
	"textnormal": "rm", "textup": "rm", "textrm": "rm", "textit": "it",
	"textbf": "bf", "textsf": "sf", "texttt": "tt",
}

var textSpacers = map[string]string{
	",": "0.167em", "thinspace": "0.167em", ":": "0.222em", ">": "0.222em", ";": "0.278em",
	"!": "-0.167em", "negthinspace": "-0.167em", "enspace": "0.5em", "quad": "1em", "qquad": "2em",
}

func (t *textParser) saveText() {
	if t.text.Len() == 0 {
		return
	}
	n := internalText(t.text.String(), t.font)
	n.SetProperty(resolvedFontScope, true)
	t.nodes = append(t.nodes, n)
	t.text.Reset()
}

func (t *textParser) next() (rune, bool) {
	if t.pos >= len(t.source) {
		return 0, false
	}
	r, size := utf8.DecodeRuneInString(t.source[t.pos:])
	t.pos += size
	return r, true
}

// command reads a control sequence after its backslash (TexParser.GetCS).
func (t *textParser) command() string {
	start := t.pos
	for t.pos < len(t.source) && (t.source[t.pos]|0x20) >= 'a' && (t.source[t.pos]|0x20) <= 'z' {
		t.pos++
	}
	if t.pos > start {
		name := t.source[start:t.pos]
		if t.pos < len(t.source) && t.source[t.pos] == ' ' {
			t.pos++
		}
		return name
	}
	t.next()
	return t.source[start:t.pos]
}

func (t *textParser) parse() error {
	for {
		r, ok := t.next()
		if !ok {
			t.saveText()
			return nil
		}
		switch r {
		case '\\':
			if err := t.macro(t.command()); err != nil {
				return err
			}
		case '$':
			if err := t.math("$"); err != nil {
				return err
			}
		case '%':
			if end := strings.IndexByte(t.source[t.pos:], '\n'); end >= 0 {
				t.pos += end + 1
			} else {
				t.pos = len(t.source)
			}
		case '^', '_':
			return texError("MathModeOnly", "'%s' allowed only in math mode", string(r))
		case '&', '#':
			return texError("Misplaced", "'%s' can not be used here", string(r))
		case '~', '\u00a0':
			t.text.WriteRune('\u00a0')
		case ' ', '\t', '\r', '\n':
			t.text.WriteByte(' ')
			t.source, t.pos = strings.TrimLeftFunc(t.source[t.pos:], internalTextSpace), 0
		case '{':
			t.fonts = append(t.fonts, t.font)
		case '}':
			if len(t.fonts) == 0 {
				return texError("ExtraCloseMissingOpen", "Extra close brace or missing open brace")
			}
			t.saveText()
			t.font = t.fonts[len(t.fonts)-1]
			t.fonts = t.fonts[:len(t.fonts)-1]
		case '`':
			t.quote('`', "\u2018", "\u201c")
		case '\'':
			t.quote('\'', "\u2019", "\u201d")
		default:
			t.text.WriteRune(r)
		}
	}
}

func (t *textParser) quote(mark byte, single, double string) {
	if t.pos < len(t.source) && t.source[t.pos] == mark {
		t.pos++
		single = double
	}
	t.text.WriteString(single)
}

func (t *textParser) macro(name string) error {
	switch name {
	case "(":
		return t.math("\\(")
	case "$", "_", "%", "{", "}", " ", "&", "#", "\\":
		t.text.WriteString(name)
		return nil
	case "S":
		t.text.WriteRune('§')
		return nil
	case "dagger":
		t.text.WriteRune('†')
		return nil
	}
	if width, ok := textSpacers[name]; ok {
		t.saveText()
		// The mstyle is not a token, so it takes no font from the text.
		space := node("mstyle", setAttributes(node("mspace"), "width", width))
		t.nodes = append(t.nodes, setAttributes(space, "scriptlevel", 0))
		return nil
	}
	if font, ok := textFonts[name]; ok {
		t.saveText()
		t.font = font
		return nil
	}
	if font, ok := textFontCommands[name]; ok {
		sub := &parser{source: t.source, pos: t.pos, state: t.tex.state}
		argument, _, err := sub.readArgument("\\"+name, false)
		if err != nil {
			return err
		}
		t.source, t.pos = "{\\"+font+" "+argument+"}"+t.source[sub.pos:], 0
		return nil
	}
	return texError("UnsupportedTextMacro", "Command '\\%s' is not supported in text", name)
}

// math reads up to the closing delimiter matching open, "$" or "\(".
func (t *textParser) math(open string) error {
	t.saveText()
	start, braces := t.pos, 0
	for {
		end := t.pos
		r, ok := t.next()
		if !ok {
			return texError("MathNotTerminated", "Math-mode is not properly terminated")
		}
		found := ""
		switch r {
		case '\\':
			if t.command() == ")" {
				found = "\\("
			}
		case '$':
			found = "$"
		case '{':
			braces++
		case '}':
			if braces == 0 {
				return texError("ExtraCloseMissingOpen", "Extra close brace or missing open brace")
			}
			braces--
		}
		if found == open && braces == 0 {
			inner, err := t.tex.parseInternalMath(t.source[start:end])
			if err != nil {
				return err
			}
			t.nodes = append(t.nodes, texAtom(inner, mml.TeXClassOrd))
			return nil
		}
	}
}

func internalText(text, font string) *mml.Node {
	if trimmed := strings.TrimLeftFunc(text, internalTextSpace); trimmed != text {
		text = "\u00a0" + trimmed
	}
	if trimmed := strings.TrimRightFunc(text, internalTextSpace); trimmed != text {
		text = trimmed + "\u00a0"
	}
	n := node("mtext", mml.NewText(text))
	if font != "" {
		n.Attributes.Set("mathvariant", font)
	}
	return n
}

// JavaScript whitespace includes BOM and excludes NEL.
func internalTextSpace(r rune) bool {
	return r >= '\t' && r <= '\r' || r == ' ' || r == 0xa0 || r == 0x1680 ||
		r >= 0x2000 && r <= 0x200a || r == 0x2028 || r == 0x2029 ||
		r == 0x202f || r == 0x205f || r == 0x3000 || r == 0xfeff
}

func (p *parser) parseInternalMath(source string) (*mml.Node, error) {
	// The configuration (macros, tags, colors and token factory) is shared,
	// while the source's fresh TexParser has an empty lexical environment and
	// its own expansion count. Nested parsing is synchronous; restore the
	// caller's counter even when the inner parser reports an error.
	count := p.state.macroCount
	p.state.macroCount = 0
	defer func() { p.state.macroCount = count }()
	sub := &parser{source: source, state: p.state, vectorFactory: p.vectorFactory,
		genfracPalette: p.genfracPalette, derivativeChildren: p.derivativeChildren}
	children, _, err := sub.parseRow(0, false)
	if err != nil {
		return nil, err
	}
	result := row(children, true)
	// A deferred enclosing font walk must respect the choices already made
	// in this empty environment, including a token's default variant.
	result.Walk(func(n *mml.Node) bool {
		if n.Flags.Token {
			n.SetProperty(resolvedFontScope, true)
		}
		return true
	})
	return result, nil
}
