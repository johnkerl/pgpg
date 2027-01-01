package parsers

import (
	"fmt"
	"os"
	"strings"
	"sync"

	"github.com/johnkerl/pgpg/go/lib/pkg/asts"
	liblexers "github.com/johnkerl/pgpg/go/lib/pkg/lexers"
	"github.com/johnkerl/pgpg/go/lib/pkg/tokens"
)

type LISPParser struct {
	Trace            *LISPParserTraceHooks
	stashedLookahead *tokens.Token
}

type LISPParserTraceHooks struct {
	OnToken  func(tok *tokens.Token)
	OnAction func(state int, action LISPParserAction, lookahead *tokens.Token)
	OnStack  func(stateStack []int, nodeStack []*asts.ASTNode)
}

func NewLISPParser() *LISPParser { return &LISPParser{} }

// noASTSentinel is used as a placeholder on the node stack when astMode == "noast".
var LISPParserNoASTSentinel = &asts.ASTNode{}

func (parser *LISPParser) Parse(lexer liblexers.AbstractLexer, astMode string) (*asts.AST, error) {
	if lexer == nil {
		return nil, fmt.Errorf("parser: nil lexer")
	}
	actionTable := LISPParserActions()
	gotoTable := LISPParserGotos()
	stateStack := []int{0}
	nodeStack := []*asts.ASTNode{}
	lookahead := lexer.Scan()
	if parser.Trace != nil && parser.Trace.OnToken != nil {
		parser.Trace.OnToken(lookahead)
	}
	for {
		if lookahead == nil {
			return nil, fmt.Errorf("parser: lexer returned nil token")
		}
		if lookahead.Type == tokens.TokenTypeError {
			return nil, fmt.Errorf("lexer error: %s", string(lookahead.Lexeme))
		}
		state := stateStack[len(stateStack)-1]
		action, ok := actionTable[state][lookahead.Type]
		if !ok {
			return nil, fmt.Errorf("parse error: unexpected %s (%q)", lookahead.Type, string(lookahead.Lexeme))
		}
		if parser.Trace != nil && parser.Trace.OnAction != nil {
			parser.Trace.OnAction(state, action, lookahead)
		}
		switch action.Kind {
		case LISPParserActionShift:
			if astMode == "noast" {
				nodeStack = append(nodeStack, LISPParserNoASTSentinel)
			} else {
				nodeStack = append(nodeStack, asts.NewASTNodeTerminal(lookahead, asts.NodeType(lookahead.Type)))
			}
			stateStack = append(stateStack, action.Target)
			lookahead = lexer.Scan()
			if parser.Trace != nil && parser.Trace.OnToken != nil {
				parser.Trace.OnToken(lookahead)
			}
			if parser.Trace != nil && parser.Trace.OnStack != nil {
				parser.Trace.OnStack(stateStack, nodeStack)
			}
		case LISPParserActionReduce:
			prod := LISPParserProductions[action.Target]
			rhsNodes := make([]*asts.ASTNode, prod.rhsCount)
			for i := prod.rhsCount - 1; i >= 0; i-- {
				stateStack = stateStack[:len(stateStack)-1]
				rhsNodes[i] = nodeStack[len(nodeStack)-1]
				nodeStack = nodeStack[:len(nodeStack)-1]
			}
			if astMode == "noast" {
				nodeStack = append(nodeStack, LISPParserNoASTSentinel)
			} else {
				if prod.rhsCount == 0 {
					rhsNodes = []*asts.ASTNode{}
				}
				node := asts.NewASTNode(nil, prod.lhs, rhsNodes)
				nodeStack = append(nodeStack, node)
			}
			state = stateStack[len(stateStack)-1]
			nextState, ok := gotoTable[state][prod.lhs]
			if !ok {
				return nil, fmt.Errorf("parse error: missing goto for %s", prod.lhs)
			}
			stateStack = append(stateStack, nextState)
			if parser.Trace != nil && parser.Trace.OnStack != nil {
				parser.Trace.OnStack(stateStack, nodeStack)
			}
		case LISPParserActionAccept:
			if len(nodeStack) != 1 {
				return nil, fmt.Errorf("parse error: unexpected parse stack size %d", len(nodeStack))
			}
			if parser.Trace != nil && parser.Trace.OnStack != nil {
				parser.Trace.OnStack(stateStack, nodeStack)
			}
			if astMode == "noast" {
				return nil, nil
			}
			return asts.NewAST(nodeStack[0]), nil
		case LISPParserActionAcceptAndYield:
			return nil, fmt.Errorf("parse error: multiple objects; use ParseOne for multi-object input")
		default:
			return nil, fmt.Errorf("parse error: no action")
		}
	}
}

