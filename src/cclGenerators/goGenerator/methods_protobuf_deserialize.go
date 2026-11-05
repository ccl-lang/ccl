package goGenerator

import (
	"strconv"
	"strings"

	"github.com/ccl-lang/ccl/src/inputLangs/cclInput/cclUtils/codeBuilder"
	"github.com/ccl-lang/ccl/src/inputLangs/cclInput/cclValues"
)

func (c *GoGenerationContext) generateDeserializeProtobuf(
	builder *codeBuilder.CodeBuilder,
	model *CCLModel,
	fields []protobufField,
) error {
	builder.MapVarPairs("pbModel", model.Name)
	defer builder.UnmapVar("pbModel")
	builder.LineD("func (m *$pbModel) DeserializeProtobuf(data []byte) error {").Indent().
		LineD("if m == nil { return fmt.Errorf(\"cannot deserialize into nil $pbModel\") }").
		LineD("*m = $pbModel{}").WriteLine("return m.mergeProtobuf(data, 0)").Unindent().WriteLine(
		"}",
	).NewLine().
		LineD(
			"func (m *$pbModel) mergeProtobuf(data []byte, depth int) error {",
		).Indent().
		WriteLine(
			"if depth > 100 { return fmt.Errorf(\"protobuf nesting exceeds 100 messages\") }",
		).
		WriteLine(
			"for len(data) != 0 {",
		).Indent()
	writeProtobufReadField(builder)
	builder.WriteLine("switch tag >> 3 {").Indent()
	for _, field := range fields {
		builder.MapVarPairs("pbNumber", strconv.Itoa(field.Number))
		builder.LineD("case $pbNumber:").Indent()
		builder.UnmapVar("pbNumber")
		if field.Key != nil {
			if err := c.readProtobufMap(builder, field); err != nil {
				return err
			}
		} else if field.Field.Type.IsArray() && field.Wire != 2 {
			builder.WriteLine("if wire == 2 {").Indent().WriteLine("for len(wireBytes) != 0 {").Indent()
			writeProtobufPackedValue(builder, field)
			if err := c.assignProtobufValue(
				builder,
				field,
				field.Field.Type.GetUnderlyingType(),
				"m."+field.Field.Name,
				true,
			); err != nil {
				return err
			}

			builder.Unindent().WriteLine("}").Unindent().WriteLine("} else {").Indent()
			writeProtobufWireCheck(builder, field.Wire)
			if err := c.assignProtobufValue(
				builder,
				field,
				field.Field.Type.GetUnderlyingType(),
				"m."+field.Field.Name,
				true,
			); err != nil {
				return err
			}

			builder.Unindent().WriteLine("}")
		} else {
			writeProtobufWireCheck(builder, field.Wire)
			c.clearProtobufSiblings(builder, field)
			usage := field.Field.Type
			if usage.IsArray() {
				usage = usage.GetUnderlyingType()
			}

			if err := c.assignProtobufValue(
				builder,
				field,
				usage,
				"m."+field.Field.Name,
				field.Field.Type.IsArray(),
			); err != nil {
				return err
			}

			if field.Presence >= 0 {
				writeProtobufPresenceBit(builder, field, true)
			}
		}
		builder.Unindent()
	}
	builder.Unindent().WriteLine("}").Unindent().WriteLine("}").WriteLine("return nil").Unindent().WriteLine(
		"}",
	).NewLine()
	return nil
}

func (c *GoGenerationContext) assignProtobufValue(
	builder *codeBuilder.CodeBuilder,
	field protobufField,
	usage *cclValues.CCLTypeUsage,
	target string,
	repeated bool,
) error {
	goType, err := c.getGoTypeForUsage(usage, field.Field)
	if err != nil {
		return err
	}

	expression := goType + "(wireValue)"
	switch field.Encoding {
	case "sint32":
		expression = goType + "(int32(uint32(wireValue)>>1) ^ -int32(uint32(wireValue)&1))"
	case "sint64":
		expression = goType + "(int64(wireValue>>1) ^ -int64(wireValue&1))"
	case "bool":
		expression = "wireValue != 0"
	case "float":
		registerGoImport(builder, "math")
		expression = "math.Float32frombits(uint32(wireValue))"
	case "double":
		registerGoImport(builder, "math")
		expression = "math.Float64frombits(wireValue)"
	case "string":
		registerGoImport(builder, "unicode/utf8")
		builder.WriteLine(
			"if !utf8.Valid(wireBytes) { return fmt.Errorf(\"invalid protobuf UTF-8 string\") }",
		)
		expression = "string(wireBytes)"
	case "bytes":
		expression = "append([]byte{}, wireBytes...)"
	case "message":
		builder.MapVarPairs("pbTarget", target, "pbNestedType", strings.TrimPrefix(goType, "*"))
		if repeated {
			builder.LineD("nested := &$pbNestedType{}").WriteLine(
				"if err := nested.mergeProtobuf(wireBytes, depth+1); err != nil { return err }",
			).
				LineD(
					"$pbTarget = append($pbTarget, nested)",
				)
		} else {
			builder.LineD("if $pbTarget == nil { $pbTarget = &$pbNestedType{} }").
				LineD(
					"if err := $pbTarget.mergeProtobuf(wireBytes, depth+1); err != nil { return err }",
				)
		}
		builder.UnmapVar("pbTarget", "pbNestedType")
		return nil
	}
	builder.MapVarPairs("pbTarget", target, "pbDecoded", expression)
	if repeated {
		builder.LineD("$pbTarget = append($pbTarget, $pbDecoded)")
	} else {
		builder.LineD("$pbTarget = $pbDecoded")
	}
	builder.UnmapVar("pbTarget", "pbDecoded")
	return nil
}

func (c *GoGenerationContext) readProtobufMap(
	builder *codeBuilder.CodeBuilder,
	field protobufField,
) error {
	writeProtobufWireCheck(builder, 2)
	args := field.Field.Type.GetGenericArgs()
	keyType, err := c.getGoTypeForUsage(args[0], field.Field)
	if err != nil {
		return err
	}

	valueType, err := c.getGoTypeForUsage(args[1], field.Field)
	if err != nil {
		return err
	}

	builder.MapVarPairs(
		"pbKeyType",
		keyType,
		"pbValueType",
		valueType,
		"pbMap",
		"m."+field.Field.Name,
	)
	builder.LineD("var key $pbKeyType").LineD("var value $pbValueType").WriteLine("{").Indent().
		WriteLine("data := wireBytes").WriteLine("for len(data) != 0 {").Indent()
	writeProtobufReadField(builder)
	builder.WriteLine("switch tag >> 3 {").Indent().WriteLine("case 1:").Indent()
	writeProtobufWireCheck(builder, field.Key.Wire)
	if err := c.assignProtobufValue(builder, *field.Key, args[0], "key", false); err != nil {
		return err
	}

	builder.Unindent().WriteLine("case 2:").Indent()
	writeProtobufWireCheck(builder, field.Value.Wire)
	if err := c.assignProtobufValue(builder, *field.Value, args[1], "value", false); err != nil {
		return err
	}

	builder.Unindent().Unindent().WriteLine("}").Unindent().WriteLine("}").Unindent().WriteLine("}").
		LineD(
			"if $pbMap == nil { $pbMap = make(map[$pbKeyType]$pbValueType) }",
		).LineD(
		"$pbMap[key] = value",
	)
	builder.UnmapVar("pbKeyType", "pbValueType", "pbMap")
	return nil
}
