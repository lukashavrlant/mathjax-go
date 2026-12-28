// Copyright 2017-2022 The MathJax Consortium
// SPDX-License-Identifier: Apache-2.0
package tex

import "github.com/d2lang/mathjax-go/internal/mml"

// commandResult carries one invocation's stack item.
// Neither lives in shared parseState or escapes a genuine child parser.
type commandResult struct {
	nodes          []*mml.Node
	namedFunction  bool
	notItem        bool
	nonscriptItem  bool
	dotsItem       *pendingDots
	positionItem   *positionItem
	cellItem       *cellItem
	environmentEnd *environmentEndItem
	casesLeft      *environmentEndItem
}

// A Cases Begin is pushed after its left argument is read, before its body.
// This invocation-local action lets the current recipient observe that push.
func (p *parser) commandEventWithCasesBegin(name string, onBegin func() error) (result commandResult, err error) {
	beforeBegin := p.commandCasesBegin
	p.commandCasesBegin = onBegin
	namedFunction, notItem := p.commandNamedFunction, p.commandNot
	nonscript := p.commandNonscript
	dotsItem, position := p.commandDots, p.commandPosition
	cell := p.commandCell
	environmentEnd := p.commandEnvironmentEnd
	casesLeft := p.commandCasesLeft
	p.commandNamedFunction, p.commandNot = false, false
	p.commandNonscript = false
	p.commandDots, p.commandPosition = nil, nil
	p.commandCell = nil
	p.commandEnvironmentEnd = nil
	p.commandCasesLeft = nil
	defer func() {
		p.commandCasesBegin = beforeBegin
		p.commandNamedFunction, p.commandNot = namedFunction, notItem
		p.commandNonscript = nonscript
		p.commandDots, p.commandPosition = dotsItem, position
		p.commandCell = cell
		p.commandEnvironmentEnd = environmentEnd
		p.commandCasesLeft = casesLeft
	}()
	result.nodes, err = p.commandNodes(name)
	result.namedFunction, result.notItem = p.commandNamedFunction, p.commandNot
	result.nonscriptItem = p.commandNonscript
	result.dotsItem, result.positionItem = p.commandDots, p.commandPosition
	result.cellItem = p.commandCell
	result.environmentEnd = p.commandEnvironmentEnd
	result.casesLeft = p.commandCasesLeft
	return result, err
}
