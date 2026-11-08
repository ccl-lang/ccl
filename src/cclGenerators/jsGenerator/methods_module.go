package jsGenerator

import (
	"fmt"

	"github.com/ccl-lang/ccl/src/inputLangs/cclInput/cclUtils/codeBuilder"
)

func (c *JavaScriptGenerationContext) configureModuleFormat() error {
	attribute := c.GetGlobalAttribute(LanguageName, "JavaScriptModuleFormat")
	if attribute == nil {
		return nil
	}
	parameter := attribute.GetParamAt(0)
	if parameter == nil {
		return fmt.Errorf("JavaScriptModuleFormat requires \"esm\" or \"commonjs\"")
	}
	switch parameter.GetAsString() {
	case "esm":
		c.CommonJS = false
	case "commonjs":
		c.CommonJS = true
	default:
		return fmt.Errorf("JavaScriptModuleFormat requires \"esm\" or \"commonjs\"")
	}
	return nil
}

func (c *JavaScriptGenerationContext) exportPrefix() string {
	if c.CommonJS {
		return ""
	}
	return "export "
}

func (c *JavaScriptGenerationContext) exportCommonJS(builder *codeBuilder.CodeBuilder, name string) {
	if c.CommonJS {
		builder.MapVarPairs("exportName", name)
		builder.LineD("exports.$exportName = $exportName;")
		builder.UnmapVar("exportName")
	}
}

func (c *JavaScriptGenerationContext) importJavaScript(builder *codeBuilder.CodeBuilder, name, file string) {
	if c.CommonJS {
		builder.DoImport(name, "const { "+name+" } = require('./"+file+".js');")
	} else {
		builder.DoImport(name, "import { "+name+" } from './"+file+".js';")
	}
}
