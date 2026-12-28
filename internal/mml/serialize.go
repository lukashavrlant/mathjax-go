// Copyright 2017-2022 The MathJax Consortium
// SPDX-License-Identifier: Apache-2.0
// This file is a Go translation and modification of MathJax 3.2.2.

package mml

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Přístupné MathML (a11y/assistive-mml.js nad SerializedMmlVisitor.js). MathJax ho zapíše s odsazením
// a entitami, odsazení smaže, přečte zpátky a zapíše znovu; tady vzniká rovnou konečná podoba.

var variants = map[string]string{
	"-tex-calligraphic":      "script",
	"-tex-bold-calligraphic": "bold-script",
	"-tex-oldstyle":          "normal",
	"-tex-bold-oldstyle":     "bold",
	"-tex-mathit":            "italic",
}

var (
	operatorName = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9]*$`)
	newlines     = regexp.MustCompile(`\n *`)
	escapeText   = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")
	escapeAttr   = strings.NewReplacer(`"`, "&quot;")
)

// Serialize writes n as MathML.
func Serialize(b *strings.Builder, n *Node) {
	if n == nil {
		return
	}
	switch {
	case n.Kind == "text":
		escapeText.WriteString(b, newlines.ReplaceAllString(n.Text, ""))
		return
	case n.Flags.Inferred:
		for _, child := range n.Children {
			Serialize(b, child)
		}
		return
	}
	kind := n.Kind
	if kind == "TeXAtom" {
		kind = "mrow"
	}
	b.WriteString("<" + kind)
	writeAttributes(b, n)
	b.WriteByte('>')
	for _, child := range n.Children {
		Serialize(b, child)
	}
	b.WriteString("</" + kind + ">")
}

func writeAttributes(b *strings.Builder, n *Node) {
	type attribute struct{ name, value string }
	var list []attribute
	set := func(name, value string) {
		for i := range list {
			if list[i].name == name {
				list[i].value = value
				return
			}
		}
		list = append(list, attribute{name, value})
	}

	if n.Kind == "math" {
		set("xmlns", "http://www.w3.org/1998/Math/MathML")
	}
	if value, ok := n.Attributes.GetExplicit("mathvariant"); ok {
		if name, _ := value.(string); variants[name] != "" {
			set("data-mjx-variant", name)
		}
	}
	if truthy(n, "variantForm") {
		set("data-mjx-alternate", "1")
	}
	if truthy(n, "pseudoscript") {
		set("data-mjx-pseudoscript", "true")
	}
	if value, ok := n.Property("autoOP"); ok && value == false {
		set("data-mjx-auto-op", "false")
	}
	if value, ok := n.Property("scriptalign"); ok && value != "" {
		set("data-mjx-script-align", fmt.Sprint(value))
	}
	if value, ok := n.Property("texClass"); ok {
		if class, ok := texClass(value); ok {
			name := ""
			for _, child := range n.Children {
				name += child.Text
			}
			if !(class == TeXClassOp && n.Kind == "mi" && len(name) > 1 && operatorName.MatchString(name)) {
				if class < 0 {
					set("data-mjx-texclass", "NONE")
				} else {
					set("data-mjx-texclass", TeXClassNames[class])
				}
			}
		}
	}
	if value, ok := n.Property("useHeight"); ok && value == false && truthy(n, "scriptlevel") {
		set("data-mjx-smallmatrix", "true")
	}
	n.Attributes.Explicit().Range(func(name string, value Property) bool {
		text := jsString(value)
		if name == "mathvariant" && variants[text] != "" {
			text = variants[text]
		}
		set(name, text)
		return true
	})
	for _, a := range list {
		if a.name == "id" {
			continue
		}
		b.WriteString(" " + a.name + `="`)
		if a.name == "style" || a.name == "href" || a.name == "src" {
			b.WriteString(a.value)
		} else {
			escapeAttr.WriteString(b, a.value)
		}
		b.WriteByte('"')
	}
}

func texClass(value Property) (TeXClass, bool) {
	switch v := value.(type) {
	case TeXClass:
		return v, true
	case int:
		return TeXClass(v), true
	case float64:
		return TeXClass(v), true
	}
	return 0, false
}

func truthy(n *Node, name string) bool {
	value, ok := n.Property(name)
	if !ok {
		return false
	}
	switch v := value.(type) {
	case nil:
		return false
	case bool:
		return v
	case string:
		return v != ""
	case int:
		return v != 0
	case float64:
		return v != 0
	}
	return true
}

func jsString(value Property) string {
	if number, ok := value.(float64); ok {
		return strconv.FormatFloat(number, 'f', -1, 64)
	}
	return fmt.Sprint(value)
}
