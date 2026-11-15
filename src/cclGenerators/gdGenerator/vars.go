package gdGenerator

import gValues "github.com/ccl-lang/ccl/src/core/globalValues"

var (
	supportedFileNameStyles = []gValues.NamingStyle{
		gValues.StylePascalCase,
		gValues.StyleSnakeCase,
		gValues.StyleCamelCase,
	}
)

var (
	packedArrayTypes = map[string]string{
		"uint8":   "PackedByteArray",
		"int32":   "PackedInt32Array",
		"int64":   "PackedInt64Array",
		"float32": "PackedFloat32Array",
		"float64": "PackedFloat64Array",
		"string":  "PackedStringArray",
		"Vector3": "PackedVector3Array",
	}

	LanguageAliases = []string{
		"gd",
		"godot",
		"gdscript",
	}

	CCLTypesToGdTypes = map[string]string{
		"int":      "int",
		"uint":     "int",
		"int8":     "int",
		"uint8":    "int",
		"int16":    "int",
		"uint16":   "int",
		"int32":    "int",
		"uint32":   "int",
		"int64":    "int",
		"uint64":   "int",
		"float":    "float",
		"float64":  "float",
		"float32":  "float",
		"Vector3":  "Vector3",
		"string":   "String",
		"bool":     "bool",
		"datetime": "int",
		"bytes":    "PackedByteArray",
	}
)
