package goGenerator

import (
	"github.com/ccl-lang/ccl/src/inputLangs/cclInput/cclUtils/codeBuilder"
	"strconv"
)

// Consume each wire value once before dispatching by field number. Unknown fields
// take the same bounded path and are skipped without reflection or allocations.
func writeProtobufReadField(builder *codeBuilder.CodeBuilder) {
	builder.WriteLine("tag, read := binary.Uvarint(data)").
		WriteLine(
			"if read <= 0 || tag >> 3 == 0 || tag >> 3 > 536870911 { return fmt.Errorf(\"invalid protobuf tag\") }",
		).
		WriteLine(
			"data = data[read:]",
		).WriteLine(
		"wire := tag & 7",
	).
		WriteLine(
			"var wireValue uint64",
		).WriteLine(
		"var wireBytes []byte",
	).
		WriteLine(
			"switch wire {",
		).Indent().
		WriteLine(
			"case 0:",
		).Indent().WriteLine(
		"wireValue, read = binary.Uvarint(data)",
	).
		WriteLine(
			"if read <= 0 { return fmt.Errorf(\"invalid protobuf varint\") }",
		).WriteLine(
		"data = data[read:]",
	).Unindent().
		WriteLine(
			"case 1:",
		).Indent().WriteLine(
		"if len(data) < 8 { return fmt.Errorf(\"truncated protobuf fixed64\") }",
	).
		WriteLine(
			"wireValue = binary.LittleEndian.Uint64(data)",
		).WriteLine(
		"data = data[8:]",
	).Unindent().
		WriteLine(
			"case 2:",
		).Indent().WriteLine(
		"length, size := binary.Uvarint(data)",
	).
		WriteLine(
			"if size <= 0 || length > uint64(len(data)-size) { return fmt.Errorf(\"invalid protobuf length\") }",
		).
		WriteLine(
			"data = data[size:]",
		).WriteLine(
		"wireBytes = data[:int(length)]",
	).WriteLine(
		"data = data[int(length):]",
	).Unindent().
		WriteLine(
			"case 5:",
		).Indent().WriteLine(
		"if len(data) < 4 { return fmt.Errorf(\"truncated protobuf fixed32\") }",
	).
		WriteLine(
			"wireValue = uint64(binary.LittleEndian.Uint32(data))",
		).WriteLine(
		"data = data[4:]",
	).Unindent().
		WriteLine(
			"default:",
		).Indent().WriteLine(
		"return fmt.Errorf(\"unsupported protobuf wire type %d\", wire)",
	).Unindent().
		Unindent().WriteLine(
		"}",
	).WriteLine(
		"_ = wireValue",
	).WriteLine(
		"_ = wireBytes",
	)
}

func writeProtobufWireCheck(builder *codeBuilder.CodeBuilder, wire int) {
	builder.MapVarPairs("pbWire", strconv.Itoa(wire))
	builder.LineD(
		"if wire != $pbWire { return fmt.Errorf(\"unexpected wire type %d for protobuf field %d\", wire, tag >> 3) }",
	)
	builder.UnmapVar("pbWire")
}

func writeProtobufPackedValue(builder *codeBuilder.CodeBuilder, field protobufField) {
	switch field.Wire {
	case 0:
		builder.WriteLine("wireValue, read := binary.Uvarint(wireBytes)").
			WriteLine("if read <= 0 { return fmt.Errorf(\"invalid packed protobuf varint\") }").WriteLine(
			"wireBytes = wireBytes[read:]",
		)
	case 1:
		builder.WriteLine(
			"if len(wireBytes) < 8 { return fmt.Errorf(\"truncated packed protobuf fixed64\") }",
		).
			WriteLine(
				"wireValue := binary.LittleEndian.Uint64(wireBytes)",
			).WriteLine(
			"wireBytes = wireBytes[8:]",
		)
	case 5:
		builder.WriteLine(
			"if len(wireBytes) < 4 { return fmt.Errorf(\"truncated packed protobuf fixed32\") }",
		).
			WriteLine(
				"wireValue := uint64(binary.LittleEndian.Uint32(wireBytes))",
			).WriteLine(
			"wireBytes = wireBytes[4:]",
		)
	}
}

func writeProtobufPresenceBit(builder *codeBuilder.CodeBuilder, field protobufField, present bool) {
	operation := "|="
	if !present {
		operation = "&^="
	}
	builder.MapVarPairs(
		"pbWord",
		strconv.Itoa(field.Presence/64),
		"pbBit",
		strconv.Itoa(field.Presence%64),
		"pbOperation",
		operation,
	)
	builder.LineD("m.protobufPresence[$pbWord] $pbOperation uint64(1) << $pbBit")
	builder.UnmapVar("pbWord", "pbBit", "pbOperation")
}
