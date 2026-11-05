package goGenerator

import (
	"strconv"

	"github.com/ccl-lang/ccl/src/inputLangs/cclInput/cclUtils/codeBuilder"
)

func (c *GoGenerationContext) generateProtobufPresence(
	builder *codeBuilder.CodeBuilder,
	model *CCLModel,
	fields []protobufField,
) error {
	for _, field := range fields {
		if field.Oneof == "" {
			continue
		}

		goType, err := c.getGoTypeForField(field.Field)
		if err != nil {
			return err
		}

		builder.MapVarPairs("pbModel", model.Name, "pbName", field.Field.Name, "pbType", goType)
		condition := protobufNonzero("m."+field.Field.Name, field)
		if field.Presence >= 0 {
			condition += " || " + protobufPresence(field)
		}
		builder.MapVarPairs("pbCondition", condition)
		builder.LineD("func (m *$pbModel) Has$pbName() bool {").Indent().
			LineD("return m != nil && ($pbCondition)").Unindent().WriteLine("}").NewLine().
			LineD("func (m *$pbModel) Set$pbName(value $pbType) {").Indent()
		c.clearProtobufSiblings(builder, field)
		builder.LineD("m.$pbName = value")
		if field.Presence >= 0 {
			writeProtobufPresenceBit(builder, field, true)
		}
		builder.Unindent().WriteLine("}").NewLine().LineD("func (m *$pbModel) Clear$pbName() {").Indent().
			LineD(
				"var zero $pbType",
			).LineD(
			"m.$pbName = zero",
		)
		if field.Presence >= 0 {
			writeProtobufPresenceBit(builder, field, false)
		}
		builder.Unindent().WriteLine("}").NewLine()
		builder.UnmapVar("pbModel", "pbName", "pbType", "pbCondition")
	}
	groups := map[string]bool{}
	for _, field := range fields {
		if field.Oneof == "" || groups[field.Oneof] {
			continue
		}
		groups[field.Oneof] = true
		builder.MapVarPairs("pbModel", model.Name, "pbGroup", field.Oneof)
		builder.LineD("func (m *$pbModel) clearProtobufOneof_$pbGroup(keep int) {").Indent()
		for _, sibling := range fields {
			if sibling.Oneof != field.Oneof {
				continue
			}

			value := "0"
			switch sibling.Encoding {
			case "string":
				value = `""`
			case "bytes", "message":
				value = "nil"
			case "bool":
				value = "false"
			}
			builder.MapVarPairs(
				"pbNumber",
				strconv.Itoa(sibling.Number),
				"pbSibling",
				sibling.Field.Name,
				"pbZero",
				value,
			)
			builder.LineD("if keep != $pbNumber {").Indent().LineD("m.$pbSibling = $pbZero")
			if sibling.Presence >= 0 {
				writeProtobufPresenceBit(builder, sibling, false)
			}
			builder.Unindent().WriteLine("}")
			builder.UnmapVar("pbNumber", "pbSibling", "pbZero")
		}
		builder.Unindent().WriteLine("}").NewLine()
		builder.UnmapVar("pbModel", "pbGroup")
	}
	return nil
}

func (c *GoGenerationContext) clearProtobufSiblings(
	builder *codeBuilder.CodeBuilder,
	field protobufField,
) {
	if field.Oneof == "" {
		return
	}
	builder.MapVarPairs("pbGroup", field.Oneof, "pbNumber", strconv.Itoa(field.Number))
	builder.LineD("m.clearProtobufOneof_$pbGroup($pbNumber)")
	builder.UnmapVar("pbGroup", "pbNumber")
}
