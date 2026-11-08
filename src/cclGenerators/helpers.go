package cclGenerators

import (
	"fmt"
	gValues "github.com/ccl-lang/ccl/src/core/globalValues"
	"strings"
	"unicode"
)

func DoGenerateCode(options *CodeGenerationOptions) (*CodeGenerationResult, error) {
	if options == nil || options.CodeContext == nil {
		return nil, ErrMissingCodeContext
	}

	generatorFunc := CodeGenerators[strings.ToLower(options.TargetLanguage)]
	if generatorFunc == nil {
		return nil, ErrLanguageNotSupported
	}

	target := gValues.GetLanguageTypeFromName(options.TargetLanguage)
	if target != gValues.LanguageGo {
		base := &CodeGenerationBase{
			Options: options,
		}
		for _, definition := range base.GetGenerationTypeDefinitions() {
			if definition.IsCustomModel() &&
				base.NeedsSerializationType(target, definition.GetModelDefinition(), "protobuf") {
				if target == gValues.LanguageGd {
					wgodot, err := base.UsesWGodot(target, definition.GetModelDefinition())
					if err != nil {
						return nil, err
					}
					if wgodot {
						continue
					}
				}
				return nil, fmt.Errorf(
					"protobuf serialization requires Go or GDScript with UseWGodot(true) (requested %s)",
					options.TargetLanguage,
				)
			}
		}
	}

	return generatorFunc(options)
}

func isValidOutputFileGroup(group string) bool {
	if group == "" {
		return true
	}

	for _, currentRune := range group {
		if unicode.IsLetter(currentRune) ||
			unicode.IsDigit(currentRune) ||
			currentRune == '_' {
			continue
		}

		return false
	}

	return true
}
