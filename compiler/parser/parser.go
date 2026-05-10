// compiler/parser/parser.go
package parser

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"frostyyy/compiler/ast"
	"frostyyy/compiler/lexer"
)

// --- Precedence levels (matches self-hosted compiler) ---
const (
	PREC_LOWEST        = 0
	PREC_ASSIGNMENT    = 1
	PREC_LOGICAL_OR    = 2
	PREC_LOGICAL_AND   = 3
	PREC_EQUALITY      = 4
	PREC_RELATIONAL    = 5
	PREC_BIT_OR        = 6
	PREC_BIT_XOR       = 7
	PREC_BIT_AND       = 8
	PREC_SHIFT         = 9
	PREC_ADDITIVE      = 10
	PREC_MULTIPLICATIVE = 11
	PREC_PREFIX        = 12
	PREC_POSTFIX       = 13
)

func tokenPrecedence(t lexer.TokenType) int {
	switch t {
	case lexer.ASSIGN, lexer.PLUS_EQ, lexer.MINUS_EQ, lexer.MUL_EQ:
		return PREC_ASSIGNMENT
	case lexer.OR:
		return PREC_LOGICAL_OR
	case lexer.AND:
		return PREC_LOGICAL_AND
	case lexer.EQ, lexer.NOT_EQ:
		return PREC_EQUALITY
	case lexer.LT, lexer.GT, lexer.LTE, lexer.GTE:
		return PREC_RELATIONAL
	case lexer.BIT_OR:
		return PREC_BIT_OR
	case lexer.BIT_XOR:
		return PREC_BIT_XOR
	case lexer.BIT_AND:
		return PREC_BIT_AND
	case lexer.LSHIFT, lexer.RSHIFT:
		return PREC_SHIFT
	case lexer.PLUS, lexer.MINUS:
		return PREC_ADDITIVE
	case lexer.ASTERISK, lexer.SLASH, lexer.MOD:
		return PREC_MULTIPLICATIVE
	case lexer.LPAREN, lexer.LBRACKET, lexer.DOT:
		return PREC_POSTFIX
	case lexer.INC, lexer.DEC:
		return PREC_POSTFIX
	}
	return PREC_LOWEST
}

type Parser struct {
	l         *lexer.Lexer
	curToken  lexer.Token
	peekToken lexer.Token
	errors    []string
}

func New(l *lexer.Lexer) *Parser {
	p := &Parser{l: l}
	p.nextToken()
	p.nextToken()
	return p
}

func (p *Parser) nextToken() {
	p.curToken = p.peekToken
	p.peekToken = p.l.NextToken()
}

func (p *Parser) addError(msg string) {
	p.errors = append(p.errors, msg)
}

func (p *Parser) Errors() []string {
	return p.errors
}

// synchronize skips tokens until we find a statement boundary for error recovery
func (p *Parser) synchronize() {
	for p.curToken.Type != lexer.EOF {
		switch p.curToken.Type {
		case lexer.FN, lexer.LET, lexer.CONST, lexer.IF, lexer.WHILE, lexer.RETURN,
			lexer.STRUCT, lexer.CLASS, lexer.SWITCH, lexer.IMPORT, lexer.PRINT:
			return
		case lexer.RBRACE:
			return
		}
		p.nextToken()
	}
}

func (p *Parser) expectPeek(t lexer.TokenType) bool {
	if p.peekToken.Type == t {
		p.nextToken()
		return true
	}
	p.addError(fmt.Sprintf("expected %s, got %s", t, p.peekToken.Type))
	return false
}

// --- Pratt Parser: Expression Parsing ---

