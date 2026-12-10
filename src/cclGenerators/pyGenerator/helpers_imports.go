package pyGenerator

import (
	"slices"
	"strings"
)

// formatPythonImports groups the standard-library and relative imports emitted by this generator.
func formatPythonImports(content string) string {
	var directImports, fromImports, relativeImports []string
	for line := range strings.SplitSeq(strings.TrimSuffix(content, "\n"), "\n") {
		switch {
		case line == "":
			continue
		case strings.HasPrefix(line, "from ."):
			relativeImports = append(relativeImports, line)
		case strings.HasPrefix(line, "from "):
			fromImports = append(fromImports, line)
		default:
			directImports = append(directImports, line)
		}
	}

	var result strings.Builder
	for _, group := range [][]string{directImports, fromImports, relativeImports} {
		slices.SortFunc(group, func(left, right string) int {
			return strings.Compare(strings.ToLower(left), strings.ToLower(right))
		})
	}
	for _, line := range directImports {
		result.WriteString(line)
		result.WriteString("\n")
	}
	for _, line := range fromImports {
		result.WriteString(line)
		result.WriteString("\n")
	}
	if result.Len() > 0 && len(relativeImports) > 0 {
		result.WriteString("\n")
	}
	for _, line := range relativeImports {
		result.WriteString(line)
		result.WriteString("\n")
	}
	return result.String()
}
