package main

type State int

const (
	A State = iota
	B
	C
	D
	T
)

func run(s string, next func(State, rune) State) State {
	st := A
	for _, r := range s {
		st = next(st, r)
		if st == T {
			return T
		}
	}
	return st
}

func isLetter(r rune) bool { return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') }
func isDigit(r rune) bool  { return r >= '0' && r <= '9' }

func dfaVariable(s string) Token {
	st := run(s, func(st State, r rune) State {
		switch st {
		case A:
			if isLetter(r) || r == '_' {
				return B
			}
		case B:
			if isLetter(r) || isDigit(r) || r == '_' {
				return B
			}
		}
		return T
	})
	if st == B {
		return VAR
	}
	return REJECTED
}

func dfaInteger(s string) Token {
	st := run(s, func(st State, r rune) State {
		if (st == A || st == B) && isDigit(r) {
			return B
		}
		return T
	})
	if st == B {
		return INT_LIT
	}
	return REJECTED
}

func dfaAssignOp(s string) Token {
	st := run(s, func(st State, r rune) State {
		if st == A && r == '=' {
			return B
		}
		return T
	})
	if st == B {
		return ASSIGN
	}
	return REJECTED
}

func dfaArithOp(s string) Token {
	st := run(s, func(st State, r rune) State {
		if st == A && (r == '+' || r == '-' || r == '*' || r == '/') {
			return B
		}
		return T
	})
	if st == B {
		return ARITH_OP
	}
	return REJECTED
}

func dfaDelimiter(s string) Token {
	st := run(s, func(st State, r rune) State {
		if st == A {
			switch r {
			case '(':
				return B
			case ')':
				return C
			case ';':
				return D
			}
		}
		return T
	})
	switch st {
	case B:
		return LPAREN
	case C:
		return RPAREN
	case D:
		return SEMI
	}
	return REJECTED
}

var dfaList = []func(string) Token{
	dfaVariable,
	dfaInteger,
	dfaAssignOp,
	dfaArithOp,
	dfaDelimiter,
}

func Classify(s string) (Token, bool) {
	for _, f := range dfaList {
		if t := f(s); t != REJECTED {
			return t, true
		}
	}
	return REJECTED, false
}

func MultiDFA(words []string) ([]Token, bool) {
	tokens := make([]Token, 0, len(words))
	for _, w := range words {
		t, ok := Classify(w)
		if !ok {
			return nil, false
		}
		tokens = append(tokens, t)
	}
	return tokens, true
}
