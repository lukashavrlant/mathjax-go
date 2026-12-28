// Copyright 2017-2022 The MathJax Consortium
// SPDX-License-Identifier: Apache-2.0
//
// Upraveno pro matweb: místo samotného SVG vrací celý <mjx-container> i s přístupným MathML
// a glyfy, které jsou na stránce společné. Všechny úpravy proti původnímu portu popisuje MATWEB.md.

// Package mathjax vykresluje TeX jako MathJax 3.2.2 (SVG, fontCache: 'global') bez JavaScriptu.
package mathjax

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/d2lang/mathjax-go/internal/mml"
	"github.com/d2lang/mathjax-go/internal/pipeline"
	"github.com/d2lang/mathjax-go/internal/svg"
	"github.com/d2lang/mathjax-go/internal/tex"
)

// Glyph je tvar znaku sdílený všemi vzorci stránky.
type Glyph = svg.Glyph

// Formula je vykreslený vzorec.
type Formula struct {
	HTML   string  // celý <mjx-container>
	Glyphs []Glyph // použité glyfy v pořadí prvního použití
}

var (
	compiler   = tex.NewCompiler()
	typesetter = svg.NewTypesetter()
)

// Render vykreslí vzorec, display znamená vzorec na samostatném řádku. Vzorec s chybou vrátí chybu.
func Render(source string, display bool) (Formula, error) {
	root, err := compiler.Compile(source, display)
	if err != nil {
		return Formula{}, err
	}
	if root == nil {
		return Formula{}, errors.New("prázdný vzorec")
	}
	for _, node := range root.Find("merror") {
		message, _ := node.Attributes.GetExplicit("data-mjx-error")
		return Formula{}, fmt.Errorf("chyba ve vzorci: %v", message)
	}
	options := pipeline.DefaultOptions()
	options.Display = display
	element, glyphs, err := typesetter.Typeset(root, options)
	if err != nil {
		return Formula{}, err
	}
	element.SetAttr("aria-hidden", "true")

	var b strings.Builder
	b.WriteString(`<mjx-container class="MathJax" jax="SVG"`)
	inline := "inline"
	if display {
		b.WriteString(` display="true"`)
		inline = "block"
	}
	b.WriteString(` style="`)
	if width := element.Style("min-width"); width != "" && element.Attr("width") == "100%" {
		b.WriteString("min-width: " + width + "; ")
	}
	b.WriteString(`position: relative;">`)
	element.Write(&b)
	b.WriteString(`<mjx-assistive-mml unselectable="on" display="` + inline + `">`)
	mml.Serialize(&b, root)
	b.WriteString(`</mjx-assistive-mml></mjx-container>`)
	// Vzorec zůstává v paměti do konce buildu, proto bez rezervy, kterou si Builder nechává.
	return Formula{HTML: strings.Clone(b.String()), Glyphs: slices.Clip(glyphs)}, nil
}
