package jsGenerator

import (
	"fmt"

	"github.com/ccl-lang/ccl/src/inputLangs/cclInput/cclValues"
)

func javaScriptBinaryPrimitive(usage *cclValues.CCLTypeUsage) (string, int, error) {
	switch javaScriptJsonStorageTypeName(usage) {
	case "int8":
		return "Int8", 1, nil
	case "uint8", "bool":
		return "Uint8", 1, nil
	case "int16":
		return "Int16", 2, nil
	case "uint16":
		return "Uint16", 2, nil
	case "int", "int32":
		return "Int32", 4, nil
	case "uint", "uint32":
		return "Uint32", 4, nil
	case "int64", "datetime":
		return "BigInt64", 8, nil
	case "uint64":
		return "BigUint64", 8, nil
	case "float", "float32":
		return "Float32", 4, nil
	case "float64":
		return "Float64", 8, nil
	}
	return "", 0, fmt.Errorf("JavaScript binary serialization does not support %s", usage.GetName())
}

func javaScriptBinaryMinimumSize(usage *cclValues.CCLTypeUsage) (int, error) {
	if usage.IsCustomTypeModel() {
		return 1, nil
	}
	if usage.GetName() == "string" || usage.GetName() == "bytes" || usage.IsArray() {
		return 4, nil
	}
	_, size, err := javaScriptBinaryPrimitive(usage)
	return size, err
}
