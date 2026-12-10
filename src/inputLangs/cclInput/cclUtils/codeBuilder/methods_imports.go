package codeBuilder

// FormatImports formats the import section before building the complete file.
func (c *CodeBuilder) FormatImports(formatter func(string) string) *CodeBuilder {
	c.checkSection()
	imports := c.builders[SectionImports]
	formatted := formatter(imports.String())
	imports.Reset()
	imports.WriteString(formatted)
	return c
}
