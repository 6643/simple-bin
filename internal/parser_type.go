package internal

import "fmt"

func (p *Parser) parseType(allowNil bool) (TypeRef, error) {
	typ, err := p.parseTypePrimary(allowNil)
	if err != nil {
		return TypeRef{}, err
	}
	if typ.Name == "nil" && typ.Kind == TypeRefNamed {
		return typ, nil
	}
	if p.curToken.Type == TokenPipe {
		p.nextToken()
		if p.curToken.Type != TokenIdent || p.curToken.Literal != "nil" {
			return TypeRef{}, fmt.Errorf("行 %d: 可空类型只能使用 | nil", p.curToken.Line)
		}
		typ.Nullable = true
		p.nextToken()
		if p.curToken.Type == TokenPipe {
			return TypeRef{}, fmt.Errorf("行 %d: 类型不能重复声明 nil", p.curToken.Line)
		}
	}
	return typ, nil
}

func (p *Parser) parseTypePrimary(allowNil bool) (TypeRef, error) {
	if p.curToken.Type == TokenLBracket {
		line := p.curToken.Line
		p.nextToken()
		p.skipNewLines()
		if p.curToken.Type == TokenIdent && p.curToken.Literal == "nil" {
			return TypeRef{}, fmt.Errorf("行 %d: nil 不能作为数组元素类型", line)
		}
		return TypeRef{}, fmt.Errorf("行 %d: 旧数组类型语法已废弃, 请使用 list<T>", line)
	}
	if p.curToken.Type != TokenIdent {
		return TypeRef{}, fmt.Errorf("行 %d: 非法类型 %q", p.curToken.Line, p.curToken.Literal)
	}

	name := p.curToken.Literal
	if name != "list" && name != "map" {
		if name == "nil" && !allowNil {
			return TypeRef{}, fmt.Errorf("行 %d: nil 仅允许作为 API 返回类型", p.curToken.Line)
		}
		p.nextToken()
		return TypeRef{Kind: TypeRefNamed, Name: name}, nil
	}

	p.nextToken()
	p.skipNewLines()
	if err := p.expectCurrent(TokenLAngle, "<"); err != nil {
		return TypeRef{}, err
	}
	p.nextToken()
	p.skipNewLines()

	if name == "list" {
		element, err := p.parseType(false)
		if err != nil {
			return TypeRef{}, err
		}
		p.skipNewLines()
		if err := p.expectCurrent(TokenRAngle, ">"); err != nil {
			return TypeRef{}, err
		}
		p.nextToken()
		return TypeRef{Kind: TypeRefList, Element: &element, IsList: true}, nil
	}

	key, err := p.parseType(false)
	if err != nil {
		return TypeRef{}, err
	}
	p.skipNewLines()
	if err := p.expectCurrent(TokenComma, ","); err != nil {
		return TypeRef{}, fmt.Errorf("行 %d: map 类型缺少 ,", p.curToken.Line)
	}
	p.nextToken()
	p.skipNewLines()
	value, err := p.parseType(false)
	if err != nil {
		return TypeRef{}, err
	}
	p.skipNewLines()
	if err := p.expectCurrent(TokenRAngle, ">"); err != nil {
		return TypeRef{}, err
	}
	p.nextToken()
	return TypeRef{Kind: TypeRefMap, Key: &key, Value: &value}, nil
}