func (p *Parser) parseExpression(precedence int) ast.Node {
	// Prefix parsing
	var left ast.Node

	switch p.curToken.Type {
	case lexer.INT:
		val, _ := strconv.ParseInt(p.curToken.Literal, 10, 64)
		left = &ast.IntegerLiteral{Value: val}
		p.nextToken()
	case lexer.FLOAT:
		val, _ := strconv.ParseFloat(p.curToken.Literal, 64)
		left = &ast.FloatLiteral{Value: val}
		p.nextToken()
	case lexer.TRUE:
		left = &ast.BooleanLiteral{Value: true}
		p.nextToken()
	case lexer.FALSE:
		left = &ast.BooleanLiteral{Value: false}
		p.nextToken()
	case lexer.STRING:
		left = &ast.StringLiteral{Value: p.curToken.Literal}
		p.nextToken()
	case lexer.LPAREN:
		p.nextToken() // skip '('
		left = p.parseExpression(PREC_LOWEST)
		if p.curToken.Type == lexer.RPAREN {
			p.nextToken() // skip ')'
		}
	case lexer.LBRACKET:
		left = p.parseArrayLiteral()
	case lexer.BANG, lexer.BIT_NOT, lexer.MINUS, lexer.PLUS:
		left = p.parsePrefixExpression()
	case lexer.IDENT:
		left = p.parseIdentExpression()
	default:
		p.addError(fmt.Sprintf("unexpected token: %s (%s)", p.curToken.Type, p.curToken.Literal))
		p.nextToken()
		return nil
	}

	if left == nil {
		return nil
	}

	// Infix/postfix parsing loop
	for p.curToken.Type != lexer.EOF && precedence < tokenPrecedence(p.curToken.Type) {
		switch p.curToken.Type {
		case lexer.DOT:
			p.nextToken() // skip '.'
			prop := p.curToken.Literal
			left = &ast.PropertyAccessExpression{Object: left, Property: prop}
			p.nextToken()
		case lexer.LPAREN:
			left = p.parseCallExpression(left)
		case lexer.LBRACKET:
			p.nextToken() // skip '['
			index := p.parseExpression(PREC_LOWEST)
			left = &ast.IndexExpression{Left: left, Index: index}
			if p.curToken.Type == lexer.RBRACKET {
				p.nextToken() // skip ']'
			}
		case lexer.INC, lexer.DEC:
			// Postfix ++ / -- (treat as infix with left operand, result = left ± 1)
			op := p.curToken.Literal
			p.nextToken()
			delta := &ast.IntegerLiteral{Value: 1}
			if op == "++" {
				left = &ast.InfixExpression{Left: left, Operator: "+", Right: delta}
			} else {
				left = &ast.InfixExpression{Left: left, Operator: "-", Right: delta}
			}
		default:
			if isInfixOp(p.curToken.Type) {
				op := p.curToken.Literal
				prec := tokenPrecedence(p.curToken.Type)
				p.nextToken()
				right := p.parseExpression(prec)
				left = &ast.InfixExpression{Left: left, Operator: op, Right: right}
			} else {
				return left
			}
		}
	}

	return left
}

func isInfixOp(t lexer.TokenType) bool {
	switch t {
	case lexer.PLUS, lexer.MINUS, lexer.ASTERISK, lexer.SLASH, lexer.MOD,
		lexer.EQ, lexer.NOT_EQ, lexer.LT, lexer.GT, lexer.LTE, lexer.GTE,
		lexer.AND, lexer.OR,
		lexer.BIT_AND, lexer.BIT_OR, lexer.BIT_XOR,
		lexer.LSHIFT, lexer.RSHIFT:
		return true
	}
	return false
}

func (p *Parser) parsePrefixExpression() ast.Node {
	op := p.curToken.Literal
	p.nextToken()
	right := p.parseExpression(PREC_PREFIX)
	return &ast.InfixExpression{Left: &ast.IntegerLiteral{Value: 0}, Operator: op, Right: right}
}

func (p *Parser) parseArrayLiteral() ast.Node {
	// We support array literals but the Go AST doesn't have a dedicated type yet.
	// For the host compiler, arrays are just calls to alloc_mem followed by assignments.
	// Skip for now — just consume the tokens.
	p.nextToken() // skip '['
	var elements []ast.Node
	for p.curToken.Type != lexer.RBRACKET && p.curToken.Type != lexer.EOF {
		if p.curToken.Type == lexer.COMMA {
			p.nextToken()
			continue
		}
		elements = append(elements, p.parseExpression(PREC_LOWEST))
	}
	if p.curToken.Type == lexer.RBRACKET {
		p.nextToken()
	}
	// Return first element as placeholder — arrays handled differently in the Go host
	if len(elements) > 0 {
		return elements[0]
	}
	return &ast.IntegerLiteral{Value: 0}
}

func (p *Parser) parseIdentExpression() ast.Node {
	// io.xxx builtins
	if p.curToken.Literal == "io" && p.peekToken.Type == lexer.DOT {
		return p.parseIOExpression()
	}

	// Function call or struct constructor
	if p.peekToken.Type == lexer.LPAREN {
		return p.parseCall()
	}

	// Index expression: ident[expr]
	if p.peekToken.Type == lexer.LBRACKET {
		val := p.curToken.Literal
		p.nextToken() // skip ident
		p.nextToken() // skip '['
		indexNode := p.parseExpression(PREC_LOWEST)
		if p.curToken.Type == lexer.RBRACKET {
			p.nextToken() // skip ']'
		}
		return &ast.IndexExpression{
			Left:  &ast.Identifier{Value: val},
			Index: indexNode,
		}
	}

	val := p.curToken.Literal
	left := &ast.Identifier{Value: val}
	p.nextToken()
	return left
}

