package gparser

import (
	"github.com/zetatez/ob-sql-parser/ast"
	"github.com/zetatez/ob-sql-parser/token"
)

// spannable is implemented (via embedded ast.Base) by every concrete node.
type spannable interface {
	SetSpan(start, end token.Position)
}

// Parse parses a pre-lexed token stream into zero or more statements. The
// grammar consumes ';' itself (either as a statement separator at the top
// level or as the statement terminator inside PL blocks), so a single LALR
// run produces every statement.
func Parse(toks []token.Token, opts Options) ([]ast.Statement, error) {
	l := newLexer(toks, opts)
	// Non-reserved keywords (status, comment, time, ...) are keywords only where
	// the grammar expects them. When one is rejected where an identifier is
	// required (WHERE status = 1), retry with that occurrence read as NAME_OB.
	// Every retry demotes one more token, so the loop is bounded by len(toks).
	// If no combination parses, report the strict parse's error: the retries
	// only ever move the failure point around, so the original message is the
	// most accurate one.
	var firstErr error
	for attempt := 0; ; attempt++ {
		_, err := parseOne(l)
		if err == nil {
			break
		}
		if firstErr == nil {
			firstErr = err
		}
		if l.gated || attempt >= len(l.toks) || l.tryDemote() < 0 {
			return nil, firstErr
		}
		l.reset()
	}
	stmts := l.results
	for _, st := range stmts {
		if st != nil {
			ast.Finalize(st)
		}
	}
	return stmts, nil
}

func parseOne(l *obLexer) (st ast.Statement, err error) {
	l.result = nil
	l.err = nil
	defer func() {
		if r := recover(); r != nil {
			if b, ok := r.(bailout); ok {
				err = b.err
				st = nil
				return
			}
			panic(r)
		}
	}()
	yyNewParser().Parse(l)
	if l.err != nil {
		return nil, l.err
	}
	return l.result, nil
}
