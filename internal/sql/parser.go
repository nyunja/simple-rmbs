package sql

import (
	"fmt"
)

type StatementType int

const (
	StmtCreate StatementType = iota
	StmtInsert
	StmtSelect
)

type ColumnDef struct {
	Name string
	Type string
}

type CreateTableStmt struct {
	TableName string
	Columns   []ColumnDef
}

type InsertStmt struct {
	TableName string
	Values    []string
}

type SelectStmt struct {
	TableName  string
	Columns    []string
	WhereCol   string
	WhereVal   string
	JoinTable  string
	OnColSelf  string
	OnColOther string
}

type Parser struct {
	lexer *Lexer
	curr  Token
}

func NewParser(lexer *Lexer) *Parser {
	return &Parser{lexer: lexer, curr: lexer.NextToken()}
}

func (p *Parser) Parse() (interface{}, error) {
	if p.curr.Kind == TokenKeyword {
		switch p.curr.Value {
		case "CREATE":
			return p.parseCreate()
		case "INSERT":
			return p.parseInsert()
		case "SELECT":
			return p.parseSelect()
		}
	}
	return nil, fmt.Errorf("unexpected token: %s", p.curr.Value)
}

func (p *Parser) parseCreate() (*CreateTableStmt, error) {
	p.advance() // CREATE
	if p.curr.Value != "TABLE" {
		return nil, fmt.Errorf("expected TABLE")
	}
	p.advance()
	stmt := &CreateTableStmt{TableName: p.curr.Value}
	p.advance() // table name
	if p.curr.Value != "(" {
		return nil, fmt.Errorf("expected (")
	}
	p.advance()

	for p.curr.Value != ")" {
		colName := p.curr.Value
		p.advance()
		colType := p.curr.Value
		p.advance()
		stmt.Columns = append(stmt.Columns, ColumnDef{Name: colName, Type: colType})
		if p.curr.Value == "," {
			p.advance()
		}
	}
	return stmt, nil
}

func (p *Parser) parseInsert() (*InsertStmt, error) {
	p.advance() // INSERT
	p.advance() // INTO
	stmt := &InsertStmt{TableName: p.curr.Value}
	p.advance()
	if p.curr.Value != "VALUES" {
		return nil, fmt.Errorf("expected VALUES")
	}
	p.advance()
	if p.curr.Value != "(" {
		return nil, fmt.Errorf("expected (")
	}
	p.advance()

	for p.curr.Value != ")" {
		stmt.Values = append(stmt.Values, p.curr.Value)
		p.advance()
		if p.curr.Value == "," {
			p.advance()
		}
	}
	return stmt, nil
}

func (p *Parser) parseSelect() (*SelectStmt, error) {
	p.advance() // SELECT
	stmt := &SelectStmt{}
	for p.curr.Value != "FROM" {
		stmt.Columns = append(stmt.Columns, p.curr.Value)
		p.advance()
		if p.curr.Value == "," {
			p.advance()
		}
	}
	p.advance() // FROM
	stmt.TableName = p.curr.Value
	p.advance()

	if p.curr.Value == "WHERE" {
		p.advance()
		stmt.WhereCol = p.curr.Value
		p.advance()
		if p.curr.Value != "=" {
			return nil, fmt.Errorf("only '=' supported in WHERE")
		}
		p.advance()
		stmt.WhereVal = p.curr.Value
		p.advance()
	}

	if p.curr.Value == "JOIN" {
		p.advance()
		stmt.JoinTable = p.curr.Value
		p.advance()
		if p.curr.Value != "ON" {
			return nil, fmt.Errorf("expected ON after JOIN table")
		}
		p.advance()
		stmt.OnColSelf = p.curr.Value
		p.advance()
		if p.curr.Value != "=" {
			return nil, fmt.Errorf("expected = in JOIN ON clause")
		}
		p.advance()
		stmt.OnColOther = p.curr.Value
		p.advance()
	}
	return stmt, nil
}

func (p *Parser) advance() {
	p.curr = p.lexer.NextToken()
}
