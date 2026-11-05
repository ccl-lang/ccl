package globalValues

const (
	CurrentCCLVersion = "v0.0.5"
)

const (
	LanguageUnknown LanguageType = iota
	LanguageCCL
	LanguageGo
	LanguageGd
	LanguageCS
	LanguagePy
	LanguageJS
	LanguageTS
	LanguageRust
)

// naming styles
const (
	StyleOriginal   NamingStyle = "original"
	StylePascalCase NamingStyle = "PascalCase"
	StyleCamelCase  NamingStyle = "camelCase"
	StyleSnakeCase  NamingStyle = "snake_case"
	StyleKebabCase  NamingStyle = "kebab-case"
	StyleUpperCase  NamingStyle = "UPPER_CASE"
)

// binary serialization endian values
const (
	EndianLittle = "little"
	EndianBig    = "big"
)

// namespaces constants
const (
	DefaultMainNamespace = "main"
)
