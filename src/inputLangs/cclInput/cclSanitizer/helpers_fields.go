package cclSanitizer

import (
	gValues "github.com/ccl-lang/ccl/src/core/globalValues"
	"github.com/ccl-lang/ccl/src/inputLangs/cclInput/cclAst"
	"github.com/ccl-lang/ccl/src/inputLangs/cclInput/cclErrors"
	"github.com/ccl-lang/ccl/src/inputLangs/cclInput/cclValues"
)

// SanitizeCCLDeclarations resolves a standalone file. Import graphs register all
// files first so forward references and cyclic imports share the same types.
func SanitizeCCLDeclarations(ctx *cclValues.CCLCodeContext, ast *cclAst.CCLFileAST) (*cclValues.SourceCodeDefinition, error) {
	definition, err := RegisterCCLDeclarations(ctx, ast)
	if err != nil {
		return nil, err
	}
	if err := ResolveCCLFields(definition, ast); err != nil {
		return nil, err
	}
	return definition, nil
}

// ResolveCCLFields fills registered model definitions after the declaration pass.
func ResolveCCLFields(definition *cclValues.SourceCodeDefinition, ast *cclAst.CCLFileAST) error {
	ctx := definition.CodeContext
	sourceFileId := definition.SourceFileId
	nameValidator := newFieldNameValidator(ast, definition.Namespace)
	fieldTypeUsages := []*fieldTypeUsageCheck{}
	for _, modelAst := range ast.Models {
		modelDef := definition.GetModelByName(modelAst.Name)
		modelNamespace := modelDef.Namespace
		for _, fieldAst := range modelAst.Fields {
			if fieldAst == nil {
				return &AstSanitizationError{
					Message:        "nil field declaration in AST",
					SourcePosition: modelAst.SourcePosition,
				}
			}

			// Go has separate field and package scopes: Role Role and String string
			// are valid declarations. GDScript emits snake_case fields and qualified types.
			if ctx.TargetLanguage != gValues.LanguageGo && ctx.TargetLanguage != gValues.LanguageGd {
				if err := nameValidator.ValidateFieldName(
					modelNamespace,
					modelDef.Name,
					fieldAst,
				); err != nil {
					return err
				}
			}

			if modelDef.GetFieldByName(fieldAst.Name) != nil {
				return &cclErrors.DuplicateFieldError{
					ModelName:      modelDef.Name,
					FieldName:      fieldAst.Name,
					SourcePosition: fieldAst.SourcePosition,
				}
			}

			fieldDef := &cclValues.ModelFieldDefinition{
				OwnedBy: modelDef,
				Name:    fieldAst.Name,
			}

			for _, attrAst := range fieldAst.Attributes {
				if attrAst == nil {
					return &AstSanitizationError{
						Message:        "nil field attribute in AST",
						SourcePosition: fieldAst.SourcePosition,
					}
				}

				attrUsage, err := ResolveAttributeUsage(ctx, attrAst)
				if err != nil {
					return err
				}
				attrUsage.SourceFileId = sourceFileId
				fieldDef.Attributes = append(fieldDef.Attributes, attrUsage)
			}

			if fieldAst.Type != nil {
				typeUsage, err := ResolveTypeUsageForModel(
					ctx,
					modelNamespace,
					modelDef.Name,
					fieldAst.Type,
				)
				if err != nil {
					return err
				}
				if typeUsage == nil {
					return &AstSanitizationError{
						Message:        "field type resolved to nil",
						SourcePosition: fieldAst.SourcePosition,
					}
				}
				fieldDef.ChangeValueType(typeUsage)
				fieldTypeUsages = append(fieldTypeUsages, &fieldTypeUsageCheck{
					modelName:      modelDef.Name,
					fieldName:      fieldDef.Name,
					typeUsage:      typeUsage,
					sourcePosition: fieldAst.SourcePosition,
				})
			} else {
				return &AstSanitizationError{
					Message:        "field has no type",
					SourcePosition: fieldAst.SourcePosition,
				}
			}

			if fieldAst.Value != nil {
				value, err := resolveFieldDefaultValue(
					ctx,
					fieldDef.Type,
					modelNamespace,
					modelDef.Name,
					fieldAst.Value,
				)
				if err != nil {
					return err
				}
				fieldDef.ChangeDefaultValue(value)
			}

			modelDef.Fields = append(modelDef.Fields, fieldDef)
		}

	}
	return validateFieldTypeUsages(fieldTypeUsages)
}