func (p *Parser) parseIOExpression() ast.Node {
	p.nextToken() // skip 'io'
	p.nextToken() // skip '.'
	funcName := p.curToken.Literal

	switch funcName {
	case "readFile":
		p.nextToken() // skip 'readFile'
		p.nextToken() // skip '('
		path := p.parseExpression(PREC_LOWEST)
		if p.curToken.Type == lexer.RPAREN {
			p.nextToken()
		}
		return &ast.ReadFileExpression{Path: path}
	case "alloc":
		p.nextToken() // skip 'alloc'
		p.nextToken() // skip '('
		size := p.parseExpression(PREC_LOWEST)
		if p.curToken.Type == lexer.RPAREN {
			p.nextToken()
		}
		return &ast.AllocExpression{Size: size}
	case "subString":
		p.nextToken() // skip 'subString'
		p.nextToken() // skip '('
		strNode := p.parseExpression(PREC_LOWEST)
		if p.curToken.Type == lexer.COMMA {
			p.nextToken()
		}
		startNode := p.parseExpression(PREC_LOWEST)
		if p.curToken.Type == lexer.COMMA {
			p.nextToken()
		}
		endNode := p.parseExpression(PREC_LOWEST)
		if p.curToken.Type == lexer.RPAREN {
			p.nextToken()
		}
		return &ast.SubStringExpression{Value: strNode, Start: startNode, End: endNode}
	}

	// Unknown io function — treat as identifier
	return &ast.Identifier{Value: "io"}
}

func (p *Parser) parseCallExpression(left ast.Node) ast.Node {
	funcName := ""
	if ident, ok := left.(*ast.Identifier); ok {
		funcName = ident.Value
	} else if prop, ok := left.(*ast.PropertyAccessExpression); ok {
		funcName = prop.Property
	}

	p.nextToken() // skip '('
	var args []ast.Node
	for p.curToken.Type != lexer.RPAREN && p.curToken.Type != lexer.EOF {
		if p.curToken.Type == lexer.COMMA {
			p.nextToken()
			continue
		}
		args = append(args, p.parseExpression(PREC_LOWEST))
	}
	if p.curToken.Type == lexer.RPAREN {
		p.nextToken()
	}
	return &ast.CallExpression{Function: funcName, Arguments: args}
}

func (p *Parser) parseCall() ast.Node {
	funcName := p.curToken.Literal
	p.nextToken() // skip function name
	p.nextToken() // skip '('

	var args []ast.Node
	for p.curToken.Type != lexer.RPAREN && p.curToken.Type != lexer.EOF {
		if p.curToken.Type == lexer.COMMA {
			p.nextToken()
			continue
		}
		args = append(args, p.parseExpression(PREC_LOWEST))
	}
	if p.curToken.Type == lexer.RPAREN {
		p.nextToken()
	}
	return &ast.CallExpression{Function: funcName, Arguments: args}
}

func (p *Parser) parseBlock() []ast.Node {
	p.nextToken() // skip '{'
	var statements []ast.Node

	for p.curToken.Type != lexer.RBRACE && p.curToken.Type != lexer.EOF {
		stmt := p.parseStatement()
		if stmt != nil {
			statements = append(statements, stmt)
		} else {
			p.nextToken()
		}
	}

	p.nextToken() // skip '}'
	return statements
}

// --- Statement Parsing ---

func (p *Parser) parseStatement() ast.Node {
	switch p.curToken.Type {
	case lexer.LET:
		return p.parseLetStatement()
	case lexer.CONST:
		return p.parseConstStatement()
	case lexer.RETURN:
		return p.parseReturnStatement()
	case lexer.IF:
		return p.parseIfStatement()
	case lexer.WHILE:
		return p.parseWhileStatement()
	case lexer.SWITCH:
		return p.parseSwitchStatement()
	case lexer.PRINT:
		return p.parsePrintStatement()
	case lexer.IDENT:
		return p.parseIdentStatement()
	default:
		return nil
	}
}

