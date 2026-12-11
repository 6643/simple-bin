package internal

// TokenType 表示词法单元类型。
type TokenType int

const (
	TokenError TokenType = iota
	TokenEOF
	TokenIdent
	TokenNumber
	TokenString
	TokenComment
	TokenNewLine  // \n or \r\n
	TokenLBrace   // {
	TokenRBrace   // }
	TokenLParen   // (
	TokenRParen   // )
	TokenLBracket // [
	TokenRBracket // ]
	TokenAssign   // =
	TokenPipe     // |
	TokenComma    // ,
	TokenEllipsis // ...
	TokenDot      // .
	TokenArrow    // =>
	TokenLAngle   // <
	TokenRAngle   // >
)

// These aliases keep the delimiter names easy to discover for callers that
// describe them as less-than and greater-than tokens.
const (
	TokenLess    = TokenLAngle
	TokenGreater = TokenRAngle
)

// Token 是词法结果。
type Token struct {
	Type    TokenType
	Literal string
	Line    int
}