// ParseOne parses one record from the lexer. It is for multi-object input: call in a loop until done.
// Returns (ast, true, nil) on EOF after a record, (ast, false, nil) when more input follows, or (nil, false, err) on error.
func (parser *LISPParser) ParseOne(lexer liblexers.AbstractLexer, astMode string) (*asts.AST, bool, error) {
	if lexer == nil {
		return nil, false, fmt.Errorf("parser: nil lexer")
	}
	actionTable := LISPParserActions()
	gotoTable := LISPParserGotos()
	stateStack := []int{0}
	nodeStack := []*asts.ASTNode{}
	var lookahead *tokens.Token
	if parser.stashedLookahead != nil {
		lookahead = parser.stashedLookahead
		parser.stashedLookahead = nil
	} else {
		lookahead = lexer.Scan()
	}
	if parser.Trace != nil && parser.Trace.OnToken != nil {
		parser.Trace.OnToken(lookahead)
	}
	for {
		if lookahead == nil {
			return nil, false, fmt.Errorf("parser: lexer returned nil token")
		}
		if lookahead.Type == tokens.TokenTypeError {
			return nil, false, fmt.Errorf("lexer error: %s", string(lookahead.Lexeme))
		}
		state := stateStack[len(stateStack)-1]
		action, ok := actionTable[state][lookahead.Type]
		if !ok {
			return nil, false, fmt.Errorf("parse error: unexpected %s (%q)", lookahead.Type, string(lookahead.Lexeme))
		}
		if parser.Trace != nil && parser.Trace.OnAction != nil {
			parser.Trace.OnAction(state, action, lookahead)
		}
		switch action.Kind {
		case LISPParserActionShift:
			if astMode == "noast" {
				nodeStack = append(nodeStack, LISPParserNoASTSentinel)
			} else {
				nodeStack = append(nodeStack, asts.NewASTNodeTerminal(lookahead, asts.NodeType(lookahead.Type)))
			}
			stateStack = append(stateStack, action.Target)
			lookahead = lexer.Scan()
			if parser.Trace != nil && parser.Trace.OnToken != nil {
				parser.Trace.OnToken(lookahead)
			}
			if parser.Trace != nil && parser.Trace.OnStack != nil {
				parser.Trace.OnStack(stateStack, nodeStack)
			}
		case LISPParserActionReduce:
			prod := LISPParserProductions[action.Target]
			rhsNodes := make([]*asts.ASTNode, prod.rhsCount)
			for i := prod.rhsCount - 1; i >= 0; i-- {
				stateStack = stateStack[:len(stateStack)-1]
				rhsNodes[i] = nodeStack[len(nodeStack)-1]
				nodeStack = nodeStack[:len(nodeStack)-1]
			}
			if astMode == "noast" {
				nodeStack = append(nodeStack, LISPParserNoASTSentinel)
			} else {
				if prod.rhsCount == 0 {
					rhsNodes = []*asts.ASTNode{}
				}
				node := asts.NewASTNode(nil, prod.lhs, rhsNodes)
				nodeStack = append(nodeStack, node)
			}
			state = stateStack[len(stateStack)-1]
			nextState, ok := gotoTable[state][prod.lhs]
			if !ok {
				return nil, false, fmt.Errorf("parse error: missing goto for %s", prod.lhs)
			}
			stateStack = append(stateStack, nextState)
			if parser.Trace != nil && parser.Trace.OnStack != nil {
				parser.Trace.OnStack(stateStack, nodeStack)
			}
		case LISPParserActionAccept:
			if len(nodeStack) != 1 {
				return nil, false, fmt.Errorf("parse error: unexpected parse stack size %d", len(nodeStack))
			}
			if parser.Trace != nil && parser.Trace.OnStack != nil {
				parser.Trace.OnStack(stateStack, nodeStack)
			}
			if astMode == "noast" {
				return nil, true, nil
			}
			return asts.NewAST(nodeStack[0]), true, nil
		case LISPParserActionAcceptAndYield:
			if len(nodeStack) != 1 {
				return nil, false, fmt.Errorf("parse error: unexpected parse stack size %d", len(nodeStack))
			}
			if parser.Trace != nil && parser.Trace.OnStack != nil {
				parser.Trace.OnStack(stateStack, nodeStack)
			}
			parser.stashedLookahead = lookahead
			if astMode == "noast" {
				return nil, false, nil
			}
			return asts.NewAST(nodeStack[0]), false, nil
		default:
			return nil, false, fmt.Errorf("parse error: no action")
		}
	}
}

