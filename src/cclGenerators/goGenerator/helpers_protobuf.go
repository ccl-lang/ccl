package goGenerator

import "strconv"

func protobufNonzero(value string, field protobufField) string {
	switch field.Encoding {
	case "bool":
		return value
	case "string", "bytes":
		return "len(" + value + ") != 0"
	case "message":
		return value + " != nil"
	default:
		return value + " != 0"
	}
}

func protobufPresence(field protobufField) string {
	return "m.protobufPresence[" + strconv.Itoa(field.Presence/64) + "] & (uint64(1) << " + strconv.Itoa(
		field.Presence%64,
	) + ") != 0"
}
