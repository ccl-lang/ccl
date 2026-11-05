package cclValues

// general ccl type names
const (
	TypeNameString   = "string"
	TypeNameBytes    = "bytes"
	TypeNameInt      = "int"
	TypeNameInt8     = "int8"
	TypeNameInt16    = "int16"
	TypeNameInt32    = "int32"
	TypeNameInt64    = "int64"
	TypeNameUint     = "uint"
	TypeNameUint8    = "uint8"
	TypeNameUint16   = "uint16"
	TypeNameUint32   = "uint32"
	TypeNameUint64   = "uint64"
	TypeNameFloat    = "float"
	TypeNameFloat32  = "float32"
	TypeNameFloat64  = "float64"
	TypeNameVector3  = "Vector3"
	TypeNameBool     = "bool"
	TypeNameDateTime = "datetime"
	TypeNamePointer  = "pointer"
	TypeNameArray    = "array"
	TypeNameMap      = "map"
)

// general ccl keyword names
const (
	KeywordNameImport    = "import"
	KeywordNameModel     = "model"
	KeywordNameNamespace = "namespace"
	KeywordNameEnum      = "enum"
)

// ccl type flags.
const (
	TypeFlagBuiltIn cclTypeFlag = 1 << iota
	TypeFlagArray
	TypeFlagMap
	TypeFlagPointer
	TypeFlagAlias
	TypeFlagImmutable
	TypeFlagCustomModel
	TypeFlagCustomEnum
)

// ccl default namespace values
const (
	NamespaceBuiltin = "builtin"
)

const (
	ReservedLiteralTrue     = "true"
	ReservedLiteralFalse    = "false"
	ReservedLiteralNull     = "null"
	ReservedLiteralNil      = "nil"
	ReservedLiteralNone     = "None"
	ReservedLiteralSelf     = "self"
	ReservedLiteralSuper    = "super"
	ReservedLiteralThis     = "this"
	ReservedLiteralNaN      = "NaN"
	ReservedLiteralInfinity = "Infinity"
)
