package jsGenerator

import (
	"strconv"
	"strings"

	"github.com/ccl-lang/ccl/src/inputLangs/cclInput/cclUtils/codeBuilder"
	"github.com/ccl-lang/ccl/src/inputLangs/cclInput/cclValues"
)

func (c *JavaScriptGenerationContext) writeBinaryValue(builder *codeBuilder.CodeBuilder, usage *cclValues.CCLTypeUsage, expression string) error {
	if usage.IsArray() {
		builder.MapVarPairs("arrayValue", expression)
		builder.LineD("view.setUint32(0, $arrayValue.length, $littleEndian);")
		builder.WriteLine("for (let index = 0; index < 4; index++) buffer.push(view.getUint8(index));")
		builder.LineD("for (const item of $arrayValue) {").Indent()
		if err := c.writeBinaryValue(builder, usage.GetUnderlyingType(), "item"); err != nil {
			return err
		}
		builder.Unindent().WriteLine("}")
		builder.UnmapVar("arrayValue")
		return nil
	}
	if usage.IsCustomTypeModel() {
		builder.MapVarPairs("nestedValue", expression)
		builder.LineD("if ($nestedValue === null || $nestedValue === undefined) {").Indent().WriteLine("buffer.push(0);")
		builder.Unindent().WriteLine("} else {").Indent().WriteLine("buffer.push(1);")
		builder.LineD("const bytes = $nestedValue.serializeBinary();")
		c.writeBinaryBytes(builder)
		builder.Unindent().WriteLine("}")
		builder.UnmapVar("nestedValue")
		return nil
	}
	if usage.GetName() == "string" || usage.GetName() == "bytes" {
		builder.MapVarPairs("bytesValue", expression)
		if usage.GetName() == "string" {
			builder.LineD("const bytes = new TextEncoder().encode($bytesValue);")
		} else {
			builder.LineD("const bytes = $bytesValue;")
		}
		c.writeBinaryBytes(builder)
		builder.UnmapVar("bytesValue")
		return nil
	}
	method, size, err := javaScriptBinaryPrimitive(usage)
	if err != nil {
		return err
	}
	if strings.HasPrefix(method, "Big") {
		expression = "BigInt(" + expression + ")"
	} else if usage.GetName() == "bool" {
		expression = expression + " ? 1 : 0"
	}
	builder.MapVarPairs("primitiveMethod", method, "primitiveValue", expression, "primitiveSize", strconv.Itoa(size))
	builder.LineD("view.set$primitiveMethod(0, $primitiveValue, $littleEndian);")
	builder.LineD("for (let index = 0; index < $primitiveSize; index++) buffer.push(view.getUint8(index));")
	builder.UnmapVar("primitiveMethod", "primitiveValue", "primitiveSize")
	return nil
}

func (c *JavaScriptGenerationContext) writeBinaryBytes(builder *codeBuilder.CodeBuilder) {
	builder.LineD("view.setUint32(0, bytes.length, $littleEndian);")
	builder.WriteLine("for (let index = 0; index < 4; index++) buffer.push(view.getUint8(index));")
	builder.WriteLine("for (const byte of bytes) buffer.push(byte);")
}

func (c *JavaScriptGenerationContext) readBinaryValue(builder *codeBuilder.CodeBuilder, usage *cclValues.CCLTypeUsage, target string) error {
	if usage.IsArray() {
		element := usage.GetUnderlyingType()
		minimum, err := javaScriptBinaryMinimumSize(element)
		if err != nil {
			return err
		}
		builder.MapVarPairs("arrayTarget", target, "minimumSize", strconv.Itoa(minimum))
		builder.LineD("const count = view.getUint32(offset, $littleEndian);").WriteLine("offset += 4;")
		builder.LineD("if (count > Math.floor((data.length - offset) / $minimumSize)) return $binaryFallback;")
		builder.LineD("$arrayTarget = [];").WriteLine("for (let index = 0; index < count; index++) {").Indent()
		builder.WriteLine("let item;")
		if err := c.readBinaryValue(builder, element, "item"); err != nil {
			return err
		}
		builder.LineD("$arrayTarget.push(item);").Unindent().WriteLine("}")
		builder.UnmapVar("arrayTarget", "minimumSize")
		return nil
	}
	if usage.IsCustomTypeModel() {
		builder.MapVarPairs("nestedTarget", target, "nestedType", usage.GetName())
		builder.WriteLine("const present = view.getUint8(offset++);")
		builder.WriteLine("if (present === 0) {").Indent().LineD("$nestedTarget = null;")
		builder.Unindent().WriteLine("} else if (present === 1) {").Indent()
		c.readBinaryBytes(builder)
		builder.LineD("$nestedTarget = $nestedType.deserializeBinary(bytes);")
		builder.LineD("if ($nestedTarget === null) return $binaryFallback;")
		builder.Unindent().WriteLine("} else {").Indent().LineD("return $binaryFallback;")
		builder.Unindent().WriteLine("}")
		builder.UnmapVar("nestedTarget", "nestedType")
		return nil
	}
	if usage.GetName() == "string" || usage.GetName() == "bytes" {
		c.readBinaryBytes(builder)
		builder.MapVarPairs("bytesTarget", target)
		if usage.GetName() == "string" {
			builder.LineD("$bytesTarget = new TextDecoder().decode(bytes);")
		} else {
			builder.LineD("$bytesTarget = bytes.slice();")
		}
		builder.UnmapVar("bytesTarget")
		return nil
	}
	method, size, err := javaScriptBinaryPrimitive(usage)
	if err != nil {
		return err
	}
	suffix := ""
	if usage.GetName() == "bool" {
		suffix = " !== 0"
	}
	builder.MapVarPairs("primitiveMethod", method, "primitiveTarget", target, "primitiveSize", strconv.Itoa(size), "primitiveSuffix", suffix)
	builder.LineD("$primitiveTarget = view.get$primitiveMethod(offset, $littleEndian)$primitiveSuffix;")
	builder.LineD("offset += $primitiveSize;")
	builder.UnmapVar("primitiveMethod", "primitiveTarget", "primitiveSize", "primitiveSuffix")
	return nil
}

func (c *JavaScriptGenerationContext) readBinaryBytes(builder *codeBuilder.CodeBuilder) {
	builder.LineD("const length = view.getUint32(offset, $littleEndian);").WriteLine("offset += 4;")
	builder.LineD("if (length > data.length - offset) return $binaryFallback;")
	builder.WriteLine("const bytes = data.subarray(offset, offset + length);").WriteLine("offset += length;")
}
