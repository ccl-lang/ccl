package goGenerator

import (
	"fmt"
	"go/token"
	"strconv"

	"github.com/ccl-lang/ccl/src/inputLangs/cclInput/cclAttr"
	"github.com/ccl-lang/ccl/src/inputLangs/cclInput/cclValues"
)

func (c *GoGenerationContext) protobufFields(model *CCLModel) ([]protobufField, error) {
	if fields, ok := c.protobufModels[model]; ok {
		return fields, nil
	}

	fields := make([]protobufField, 0, len(model.Fields))
	used := map[int]bool{}
	next, presence := 1, 0
	for _, field := range model.Fields {
		info, err := c.protobufField(field, field.Type, next, cclAttr.AttrPbEncoding)
		if err != nil {
			return nil, fmt.Errorf("%s.%s: %w", model.Name, field.Name, err)
		}

		if attr := c.FindFieldAttribute(field, CurrentLanguage, cclAttr.AttrPbFieldId); attr != nil {
			if len(attr.Parameters) != 1 {
				return nil, fmt.Errorf(
					"%s.%s: PbFieldId requires one integer",
					model.Name,
					field.Name,
				)
			}
			switch attr.Parameters[0].GetValue().(type) {
			case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64:
			default:
				return nil, fmt.Errorf(
					"%s.%s: PbFieldId requires an integer",
					model.Name,
					field.Name,
				)
			}
			value, err := strconv.ParseInt(fmt.Sprint(attr.Parameters[0].GetValue()), 10, 32)
			if err != nil {
				return nil, fmt.Errorf(
					"%s.%s: PbFieldId requires an integer",
					model.Name,
					field.Name,
				)
			}

			info.Number = int(value)
		}

		if info.Number < 1 || info.Number > 536870911 ||
			info.Number >= 19000 && info.Number <= 19999 ||
			used[info.Number] {
			return nil, fmt.Errorf(
				"%s.%s: duplicate, reserved or invalid protobuf field ID %d",
				model.Name,
				field.Name,
				info.Number,
			)
		}
		used[info.Number] = true
		next = info.Number + 1
		info.Oneof, err = c.protobufStringAttribute(field, cclAttr.AttrPbOneof, "")
		if err != nil {
			return nil, err
		}

		if info.Oneof != "" {
			if !token.IsIdentifier(info.Oneof) {
				return nil, fmt.Errorf(
					"%s.%s: invalid oneof name %q",
					model.Name,
					field.Name,
					info.Oneof,
				)
			}

			if field.Type.IsArray() || field.Type.IsMap() {
				return nil, fmt.Errorf(
					"%s.%s: oneof members must be singular",
					model.Name,
					field.Name,
				)
			}

			if !field.Type.IsCustomTypeModel() {
				info.Presence = presence
				presence++
			}
		}
		info.Packed = field.Type.IsArray() && info.Wire != 2
		if attr := c.FindFieldAttribute(field, CurrentLanguage, cclAttr.AttrPbPacked); attr != nil {
			if len(attr.Parameters) != 1 {
				return nil, fmt.Errorf(
					"%s.%s: PbPacked requires one boolean",
					model.Name,
					field.Name,
				)
			}

			enabled, ok := attr.Parameters[0].GetValue().(bool)
			if !ok || !field.Type.IsArray() || info.Wire == 2 {
				return nil, fmt.Errorf(
					"%s.%s: PbPacked only applies to numeric/bool/enum arrays",
					model.Name,
					field.Name,
				)
			}
			info.Packed = enabled
		}
		fields = append(fields, info)
	}
	if c.protobufModels == nil {
		c.protobufModels = map[*CCLModel][]protobufField{}
	}
	c.protobufModels[model] = fields
	return fields, nil
}

func (c *GoGenerationContext) protobufField(
	field *CCLField,
	usage *cclValues.CCLTypeUsage,
	number int,
	attrName cclAttr.CCLAttributeName,
) (protobufField, error) {
	info := protobufField{
		Field:    field,
		Number:   number,
		Presence: -1,
	}
	if usage.IsMap() {
		args := usage.GetGenericArgs()
		key, err := c.protobufField(field, args[0], 1, cclAttr.AttrPbKeyEncoding)
		if err != nil {
			return info, err
		}

		value, err := c.protobufField(field, args[1], 2, cclAttr.AttrPbValueEncoding)
		if err != nil {
			return info, err
		}

		if args[1].IsMap() || args[1].IsArray() {
			return info, fmt.Errorf("protobuf maps cannot contain maps or arrays directly")
		}
		info.Key, info.Value, info.Wire = &key, &value, 2
		return info, nil
	}

	if usage.IsArray() {
		usage = usage.GetUnderlyingType()
	}

	kind := usage.GetName()
	if usage.IsCustomTypeEnum() {
		kind = usage.GetEnumBaseTypeName()
	}

	if usage.IsCustomTypeModel() {
		nested := usage.GetDefinition().GetModelDefinition()
		if !c.NeedsSerializationType(CurrentLanguage, nested, "protobuf") {
			return info, fmt.Errorf(
				"nested model %s must enable protobuf serialization",
				nested.Name,
			)
		}
		kind = "message"
	}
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
	encoding, err := c.protobufStringAttribute(field, attrName, kind)
	if err != nil {
		return info, err
	}

	allowed := encoding == kind ||
		usage.IsCustomTypeEnum() && kind == "int32" && encoding == "uint32" ||
		kind == "int32" && (encoding == "sint32" || encoding == "sfixed32") ||
		kind == "int64" && (encoding == "sint64" || encoding == "sfixed64") ||
		kind == "uint32" && encoding == "fixed32" ||
		kind == "uint64" && encoding == "fixed64"
	if !allowed {
		return info, fmt.Errorf("protobuf encoding %s does not match %s", encoding, kind)
	}
	switch encoding {
	case "int32", "int64", "uint32", "uint64", "sint32", "sint64", "bool":
		info.Wire = 0
	case "fixed64", "sfixed64", "double":
		info.Wire = 1
	case "string", "bytes", "message":
		info.Wire = 2
	case "fixed32", "sfixed32", "float":
		info.Wire = 5
	default:
		return info, fmt.Errorf("unsupported protobuf type %s", kind)
	}
	info.Encoding = encoding
	return info, nil
}

func (c *GoGenerationContext) protobufStringAttribute(
	field *CCLField,
	name cclAttr.CCLAttributeName,
	fallback string,
) (string, error) {
	attr := c.FindFieldAttribute(field, CurrentLanguage, name)
	if attr == nil {
		return fallback, nil
	}

	if len(attr.Parameters) == 1 {
		if value, ok := attr.Parameters[0].GetValue().(string); ok && value != "" {
			return value, nil
		}
	}

	return "", fmt.Errorf(
		"%s.%s: %s requires one nonempty string",
		field.OwnedBy.Name,
		field.Name,
		name,
	)
}
