package jsGenerator

import (
	"strconv"

	"github.com/ALiwoto/ssg/ssg/caseUtils"
	gValues "github.com/ccl-lang/ccl/src/core/globalValues"
	"github.com/ccl-lang/ccl/src/inputLangs/cclInput/cclUtils/codeBuilder"
)

func (c *JavaScriptGenerationContext) generateBinaryMethods(model *CCLModel, builder *codeBuilder.CodeBuilder) error {
	endian, err := c.GetBinarySerializationEndian(LanguageName, model)
	if err != nil {
		return err
	}
	strict, err := c.UsesStrictBinaryParsing(LanguageName, model)
	if err != nil {
		return err
	}
	fallback := "result"
	if strict {
		fallback = "null"
	}
	builder.MapVarPairs("binaryModel", model.Name, "littleEndian", strconv.FormatBool(endian != gValues.EndianBig), "binaryFallback", fallback)
	defer builder.UnmapVar("binaryModel", "littleEndian", "binaryFallback")
	builder.NewLine().WriteLine("serializeBinary() {").Indent()
	builder.WriteLine("const buffer = [];").WriteLine("const view = new DataView(new ArrayBuffer(8));")
	for _, field := range model.Fields {
		builder.WriteLine("{").Indent()
		if err := c.writeBinaryValue(builder, field.Type, "this."+caseUtils.ToCamelCase(field.Name)); err != nil {
			return err
		}
		builder.Unindent().WriteLine("}")
	}
	builder.WriteLine("return new Uint8Array(buffer);").Unindent().WriteLine("}").NewLine()
	builder.WriteLine("static deserializeBinary(data) {").Indent()
	builder.LineD("const result = new $binaryModel();")
	builder.LineD("if (!(data instanceof Uint8Array)) return $binaryFallback;")
	builder.WriteLine("const view = new DataView(data.buffer, data.byteOffset, data.byteLength);")
	builder.WriteLine("let offset = 0;").WriteLine("try {").Indent()
	for _, field := range model.Fields {
		builder.WriteLine("{").Indent()
		if err := c.readBinaryValue(builder, field.Type, "result."+caseUtils.ToCamelCase(field.Name)); err != nil {
			return err
		}
		builder.Unindent().WriteLine("}")
	}
	if strict {
		builder.WriteLine("if (offset !== data.length) return null;")
	}
	builder.Unindent().WriteLine("} catch {").Indent().LineD("return $binaryFallback;")
	builder.Unindent().WriteLine("}").WriteLine("return result;").Unindent().WriteLine("}").NewLine()
	return nil
}
