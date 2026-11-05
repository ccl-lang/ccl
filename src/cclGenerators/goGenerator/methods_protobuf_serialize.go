package goGenerator

import (
	"strconv"

	"github.com/ccl-lang/ccl/src/inputLangs/cclInput/cclUtils/codeBuilder"
)

func (c *GoGenerationContext) generateProtobufMethods(
	builder *codeBuilder.CodeBuilder,
	model *CCLModel,
) error {
	fields, err := c.protobufFields(model)
	if err != nil {
		return err
	}

	registerGoImport(builder, "fmt")
	registerGoImport(builder, "encoding/binary")
	if err := c.generateSerializeProtobuf(builder, model, fields); err != nil {
		return err
	}

	if err := c.generateDeserializeProtobuf(builder, model, fields); err != nil {
		return err
	}

	return c.generateProtobufPresence(builder, model, fields)
}

func (c *GoGenerationContext) generateSerializeProtobuf(
	builder *codeBuilder.CodeBuilder,
	model *CCLModel,
	fields []protobufField,
) error {
	builder.MapVarPairs("pbModel", model.Name)
	defer builder.UnmapVar("pbModel")
	builder.LineD("func (m *$pbModel) SerializeProtobuf() ([]byte, error) {").Indent().
		LineD("if m == nil { return nil, fmt.Errorf(\"cannot serialize nil $pbModel\") }").
		WriteLine("var data []byte")
	groups := map[string]bool{}
	for _, field := range fields {
		if field.Oneof == "" || groups[field.Oneof] {
			continue
		}
		groups[field.Oneof] = true
		builder.WriteLine("{").Indent().WriteLine("present := 0")
		for _, member := range fields {
			if member.Oneof != field.Oneof {
				continue
			}

			condition := protobufNonzero("m."+member.Field.Name, member)
			if member.Presence >= 0 {
				condition += " || " + protobufPresence(member)
			}
			builder.MapVarPairs("pbCondition", condition)
			builder.LineD("if $pbCondition { present++ }")
			builder.UnmapVar("pbCondition")
		}
		builder.MapVarPairs(
			"pbGroup",
			strconv.Quote(model.Name+"."+field.Oneof+": multiple oneof members set"),
		)
		builder.LineD("if present > 1 { return nil, fmt.Errorf($pbGroup) }")
		builder.UnmapVar("pbGroup")
		builder.Unindent().WriteLine("}")
	}
	for _, field := range fields {
		value := "m." + field.Field.Name
		builder.MapVarPairs("pbField", value)
		switch {
		case field.Key != nil:
			builder.LineD("for key, value := range $pbField {").Indent().WriteLine(
				"var entry []byte",
			)
			c.writeProtobufValue(builder, "entry", "key", *field.Key, true)
			c.writeProtobufValue(builder, "entry", "value", *field.Value, true)
			c.writeProtobufTag(builder, "data", field.Number, 2)
			builder.WriteLine("data = binary.AppendUvarint(data, uint64(len(entry)))").WriteLine(
				"data = append(data, entry...)",
			).Unindent().WriteLine(
				"}",
			)
		case field.Field.Type.IsArray():
			if field.Packed {
				builder.LineD("if len($pbField) != 0 {").Indent().WriteLine("var packed []byte").LineD(
					"for _, value := range $pbField {",
				).Indent()
				c.writeProtobufValue(builder, "packed", "value", field, false)
				builder.Unindent().WriteLine("}")
				c.writeProtobufTag(builder, "data", field.Number, 2)
				builder.WriteLine("data = binary.AppendUvarint(data, uint64(len(packed)))").WriteLine(
					"data = append(data, packed...)",
				).Unindent().WriteLine(
					"}",
				)
			} else {
				builder.LineD("for _, value := range $pbField {").Indent()
				c.writeProtobufValue(builder, "data", "value", field, true)
				builder.Unindent().WriteLine("}")
			}
		default:
			condition := protobufNonzero(value, field)
			if field.Presence >= 0 {
				condition += " || " + protobufPresence(field)
			}
			builder.MapVarPairs("pbCondition", condition)
			builder.LineD("if $pbCondition {").Indent()
			c.writeProtobufValue(builder, "data", value, field, true)
			builder.Unindent().WriteLine("}")
			builder.UnmapVar("pbCondition")
		}
		builder.UnmapVar("pbField")
	}
	builder.WriteLine("return data, nil").Unindent().WriteLine("}").NewLine()
	return nil
}

