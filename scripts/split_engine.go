package main

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const sourceFile = "engine/engine.go"

var categories = map[string]string{
	"init":           "engine.go",
	"New":            "engine.go",
	"NewWithOptions": "engine.go",
	"SetOptions":     "engine.go",
	"Reset":          "engine.go",

	"DecodeHook":              "options.go",
	"KeyDelimiter":            "options.go",
	"EnvKeyReplacer":          "options.go",
	"WithDecodeHook":          "options.go",
	"apply":                   "options.go",
	"Error":                   "engine_errors.go",
	"GetViper":                "getter.go",
	"Get":                     "getter.go",
	"GetString":               "getter.go",
	"GetBool":                 "getter.go",
	"GetInt":                  "getter.go",
	"GetInt32":                "getter.go",
	"GetInt64":                "getter.go",
	"GetUint8":                "getter.go",
	"GetUint":                 "getter.go",
	"GetUint16":               "getter.go",
	"GetUint32":               "getter.go",
	"GetUint64":               "getter.go",
	"GetFloat64":              "getter.go",
	"GetTime":                 "getter.go",
	"GetDuration":             "getter.go",
	"GetIntSlice":             "getter.go",
	"GetStringSlice":          "getter.go",
	"GetStringMap":            "getter.go",
	"GetStringMapString":      "getter.go",
	"GetStringMapStringSlice": "getter.go",
	"GetSizeInBytes":          "getter.go",
	"IsSet":                   "getter.go",
	"InConfig":                "getter.go",
	"ConfigFileUsed":          "getter.go",
	"GetEnvPrefix":            "getter.go",
	"Sub":                     "getter.go",

	"SetConfigFile":         "setter.go",
	"SetEnvPrefix":          "setter.go",
	"AllowEmptyEnv":         "setter.go",
	"AddConfigPath":         "setter.go",
	"SetTypeByDefaultValue": "setter.go",
	"AutomaticEnv":          "setter.go",
	"SetEnvKeyReplacer":     "setter.go",
	"RegisterAlias":         "setter.go",
	"SetDefault":            "setter.go",
	"Set":                   "setter.go",
	"SetFs":                 "setter.go",
	"SetConfigName":         "setter.go",
	"SetConfigType":         "setter.go",
	"SetConfigPermissions":  "setter.go",

	"BindPFlags":     "binding.go",
	"BindPFlag":      "binding.go",
	"BindFlagValues": "binding.go",
	"BindFlagValue":  "binding.go",
	"BindEnv":        "binding.go",
	"MustBindEnv":    "binding.go",

	"ReadInConfig":              "transfer.go",
	"MergeInConfig":             "transfer.go",
	"ReadConfig":                "transfer.go",
	"MergeConfig":               "transfer.go",
	"MergeConfigMap":            "transfer.go",
	"WriteConfig":               "transfer.go",
	"SafeWriteConfig":           "transfer.go",
	"WriteConfigAs":             "transfer.go",
	"WriteConfigTo":             "transfer.go",
	"SafeWriteConfigAs":         "transfer.go",
	"writeConfig":               "transfer.go",
	"unmarshalReader":           "transfer.go",
	"marshalWriter":             "transfer.go",
	"UnmarshalKey":              "transfer.go",
	"Unmarshal":                 "transfer.go",
	"UnmarshalExact":            "transfer.go",
	"defaultDecoderConfig":      "transfer.go",
	"decodeStructKeys":          "transfer.go",
	"stringToWeakSliceHookFunc": "transfer.go",
	"decode":                    "transfer.go",
	"getConfigType":             "transfer.go",
	"getConfigFile":             "transfer.go",

	"find":                            "search.go",
	"searchMap":                       "search.go",
	"searchIndexableWithPathPrefixes": "search.go",
	"searchSliceWithPathPrefixes":     "search.go",
	"searchMapWithPathPrefixes":       "search.go",
	"isPathShadowedInDeepMap":         "search.go",
	"isPathShadowedInFlatMap":         "search.go",
	"isPathShadowedInAutoEnv":         "search.go",
	"realKey":                         "search.go",
	"registerAlias":                   "search.go",
	"mergeWithEnvPrefix":              "search.go",
	"getEnv":                          "search.go",
	"readAsCSV":                       "search.go",
	"stringToStringConv":              "search.go",
	"stringToIntConv":                 "search.go",

	"AllKeys":            "keys.go",
	"AllSettings":        "keys.go",
	"getSettings":        "keys.go",
	"flattenAndMergeMap": "keys.go",
	"mergeFlatMap":       "keys.go",

	"keyExists":                        "merge.go",
	"castToMapStringInterface":         "merge.go",
	"castMapStringSliceToMapInterface": "merge.go",
	"castMapStringToMapInterface":      "merge.go",
	"castMapFlagToMapInterface":        "merge.go",
	"mergeMaps":                        "merge.go",

	"OnConfigChange": "watch.go",
	"WatchConfig":    "watch.go",

	"Debug":   "debug.go",
	"DebugTo": "debug.go",
}