// AttachCLITrace installs tracing hooks for CLI debugging.
func (parser *LISPParser) AttachCLITrace(traceTokens bool, traceStates bool, traceStack bool) {
	if !traceTokens && !traceStates && !traceStack {
		return
	}
	parser.Trace = &LISPParserTraceHooks{
		OnToken: func(tok *tokens.Token) {
			if !traceTokens {
				return
			}
			fmt.Fprintln(os.Stderr, formatLISPParserToken(tok))
		},
		OnAction: func(state int, action LISPParserAction, lookahead *tokens.Token) {
			if !traceStates {
				return
			}
			fmt.Fprintf(os.Stderr, "STATE %d %s on %s(%q)\n",
				state, formatLISPParserAction(action), tokenTypeNameLISPParser(lookahead), tokenLexemeLISPParser(lookahead))
		},
		OnStack: func(stateStack []int, nodeStack []*asts.ASTNode) {
			if !traceStack {
				return
			}
			fmt.Fprintf(os.Stderr, "STACK states=%s nodes=%s\n",
				formatLISPParserIntStack(stateStack), formatLISPParserNodeStack(nodeStack))
		},
	}
}

type LISPParserActionKind int

const (
	LISPParserActionShift LISPParserActionKind = iota
	LISPParserActionReduce
	LISPParserActionAccept
	LISPParserActionAcceptAndYield
)

type LISPParserAction struct {
	Kind   LISPParserActionKind
	Target int
}

func formatLISPParserToken(tok *tokens.Token) string {
	if tok == nil {
		return "TOK <nil>"
	}
	return fmt.Sprintf("TOK type=%s lexeme=%q line=%d col=%d",
		tok.Type, string(tok.Lexeme), tok.Location.LineNumber, tok.Location.ColumnNumber)
}

func tokenTypeNameLISPParser(tok *tokens.Token) string {
	if tok == nil {
		return "<nil>"
	}
	return string(tok.Type)
}

func tokenLexemeLISPParser(tok *tokens.Token) string {
	if tok == nil {
		return ""
	}
	return string(tok.Lexeme)
}

func formatLISPParserIntStack(stack []int) string {
	parts := make([]string, len(stack))
	for i, v := range stack {
		parts[i] = fmt.Sprintf("%d", v)
	}
	return "[" + strings.Join(parts, " ") + "]"
}

func formatLISPParserNodeStack(stack []*asts.ASTNode) string {
	parts := make([]string, len(stack))
	for i, node := range stack {
		if node == nil {
			parts[i] = "<nil>"
			continue
		}
		parts[i] = string(node.Type)
	}
	return "[" + strings.Join(parts, " ") + "]"
}

func formatLISPParserAction(action LISPParserAction) string {
	switch action.Kind {
	case LISPParserActionShift:
		return fmt.Sprintf("shift(%d)", action.Target)
	case LISPParserActionReduce:
		return fmt.Sprintf("reduce(%d)", action.Target)
	case LISPParserActionAccept:
		return "accept"
	case LISPParserActionAcceptAndYield:
		return "accept_and_yield"
	default:
		return "unknown"
	}
}

type LISPParserProduction struct {
	lhs      asts.NodeType
	rhsCount int
}

// The action and goto tables can be large, and Go populates map literals at run time. Building them on
// first use, rather than at package initialization, spares programs which link in this parser but don't
// always use it.

