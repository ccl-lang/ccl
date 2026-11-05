package cclLexer

import "github.com/ccl-lang/ccl/src/inputLangs/cclInput/cclValues"

var (
	tokenTypesToNames = map[CCLTokenType]string{
		TokenTypeLeftAngle:          "LEFT_ANGLE",
		TokenTypeRightAngle:         "RIGHT_ANGLE",
		TokenTypeReservedForFuture:  "RESERVED_FOR_FUTURE",
		TokenTypeError:              "ERROR",
		TokenTypeComment:            "COMMENT",
		TokenTypeHash:               "HASH",
		TokenTypeDollar:             "DOLLAR",
		TokenTypeKeywordImport:      "KEYWORD_IMPORT",
		TokenTypeKeywordModel:       "KEYWORD_MODEL",
		TokenTypeKeywordNamespace:   "KEYWORD_NAMESPACE",
		TokenTypeKeywordEnum:        "KEYWORD_ENUM",
		TokenTypeIdentifier:         "IDENTIFIER",
		TokenTypeColon:              "COLON",
		TokenTypeSemicolon:          "SEMICOLON",
		TokenTypeDataType:           "DATA_TYPE",
		TokenTypeLeftBrace:          "LEFT_BRACE",
		TokenTypeRightBrace:         "RIGHT_BRACE",
		TokenTypeLeftBracket:        "LEFT_BRACKET",
		TokenTypeRightBracket:       "RIGHT_BRACKET",
		TokenTypeStringLiteral:      "STRING_LITERAL",
		TokenTypeIntLiteral:         "INT_LITERAL",
		TokenTypeFloatLiteral:       "FLOAT_LITERAL",
		TokenTypeWhitespace:         "WHITESPACE",
		TokenTypeLeftParenthesis:    "LEFT_PARENTHESIS",
		TokenTypeRightParenthesis:   "RIGHT_PARENTHESIS",
		TokenTypeDot:                "DOT",
		TokenTypeComma:              "COMMA",
		TokenTypePlus:               "PLUS",
		TokenTypeMinus:              "MINUS",
		TokenTypeMultiply:           "MULTIPLY",
		TokenTypePower:              "POWER",
		TokenTypeDivide:             "DIVIDE",
		TokenTypeModulo:             "MODULO",
		TokenTypeAssignment:         "ASSIGNMENT",
		TokenTypePlusAssignment:     "PLUS_ASSIGNMENT",
		TokenTypeMinusAssignment:    "MINUS_ASSIGNMENT",
		TokenTypeMultiplyAssignment: "MULTIPLY_ASSIGNMENT",
		TokenTypeDivideAssignment:   "DIVIDE_ASSIGNMENT",
		tokenTypeEqualOperator:      "EQUAL_OPERATOR",
		TokenTypeNotEqualOperator:   "NOT_EQUAL_OPERATOR",
		TokenTypeAmpersand:          "AMPERSAND",
		TokenTypeAnd:                "AND",
		TokenTypePipe:               "PIPE",
		TokenTypeOr:                 "OR",
	}

	oneCharSimpleTokens = singleTokenContainer{
		'<': TokenTypeLeftAngle,
		'>': TokenTypeRightAngle,
		':': TokenTypeColon,
		';': TokenTypeSemicolon,
		'{': TokenTypeLeftBrace,
		'}': TokenTypeRightBrace,
		'[': TokenTypeLeftBracket,
		']': TokenTypeRightBracket,
		'(': TokenTypeLeftParenthesis,
		')': TokenTypeRightParenthesis,
		',': TokenTypeComma,
		'.': TokenTypeDot,
		'#': TokenTypeHash,
		'$': TokenTypeDollar,
		'+': TokenTypePlus,
		'-': TokenTypeMinus,
		'*': TokenTypeMultiply,
		'/': TokenTypeDivide,
		'%': TokenTypeModulo,
		'=': TokenTypeAssignment,
		'&': TokenTypeAmpersand,
		'|': TokenTypePipe,
	}

	twoCharsSimpleTokens = doubleTokenContainer{
		'/': {
			'/': TokenTypeComment, // handled separately
			'=': TokenTypeDivideAssignment,
		},
		'+': {
			'=': TokenTypePlusAssignment,
			'+': TokenTypePlusPlus,
		},
		'-': {
			'=': TokenTypeMinusAssignment,
			'-': TokenTypeMinusMinus,
		},
		'*': {
			'=': TokenTypeMultiplyAssignment,
			'*': TokenTypePower,
		},
		'=': {
			'=': tokenTypeEqualOperator,
		},
		'!': {
			'=': TokenTypeNotEqualOperator,
		},
		'&': {
			'&': TokenTypeAnd,
		},
		'|': {
			'|': TokenTypeOr,
		},
	}

	keywordTokenTypes = map[string]CCLTokenType{
		cclValues.KeywordNameImport:    TokenTypeKeywordImport,
		cclValues.KeywordNameModel:     TokenTypeKeywordModel,
		cclValues.KeywordNameNamespace: TokenTypeKeywordNamespace,
		cclValues.KeywordNameEnum:      TokenTypeKeywordEnum,
	}
)

// maps related to literal value tokens
var (
	// valueTokens is a map of token types that are considered value tokens.
	valueTokens = map[CCLTokenType]bool{
		TokenTypeStringLiteral: true,
		TokenTypeIntLiteral:    true,
		TokenTypeFloatLiteral:  true,
	}

	literalValueTokenToTypeUsage = map[CCLTokenType]cclValues.SpecificCCLTypeUsageGenerator{
		TokenTypeStringLiteral: func(c *cclValues.CCLCodeContext) *cclValues.CCLTypeUsage {
			return c.NewBuiltinTypeUsage(cclValues.TypeNameString)
		},
		TokenTypeIntLiteral: func(c *cclValues.CCLCodeContext) *cclValues.CCLTypeUsage {
			return c.NewBuiltinTypeUsage(cclValues.TypeNameInt)
		},
		TokenTypeFloatLiteral: func(c *cclValues.CCLCodeContext) *cclValues.CCLTypeUsage {
			return c.NewBuiltinTypeUsage(cclValues.TypeNameFloat)
		},
	}
)

// maps related to reserved literal tokens
var (
	reservedLiteralTokenToTypeUsage = map[cclValues.CCLReservedLiteral]cclValues.SpecificCCLTypeUsageGenerator{
		cclValues.ReservedLiteralTrue: func(c *cclValues.CCLCodeContext) *cclValues.CCLTypeUsage {
			return c.NewBuiltinTypeUsage(cclValues.TypeNameBool)
		},
		cclValues.ReservedLiteralFalse: func(c *cclValues.CCLCodeContext) *cclValues.CCLTypeUsage {
			return c.NewBuiltinTypeUsage(cclValues.TypeNameBool)
		},
	}
	reservedLiteralTokenToInternalValue = map[cclValues.CCLReservedLiteral]any{
		cclValues.ReservedLiteralNull:  nil,
		cclValues.ReservedLiteralNil:   nil,
		cclValues.ReservedLiteralNone:  nil,
		cclValues.ReservedLiteralTrue:  true,
		cclValues.ReservedLiteralFalse: false,
	}
)
