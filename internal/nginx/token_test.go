package nginx

import "testing"

func TestTokenTypeDiagnosticNames(t *testing.T) {
	for _, c := range []struct {
		token TokenType
		want  string
	}{
		{TokenEOF, "EOF"}, {TokenIdent, "Ident"}, {TokenString, "String"},
		{TokenSemicolon, "Semicolon"}, {TokenLBrace, "LBrace"}, {TokenRBrace, "RBrace"}, {TokenComment, "Comment"},
		{TokenType(-1), "Unknown"},
	} {
		if got := c.token.String(); got != c.want {
			t.Errorf("TokenType(%d).String() = %q, want %q", c.token, got, c.want)
		}
	}
}