func (p *Parser) parseLetStatement() ast.Node {
	p.nextToken() // skip 'let'
	name := p.curToken.Literal
	p.nextToken() // skip name
	p.nextToken() // skip '='
	val := p.parseExpression(PREC_LOWEST)
	return &ast.LetStatement{Name: name, Value: val}
}

func (p *Parser) parseConstStatement() ast.Node {
	p.nextToken() // skip 'const'
	name := p.curToken.Literal
	p.nextToken() // skip name
	p.nextToken() // skip '='
	val := p.parseExpression(PREC_LOWEST)
	return &ast.ConstStatement{Name: name, Value: val}
}

func (p *Parser) parseReturnStatement() ast.Node {
	p.nextToken() // skip 'return'
	val := p.parseExpression(PREC_LOWEST)
	return &ast.ReturnStatement{Value: val}
}

func (p *Parser) parseIfStatement() ast.Node {
	p.nextToken() // skip 'if'
	cond := p.parseExpression(PREC_LOWEST)

	if p.curToken.Type != lexer.LBRACE {
		p.addError("expected '{' after if condition")
		return nil
	}
	body := p.parseBlock()

	var alt []ast.Node
	if p.curToken.Type == lexer.ELSE {
		p.nextToken() // skip 'else'
		if p.curToken.Type == lexer.IF {
			// else if — wrap in a single-element alternative
			elseIfStmt := p.parseIfStatement()
			if elseIfStmt != nil {
				alt = []ast.Node{elseIfStmt}
			}
		} else if p.curToken.Type == lexer.LBRACE {
			alt = p.parseBlock()
		}
	}

	return &ast.IfStatement{Condition: cond, Body: body, Alternative: alt}
}

func (p *Parser) parseWhileStatement() ast.Node {
	p.nextToken() // skip 'while'
	cond := p.parseExpression(PREC_LOWEST)

	if p.curToken.Type != lexer.LBRACE {
		p.addError("expected '{' after while condition")
		return nil
	}
	body := p.parseBlock()
	return &ast.WhileStatement{Condition: cond, Body: body}
}

func (p *Parser) parseSwitchStatement() ast.Node {
	p.nextToken() // skip 'switch'
	val := p.parseExpression(PREC_LOWEST)
	p.nextToken() // skip '{'

	switchStmt := &ast.SwitchStatement{Value: val}

	for p.curToken.Type != lexer.RBRACE && p.curToken.Type != lexer.EOF {
		if p.curToken.Type == lexer.CASE {
			p.nextToken() // skip 'case'
			caseVal := p.parseExpression(PREC_LOWEST)
			if p.curToken.Type == lexer.COLON {
				p.nextToken() // skip ':'
			}

			var body []ast.Node
			for p.curToken.Type != lexer.CASE && p.curToken.Type != lexer.DEFAULT &&
				p.curToken.Type != lexer.RBRACE && p.curToken.Type != lexer.EOF {
				stmt := p.parseStatement()
				if stmt != nil {
					body = append(body, stmt)
				} else {
					p.nextToken()
				}
			}
			switchStmt.Cases = append(switchStmt.Cases, &ast.CaseClause{Value: caseVal, Body: body})

		} else if p.curToken.Type == lexer.DEFAULT {
			p.nextToken() // skip 'default'
			if p.curToken.Type == lexer.COLON {
				p.nextToken() // skip ':'
			}
			var body []ast.Node
			for p.curToken.Type != lexer.RBRACE && p.curToken.Type != lexer.EOF {
				stmt := p.parseStatement()
				if stmt != nil {
					body = append(body, stmt)
				} else {
					p.nextToken()
				}
			}
			switchStmt.Default = body

		} else if p.curToken.Type == lexer.UNDERSCORE && p.peekToken.Type == lexer.ARROW {
			// match-style default: _ => { ... }
			p.nextToken() // skip '_'
			p.nextToken() // skip '=>'
			var body []ast.Node
			stmt := p.parseStatement()
			if stmt != nil {
				body = append(body, stmt)
			}
			switchStmt.Default = body
		} else {
			// match-style case: expr => stmt
			caseVal := p.parseExpression(PREC_LOWEST)
			if p.curToken.Type == lexer.ARROW {
				p.nextToken() // skip '=>'
			}
			var body []ast.Node
			stmt := p.parseStatement()
			if stmt != nil {
				body = append(body, stmt)
			}
			switchStmt.Cases = append(switchStmt.Cases, &ast.CaseClause{Value: caseVal, Body: body})
		}
		if p.curToken.Type == lexer.COMMA {
			p.nextToken()
		}
	}
	p.nextToken() // skip '}'
	return switchStmt
}

