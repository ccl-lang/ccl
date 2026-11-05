package cclAst

const (
	TypeExpressionKindUnknown TypeExpressionKind = iota
	TypeExpressionKindSimpleName
	TypeExpressionKindArray
	TypeExpressionKindMap
)

const (
	AttributeValueKindUnknown AttributeValueKind = iota
	AttributeValueKindLiteral
	AttributeValueKindIdentifier
	AttributeValueKindQualifiedIdentifier
)

const (
	AttributeLiteralKindUnknown AttributeLiteralKind = iota
	AttributeLiteralKindString
	AttributeLiteralKindInt
	AttributeLiteralKindFloat
	AttributeLiteralKindReserved
)

const (
	AttributeScopeUnknown AttributeScope = iota
	AttributeScopeGlobal
	AttributeScopeFile
	AttributeScopeNamespace
)
