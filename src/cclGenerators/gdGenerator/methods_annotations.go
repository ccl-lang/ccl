package gdGenerator

import (
	"fmt"
	"strconv"

	"github.com/ccl-lang/ccl/src/inputLangs/cclInput/cclAttr"
	"github.com/ccl-lang/ccl/src/inputLangs/cclInput/cclUtils/codeBuilder"
	"github.com/ccl-lang/ccl/src/inputLangs/cclInput/cclValues"
)

func (c *GDScriptGenerationContext) generateWireAnnotations(
	builder *codeBuilder.CodeBuilder,
	model *CCLModel,
	field *CCLField,
	index int,
	next *int,
) error {
	if c.NeedsSerializationType(CurrentLanguage, model, "protobuf") {
		id := *next
		if attr := c.FindFieldAttribute(field, CurrentLanguage, cclAttr.AttrPbFieldId); attr != nil {
			if len(attr.Parameters) != 1 {
				return fmt.Errorf("%s.%s: PbFieldId requires one integer", model.Name, field.Name)
			}

			value, err := strconv.Atoi(fmt.Sprint(attr.Parameters[0].GetValue()))
			if err != nil {
				return fmt.Errorf("%s.%s: invalid PbFieldId", model.Name, field.Name)
			}

			id = value
		}
		*next = id + 1
		builder.MapVarPairs("id", strconv.Itoa(id))
		builder.LineD("@PbFieldId($id)")
		builder.UnmapVar("id")
		if field.Type.IsMap() {
			args := field.Type.GetGenericArgs()
			if err := c.generateWireType(builder, field, args[0], cclAttr.AttrPbKeyEncoding); err != nil {
				return err
			}

			if err := c.generateWireType(builder, field, args[1], cclAttr.AttrPbValueEncoding); err != nil {
				return err
			}
		} else {
			usage := field.Type
			if usage.IsArray() {
				usage = usage.GetUnderlyingType()
			}

			if err := c.generateWireType(builder, field, usage, cclAttr.AttrPbEncoding); err != nil {
				return err
			}
		}
		for _, name := range []cclAttr.CCLAttributeName{cclAttr.AttrPbPacked, cclAttr.AttrPbOneof} {
			if attr := c.FindFieldAttribute(field, CurrentLanguage, name); attr != nil {
				if len(attr.Parameters) != 1 {
					return fmt.Errorf(
						"%s.%s: %s requires one parameter",
						model.Name,
						field.Name,
						name,
					)
				}
				builder.MapVarPairs(
					"annotation",
					string(name),
					"value",
					gdDefaultLiteral(attr.Parameters[0].GetValue()),
				)
				builder.LineD("@$annotation($value)")
				builder.UnmapVar("annotation", "value")
			}
		}
	}

	if c.NeedsBinarySerialization(CurrentLanguage, model) {
		usage := field.Type
		if usage.IsArray() {
			usage = usage.GetUnderlyingType()
		}
		builder.MapVarPairs("order", strconv.Itoa(index))
		builder.LineD("@BinaryFieldOrder($order)")
		builder.UnmapVar("order")
		if err := c.generateWireType(builder, field, usage, "BinaryFieldType"); err != nil {
			return err
		}
	}

	if c.NeedsJsonSerialization(CurrentLanguage, model) {
		if field.IsArray() && field.Type.GetUnderlyingType().GetName() == cclValues.TypeNameUint8 {
			builder.WriteLine("@JsonEncoding(\"uint8\")")
		}

		name, err := c.GetJsonFieldName(CurrentLanguage, model, field)
		if err != nil {
			return err
		}

		builder.MapVarPairs("name", strconv.Quote(name))
		builder.LineD("@JsonPropertyName($name)")
		builder.UnmapVar("name")
	}

	return nil
}

func (c *GDScriptGenerationContext) generateWireType(
	builder *codeBuilder.CodeBuilder,
	field *CCLField,
	usage *cclValues.CCLTypeUsage,
	attribute cclAttr.CCLAttributeName,
) error {
	kind := gdStorageTypeName(usage)
	if usage.IsCustomTypeModel() {
		kind = "message"
	}

	if attribute == "BinaryFieldType" && kind == "float" {
		kind = "float64"
	}

	if attribute != "BinaryFieldType" {
		switch kind {
		case "int", "int8", "int16":
			kind = "int32"
		case "uint", "uint8", "uint16":
			kind = "uint32"
		case "float32":
			kind = "float"
		case "float", "float64":
			kind = "double"
		}
		if attr := c.FindFieldAttribute(field, CurrentLanguage, attribute); attr != nil {
			if len(attr.Parameters) != 1 {
				return fmt.Errorf(
					"%s.%s: %s requires one encoding",
					field.OwnedBy.Name,
					field.Name,
					attribute,
				)
			}
			kind = attr.Parameters[0].GetAsString()
		}
	}
	builder.MapVarPairs("annotation", string(attribute), "kind", strconv.Quote(kind))
	builder.LineD("@$annotation($kind)")
	builder.UnmapVar("annotation", "kind")
	return nil
}