func (p *Parser) parsePrintStatement() ast.Node {
	p.nextToken() // skip 'print'
	p.nextToken() // skip '('
	val := p.parseExpression(PREC_LOWEST)
	if p.curToken.Type == lexer.RPAREN {
		p.nextToken()
	}
	return &ast.PrintStatement{Expr: val}
}

func (p *Parser) parseIdentStatement() ast.Node {
	// print(...)
	if p.curToken.Literal == "print" && p.peekToken.Type == lexer.LPAREN {
		return p.parsePrintStatement()
	}

	// match expression { ... }
	if p.curToken.Literal == "match" || p.curToken.Type == lexer.MATCH {
		p.nextToken()
		val := p.parseExpression(PREC_LOWEST)
		p.nextToken() // skip '{'
		switchStmt := &ast.SwitchStatement{Value: val}

		for p.curToken.Type != lexer.RBRACE && p.curToken.Type != lexer.EOF {
			if (p.curToken.Type == lexer.UNDERSCORE || p.curToken.Literal == "_") && p.peekToken.Type == lexer.ARROW {
				p.nextToken() // skip '_'
				p.nextToken() // skip '=>'
				var body []ast.Node
				stmt := p.parseStatement()
				if stmt != nil {
					body = append(body, stmt)
				}
				switchStmt.Default = body
			} else {
				caseVal := p.parseExpression(PREC_LOWEST)
				if p.curToken.Type == lexer.ARROW {
					p.nextToken() // skip '=>'
				}
				var body []ast.Node
				stmt := p.parseStatement()
				if stmt != nil {
					body = append(body, stmt)
				}
				switchStmt.Cases = append(switchStmt.Cases, &ast.CaseClause{Value: caseVal, Body: body})
			}
			if p.curToken.Type == lexer.COMMA {
				p.nextToken()
			}
		}
		p.nextToken() // skip '}'
		return switchStmt
	}

	// io.writeFile(...) / io.free(...)
	if p.curToken.Literal == "io" && p.peekToken.Type == lexer.DOT {
		p.nextToken() // skip 'io'
		p.nextToken() // skip '.'

		if p.curToken.Literal == "writeFile" {
			p.nextToken() // skip 'writeFile'
			p.nextToken() // skip '('
			path := p.parseExpression(PREC_LOWEST)
			if p.curToken.Type == lexer.COMMA {
				p.nextToken()
			}
			data := p.parseExpression(PREC_LOWEST)
			if p.curToken.Type == lexer.RPAREN {
				p.nextToken()
			}
			return &ast.WriteFileStatement{Path: path, Data: data}
		} else if p.curToken.Literal == "free" {
			p.nextToken() // skip 'free'
			p.nextToken() // skip '('
			ptr := p.parseExpression(PREC_LOWEST)
			if p.curToken.Type == lexer.RPAREN {
				p.nextToken()
			}
			return &ast.FreeStatement{Pointer: ptr}
		}
	}

	// Parse as expression, then check for assignment
	left := p.parseExpression(PREC_LOWEST)

	if p.curToken.Type == lexer.ASSIGN {
		p.nextToken() // skip '='
		val := p.parseExpression(PREC_LOWEST)

		if ident, ok := left.(*ast.Identifier); ok {
			return &ast.ReassignStatement{Name: ident.Value, Value: val}
		} else if prop, ok := left.(*ast.PropertyAccessExpression); ok {
			return &ast.PropertyAssignmentStatement{Object: prop.Object, Property: prop.Property, Value: val}
		} else if idx, ok := left.(*ast.IndexExpression); ok {
			return &ast.IndexAssignmentStatement{Left: idx, Value: val}
		}
	} else if p.curToken.Type == lexer.PLUS_EQ || p.curToken.Type == lexer.MINUS_EQ || p.curToken.Type == lexer.MUL_EQ {
		op := p.curToken.Literal[:1] // "+" from "+=", "-" from "-=", "*" from "*="
		p.nextToken()
		val := p.parseExpression(PREC_LOWEST)
		if ident, ok := left.(*ast.Identifier); ok {
			newVal := &ast.InfixExpression{Left: &ast.Identifier{Value: ident.Value}, Operator: op, Right: val}
			return &ast.ReassignStatement{Name: ident.Value, Value: newVal}
		}
	}

	if call, ok := left.(*ast.CallExpression); ok {
		return call
	}

	return nil
}

// --- Top-Level Parsing ---