// LISPParserActions returns the action table, which is built on the first call.
var LISPParserActions = sync.OnceValue(func() map[int]map[tokens.TokenType]LISPParserAction {
	return map[int]map[tokens.TokenType]LISPParserAction{
		0: {
			tokens.TokenType("identifier"): {Kind: LISPParserActionShift, Target: 4},
			tokens.TokenType("lparen"):     {Kind: LISPParserActionShift, Target: 5},
		},
		1: {
			tokens.TokenTypeEOF:            {Kind: LISPParserActionReduce, Target: 1},
			tokens.TokenType("identifier"): {Kind: LISPParserActionAcceptAndYield},
			tokens.TokenType("lparen"):     {Kind: LISPParserActionAcceptAndYield},
			tokens.TokenType("rparen"):     {Kind: LISPParserActionAcceptAndYield},
		},
		2: {
			tokens.TokenTypeEOF: {Kind: LISPParserActionReduce, Target: 2},
		},
		3: {
			tokens.TokenTypeEOF:            {Kind: LISPParserActionAccept},
			tokens.TokenType("identifier"): {Kind: LISPParserActionAcceptAndYield},
			tokens.TokenType("lparen"):     {Kind: LISPParserActionAcceptAndYield},
			tokens.TokenType("rparen"):     {Kind: LISPParserActionAcceptAndYield},
		},
		4: {
			tokens.TokenTypeEOF:            {Kind: LISPParserActionReduce, Target: 6},
			tokens.TokenType("identifier"): {Kind: LISPParserActionReduce, Target: 6},
		},
		5: {
			tokens.TokenType("identifier"): {Kind: LISPParserActionShift, Target: 9},
			tokens.TokenType("lparen"):     {Kind: LISPParserActionShift, Target: 10},
		},
		6: {
			tokens.TokenType("identifier"): {Kind: LISPParserActionAcceptAndYield},
			tokens.TokenType("lparen"):     {Kind: LISPParserActionAcceptAndYield},
			tokens.TokenType("rparen"):     {Kind: LISPParserActionAcceptAndYield},
		},
		8: {
			tokens.TokenType("identifier"): {Kind: LISPParserActionShift, Target: 9},
			tokens.TokenType("lparen"):     {Kind: LISPParserActionShift, Target: 10},
			tokens.TokenType("rparen"):     {Kind: LISPParserActionReduce, Target: 3},
		},
		9: {
			tokens.TokenType("identifier"): {Kind: LISPParserActionReduce, Target: 6},
			tokens.TokenType("lparen"):     {Kind: LISPParserActionReduce, Target: 6},
			tokens.TokenType("rparen"):     {Kind: LISPParserActionReduce, Target: 6},
		},
		10: {
			tokens.TokenType("identifier"): {Kind: LISPParserActionShift, Target: 9},
			tokens.TokenType("lparen"):     {Kind: LISPParserActionShift, Target: 10},
		},
		11: {
			tokens.TokenType("identifier"): {Kind: LISPParserActionShift, Target: 9},
			tokens.TokenType("lparen"):     {Kind: LISPParserActionShift, Target: 10},
			tokens.TokenType("rparen"):     {Kind: LISPParserActionReduce, Target: 3},
		},
		12: {
			tokens.TokenType("rparen"): {Kind: LISPParserActionShift, Target: 15},
		},
		13: {
			tokens.TokenType("identifier"): {Kind: LISPParserActionShift, Target: 9},
			tokens.TokenType("lparen"):     {Kind: LISPParserActionShift, Target: 10},
			tokens.TokenType("rparen"):     {Kind: LISPParserActionReduce, Target: 3},
		},
		14: {
			tokens.TokenType("rparen"): {Kind: LISPParserActionReduce, Target: 4},
		},
		15: {
			tokens.TokenTypeEOF: {Kind: LISPParserActionReduce, Target: 5},
		},
		16: {
			tokens.TokenType("rparen"): {Kind: LISPParserActionShift, Target: 17},
		},
		17: {
			tokens.TokenType("identifier"): {Kind: LISPParserActionReduce, Target: 5},
			tokens.TokenType("lparen"):     {Kind: LISPParserActionReduce, Target: 5},
			tokens.TokenType("rparen"):     {Kind: LISPParserActionReduce, Target: 5},
		},
	}
})

// LISPParserGotos returns the goto table, which is built on the first call.
var LISPParserGotos = sync.OnceValue(func() map[int]map[asts.NodeType]int {
	return map[int]map[asts.NodeType]int{
		0: {
			asts.NodeType("Atom"):         1,
			asts.NodeType("List"):         2,
			asts.NodeType("S_expression"): 3,
		},
		5: {
			asts.NodeType("Atom"):         6,
			asts.NodeType("List"):         7,
			asts.NodeType("S_expression"): 8,
		},
		8: {
			asts.NodeType("Atom"):            6,
			asts.NodeType("List"):            7,
			asts.NodeType("S_expression"):    11,
			asts.NodeType("__pgpg_repeat_1"): 12,
		},
		10: {
			asts.NodeType("Atom"):         6,
			asts.NodeType("List"):         7,
			asts.NodeType("S_expression"): 13,
		},
		11: {
			asts.NodeType("Atom"):            6,
			asts.NodeType("List"):            7,
			asts.NodeType("S_expression"):    11,
			asts.NodeType("__pgpg_repeat_1"): 14,
		},
		13: {
			asts.NodeType("Atom"):            6,
			asts.NodeType("List"):            7,
			asts.NodeType("S_expression"):    11,
			asts.NodeType("__pgpg_repeat_1"): 16,
		},
	}
})

var LISPParserProductions = []LISPParserProduction{
	{lhs: asts.NodeType("__pgpg_start_2"), rhsCount: 1},
	{lhs: asts.NodeType("S_expression"), rhsCount: 1},
	{lhs: asts.NodeType("S_expression"), rhsCount: 1},
	{lhs: asts.NodeType("__pgpg_repeat_1"), rhsCount: 0},
	{lhs: asts.NodeType("__pgpg_repeat_1"), rhsCount: 2},
	{lhs: asts.NodeType("List"), rhsCount: 4},
	{lhs: asts.NodeType("Atom"), rhsCount: 1},
}