func (c *GoGenerationContext) writeProtobufTag(
	builder *codeBuilder.CodeBuilder,
	output string,
	number, wire int,
) {
	builder.MapVarPairs("pbOutput", output, "pbTag", strconv.Itoa(number<<3|wire))
	builder.LineD("$pbOutput = binary.AppendUvarint($pbOutput, $pbTag)")
	builder.UnmapVar("pbOutput", "pbTag")
}

func (c *GoGenerationContext) writeProtobufValue(
	builder *codeBuilder.CodeBuilder,
	output, value string,
	field protobufField,
	tag bool,
) {
	if tag {
		c.writeProtobufTag(builder, output, field.Number, field.Wire)
	}
	builder.MapVarPairs("pbOutput", output, "pbValue", value)
	defer builder.UnmapVar("pbOutput", "pbValue")
	switch field.Encoding {
	case "bool":
		builder.LineD(
			"if $pbValue { $pbOutput = append($pbOutput, 1) } else { $pbOutput = append($pbOutput, 0) }",
		)
	case "int32", "int64":
		builder.LineD("$pbOutput = binary.AppendUvarint($pbOutput, uint64(int64($pbValue)))")
	case "uint32":
		builder.LineD("$pbOutput = binary.AppendUvarint($pbOutput, uint64(uint32($pbValue)))")
	case "uint64":
		builder.LineD("$pbOutput = binary.AppendUvarint($pbOutput, uint64($pbValue))")
	case "sint32":
		builder.LineD(
			"$pbOutput = binary.AppendUvarint($pbOutput, uint64(uint32(int32($pbValue)<<1)^uint32(int32($pbValue)>>31)))",
		)
	case "sint64":
		builder.LineD(
			"$pbOutput = binary.AppendUvarint($pbOutput, uint64(int64($pbValue)<<1)^uint64(int64($pbValue)>>63))",
		)
	case "fixed32", "sfixed32":
		builder.LineD("$pbOutput = binary.LittleEndian.AppendUint32($pbOutput, uint32($pbValue))")
	case "fixed64", "sfixed64":
		builder.LineD("$pbOutput = binary.LittleEndian.AppendUint64($pbOutput, uint64($pbValue))")
	case "float":
		registerGoImport(builder, "math")
		builder.LineD(
			"$pbOutput = binary.LittleEndian.AppendUint32($pbOutput, math.Float32bits(float32($pbValue)))",
		)
	case "double":
		registerGoImport(builder, "math")
		builder.LineD(
			"$pbOutput = binary.LittleEndian.AppendUint64($pbOutput, math.Float64bits(float64($pbValue)))",
		)
	case "string", "bytes":
		if field.Encoding == "string" {
			registerGoImport(builder, "unicode/utf8")
			builder.LineD(
				"if !utf8.ValidString($pbValue) { return nil, fmt.Errorf(\"invalid protobuf UTF-8 string\") }",
			)
		}
		builder.LineD("$pbOutput = binary.AppendUvarint($pbOutput, uint64(len($pbValue)))").LineD(
			"$pbOutput = append($pbOutput, $pbValue...)",
		)
	case "message":
		builder.WriteLine("{").Indent().WriteLine("var nested []byte").LineD("if $pbValue != nil {").Indent().WriteLine(
			"var err error",
		).
			LineD(
				"nested, err = $pbValue.SerializeProtobuf()",
			).WriteLine(
			"if err != nil { return nil, err }",
		).Unindent().WriteLine(
			"}",
		).
			LineD(
				"$pbOutput = binary.AppendUvarint($pbOutput, uint64(len(nested)))",
			).LineD(
			"$pbOutput = append($pbOutput, nested...)",
		).Unindent().WriteLine(
			"}",
		)
	}
}