func (p *Parser) ParseProgram() *ast.Program {
	program := &ast.Program{}

	for p.curToken.Type != lexer.EOF {
		switch p.curToken.Type {
		case lexer.IMPORT, lexer.REQUIRED:
			p.nextToken() // skip 'import' or 'required'

			if p.curToken.Type == lexer.STRING {
				program.Imports = append(program.Imports, &ast.ImportStatement{Path: p.curToken.Literal})
				p.nextToken()
			} else if p.curToken.Type == lexer.IDENT {
				path := p.curToken.Literal

				for p.peekToken.Type == lexer.DOT {
					p.nextToken() // move to DOT
					p.nextToken() // move to next IDENT
					path += "/" + p.curToken.Literal
				}
				path += ".fyyy"

				if strings.HasPrefix(path, "std/") {
					frostPath := os.Getenv("FROST_PATH")
					if frostPath == "" {
						execPath, err := os.Executable()
						if err == nil {
							execDir := filepath.Dir(execPath)
							frostPath = filepath.Join(filepath.Dir(execDir), "bootstrap")
						}
						if frostPath == "" {
							frostPath = "./bootstrap"
						}
					}
					absFrostPath, err := filepath.Abs(frostPath)
					if err == nil {
						frostPath = absFrostPath
					}
					path = filepath.Join(frostPath, "std", strings.TrimPrefix(path, "std/"))
				}

				program.Imports = append(program.Imports, &ast.ImportStatement{Path: path})
				p.nextToken()
			}

		case lexer.STRUCT:
			p.nextToken() // skip 'struct'
			name := p.curToken.Literal
			p.nextToken() // skip name
			p.nextToken() // skip '{'

			var fields []string
			for p.curToken.Type != lexer.RBRACE && p.curToken.Type != lexer.EOF {
				if p.curToken.Type == lexer.IDENT {
					fields = append(fields, p.curToken.Literal)
				}
				p.nextToken()
			}
			p.nextToken() // skip '}'
			program.Statements = append(program.Statements, &ast.StructDecl{Name: name, Fields: fields})

		case lexer.CLASS:
			p.nextToken() // skip 'class'
			name := p.curToken.Literal
			p.nextToken() // skip name
			p.nextToken() // skip '{'

			classDecl := &ast.ClassDecl{Name: name}

			for p.curToken.Type != lexer.RBRACE && p.curToken.Type != lexer.EOF {
				if p.curToken.Type == lexer.FN {
					p.nextToken()
					methodName := p.curToken.Literal
					p.nextToken() // skip name
					p.nextToken() // skip '('

					var params []string
					for p.curToken.Type != lexer.RPAREN && p.curToken.Type != lexer.EOF {
						if p.curToken.Type == lexer.COMMA {
							p.nextToken()
							continue
						}
						if p.curToken.Type == lexer.IDENT {
							params = append(params, p.curToken.Literal)
						}
						p.nextToken()
					}
					p.nextToken() // skip ')'

					methodDecl := &ast.FunctionDecl{Name: methodName, Parameters: params}
					if p.curToken.Type == lexer.LBRACE {
						methodDecl.Body = p.parseBlock()
					}
					classDecl.Methods = append(classDecl.Methods, methodDecl)
				} else {
					p.nextToken()
				}
			}
			p.nextToken() // skip '}'
			program.Statements = append(program.Statements, classDecl)

		case lexer.FN:
			p.nextToken() // skip 'fn'
			name := p.curToken.Literal
			p.nextToken() // skip name
			p.nextToken() // skip '('

			var params []string
			for p.curToken.Type != lexer.RPAREN && p.curToken.Type != lexer.EOF {
				if p.curToken.Type == lexer.COMMA {
					p.nextToken()
					continue
				}
				if p.curToken.Type == lexer.IDENT {
					params = append(params, p.curToken.Literal)
				}
				p.nextToken()
			}
			p.nextToken() // skip ')'

			funcDecl := &ast.FunctionDecl{Name: name, Parameters: params}
			if p.curToken.Type == lexer.LBRACE {
				funcDecl.Body = p.parseBlock()
			}
			program.Statements = append(program.Statements, funcDecl)

		case lexer.CONST:
			stmt := p.parseConstStatement()
			if stmt != nil {
				program.Statements = append(program.Statements, stmt)
			}

		default:
			// Top-level expressions (e.g., main() call)
			stmt := p.parseStatement()
			if stmt != nil {
				program.Statements = append(program.Statements, stmt)
			} else {
				p.nextToken()
			}
		}
	}
	return program
}