func classify(d ast.Decl) (string, error) {
	switch d := d.(type) {
	case *ast.GenDecl:
		switch d.Tok {
		case token.TYPE, token.CONST:
			return "engine_types.go", nil
		case token.VAR:
			return "engine.go", nil
		default:
			return "", fmt.Errorf("unsupported declaration: %s", d.Tok)
		}

	case *ast.FuncDecl:
		if file, ok := categories[d.Name.Name]; ok {
			return file, nil
		}
		if strings.HasPrefix(d.Name.Name, "Get") {
			return "getter.go", nil
		}
		if strings.HasPrefix(d.Name.Name, "Set") {
			return "setter.go", nil
		}
		return "", fmt.Errorf("unclassified function: %s", d.Name.Name)
	}

	return "", fmt.Errorf("unsupported declaration %T", d)
}

func declarationStart(d ast.Decl, fset *token.FileSet) int {
	switch d := d.(type) {
	case *ast.FuncDecl:
		if d.Doc != nil {
			return fset.Position(d.Doc.Pos()).Offset
		}
	case *ast.GenDecl:
		if d.Doc != nil {
			return fset.Position(d.Doc.Pos()).Offset
		}
	}
	return fset.Position(d.Pos()).Offset
}

func collectImports(file *ast.File, decls []ast.Decl) []string {
	imports := make(map[string]string)

	for _, spec := range file.Imports {
		path := strings.Trim(spec.Path.Value, `"`)
		name := filepath.Base(path)
		if spec.Name != nil {
			name = spec.Name.Name
		}
		imports[name] = spec.Path.Value
	}

	used := make(map[string]bool)
	for _, decl := range decls {
		ast.Inspect(decl, func(n ast.Node) bool {
			sel, ok := n.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			id, ok := sel.X.(*ast.Ident)
			if ok {
				if _, exists := imports[id.Name]; exists {
					used[id.Name] = true
				}
			}
			return true
		})
	}

	var result []string
	for name := range used {
		path := imports[name]
		if name == filepath.Base(strings.Trim(path, `"`)) {
			result = append(result, path)
		} else {
			result = append(result, name+" "+path)
		}
	}
	sort.Strings(result)
	return result
}

func main() {
	src, err := os.ReadFile(sourceFile)
	check(err)

	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, sourceFile, src, parser.ParseComments)
	check(err)

	groups := make(map[string][]ast.Decl)
	chunks := make(map[string][]string)

	// Keep the original package documentation and license header.
	packageOffset := fset.Position(file.Package).Offset
	prefix := string(src[:packageOffset])

	license := strings.SplitN(prefix, "\n\n", 2)[0]

	for _, decl := range file.Decls {
		if gen, ok := decl.(*ast.GenDecl); ok && gen.Tok == token.IMPORT {
			continue
		}

		target, err := classify(decl)
		check(err)

		start := declarationStart(decl, fset)
		end := fset.Position(decl.End()).Offset

		groups[target] = append(groups[target], decl)
		chunks[target] = append(chunks[target], string(src[start:end]))
	}

	// Validate every declaration has exactly one destination.
	if len(groups) == 0 {
		panic("no declarations found")
	}

	// Build all files before touching the original source.
	outputs := make(map[string][]byte)

	for name, decls := range groups {
		var buf bytes.Buffer

		if name == "engine.go" {
			buf.WriteString(prefix)
		} else {
			buf.WriteString(license)
			buf.WriteString("\n\npackage engine\n\n")
		}

		imports := collectImports(file, decls)
		if len(imports) > 0 {
			buf.WriteString("import (\n")
			for _, imp := range imports {
				fmt.Fprintf(&buf, "\t%s\n", imp)
			}
			buf.WriteString(")\n\n")
		}

		for _, chunk := range chunks[name] {
			buf.WriteString(chunk)
			buf.WriteString("\n\n")
		}

		formatted, err := format.Source(buf.Bytes())
		check(err)
		outputs[name] = formatted
	}

	// Write new files first.
	names := make([]string, 0, len(outputs))
	for name := range outputs {
		names = append(names, name)
	}
	sort.Strings(names)

	for _, name := range names {
		path := filepath.Join("engine", name)
		check(os.WriteFile(path, outputs[name], 0644))
		fmt.Printf("created %s (%d bytes)\n", path, len(outputs[name]))
	}

	fmt.Printf("\nSplit complete: %d declarations into %d files.\n",
		len(file.Decls)-1, len(outputs))
}

func check(err error) {
	if err != nil {
		panic(err)
	}
}
