package cclParser

import (
	"os"

	"github.com/ccl-lang/ccl/src/inputLangs/cclInput/cclAst"
)

func (r *importGraphResolver) parseSourceFileAsAST(options *CCLParseOptions) (*cclAst.CCLFileAST, error) {
	if options == nil {
		return nil, &ImportResolutionError{
			Message: "missing parse options",
		}
	}

	sourceFilePath, err := getAbsoluteSourceFilePath(options.SourceFilePath)
	if err != nil {
		return nil, &ImportResolutionError{
			Message:    "invalid source file path",
			InnerError: err,
		}
	}

	r.targetLanguage = options.TargetLanguage
	astFile, sourceContent, err := r.parseAbsoluteSourceFileAsAST(sourceFilePath, nil)
	if err != nil {
		return nil, err
	}

	options.SourceFilePath = sourceFilePath
	options.SourceContent = sourceContent
	return astFile, nil
}

func (r *importGraphResolver) parseSourceFileGraphAsAST(
	options *CCLParseOptions,
) ([]*cclAst.CCLFileAST, *cclAst.CCLFileAST, string, error) {
	if options == nil {
		return nil, nil, "", &ImportResolutionError{
			Message: "missing parse options",
		}
	}

	sourceFilePath, err := getAbsoluteSourceFilePath(options.SourceFilePath)
	if err != nil {
		return nil, nil, "", &ImportResolutionError{
			Message:    "invalid source file path",
			InnerError: err,
		}
	}

	r.targetLanguage = options.TargetLanguage
	rootAst, sourceContent, err := r.parseAbsoluteSourceFileGraphAsAST(sourceFilePath, nil)
	if err != nil {
		return nil, nil, "", err
	}

	options.SourceFilePath = sourceFilePath
	options.SourceContent = sourceContent
	return append([]*cclAst.CCLFileAST{}, r.orderedAsts...), rootAst, sourceContent, nil
}

func (r *importGraphResolver) parseAbsoluteSourceFileGraphAsAST(
	sourceFilePath string,
	importDecl *cclAst.ImportDecl,
) (*cclAst.CCLFileAST, string, error) {
	key := importFileKey(sourceFilePath)
	if sourceAst, exists := r.fileAsts[key]; exists {
		return sourceAst, "", nil
	}

	sourceContentBytes, err := os.ReadFile(sourceFilePath)
	if err != nil {
		return nil, "", &ImportResolutionError{
			ImportPath:     getImportDeclPath(importDecl),
			ResolvedPath:   sourceFilePath,
			Message:        "failed to read CCL source file",
			SourcePosition: getImportDeclSourcePosition(importDecl),
			InnerError:     err,
		}
	}

	sourceContent := string(sourceContentBytes)
	sourceAst, err := ParseCCLSourceContentAsAST(&CCLParseOptions{
		SourceFilePath: sourceFilePath,
		SourceContent:  sourceContent,
		TargetLanguage: r.targetLanguage,
	})
	if err != nil {
		if importDecl == nil {
			return nil, "", err
		}

		return nil, "", &ImportResolutionError{
			ImportPath:     importDecl.Path,
			ResolvedPath:   sourceFilePath,
			Message:        "failed to parse imported CCL source file",
			SourcePosition: importDecl.SourcePosition,
			InnerError:     err,
		}
	}

	// Publish the syntax tree before traversing imports. A back edge reuses
	// this tree; all declarations will be resolved in the graph-wide pass.
	r.fileAsts[key] = sourceAst

	for _, currentImport := range sourceAst.Imports {
		importedFilePath, err := resolveImportPath(sourceFilePath, currentImport)
		if err != nil {
			return nil, "", err
		}

		if _, _, err := r.parseAbsoluteSourceFileGraphAsAST(importedFilePath, currentImport); err != nil {
			return nil, "", err
		}
	}

	r.orderedAsts = append(r.orderedAsts, sourceAst)

	return sourceAst, sourceContent, nil
}

func (r *importGraphResolver) parseAbsoluteSourceFileAsAST(
	sourceFilePath string, importDecl *cclAst.ImportDecl,
) (*cclAst.CCLFileAST, string, error) {
	root, content, err := r.parseAbsoluteSourceFileGraphAsAST(sourceFilePath, importDecl)
	if err != nil {
		return nil, "", err
	}
	merged := &cclAst.CCLFileAST{
		FilePath: root.FilePath, Namespace: root.Namespace,
		Imports: root.Imports, SourcePosition: root.SourcePosition,
	}
	for _, source := range r.orderedAsts {
		merged.GlobalAttributes = append(merged.GlobalAttributes, source.GlobalAttributes...)
		merged.FileAttributes = append(merged.FileAttributes, source.FileAttributes...)
		merged.NamespaceAttributes = append(merged.NamespaceAttributes, source.NamespaceAttributes...)
		merged.Models = append(merged.Models, source.Models...)
		merged.Enums = append(merged.Enums, source.Enums...)
	}
	return merged, content, nil
}
