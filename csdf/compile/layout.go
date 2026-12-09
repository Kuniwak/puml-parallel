package compile

import "path"

// generatedModule is the module path of a generated module, which go.mod
// names.
const generatedModule = "csdfgo"

// The directories of the packages of a module of a build, under the
// module, and their import paths: the definitions, which a checks module
// written in Go imports by defsImport, the checks module and the types.
const (
	defsPackageDir   = "defs"
	modulePackageDir = "module"
	typesPackageDir  = "types"

	defsImport   = generatedModule + "/" + defsPackageDir
	moduleImport = generatedModule + "/" + modulePackageDir
	typesImport  = generatedModule + "/" + typesPackageDir
)

// The directory of the model of an emitted module, under the module, and
// the import paths of it and of its packages: the definitions, the checks
// data as code and the types (docs/COMPILED_MODEL.md, The generated
// package).
const (
	modelPackageDir  = "csdfmodel"
	checksPackageDir = "checks"

	modelImport       = generatedModule + "/" + modelPackageDir
	modelDefsImport   = modelImport + "/" + defsPackageDir
	modelChecksImport = modelImport + "/" + checksPackageDir
	modelTypesImport  = modelImport + "/" + typesPackageDir
)

// goPackage is a package of a generated module: its directory under the
// module, its import path and its name.
type goPackage struct{ dir, importPath, name string }

// file is the slash-separated path of the file name of p, under the
// module.
func (p goPackage) file(name string) string { return path.Join(p.dir, name) }

// layout is where a generated module puts the package of the definitions
// (package defs), the checks module and the types (package types).
type layout struct{ defs, checks, types goPackage }

// modelLayout is the layout of an emitted module: its packages under
// csdfmodel/, the checks data as code in csdfmodel/checks.
func modelLayout() layout {
	return layout{
		defs:   goPackage{modelPackageDir + "/" + defsPackageDir, modelDefsImport, "defs"},
		checks: goPackage{modelPackageDir + "/" + checksPackageDir, modelChecksImport, "checks"},
		types:  goPackage{modelPackageDir + "/" + typesPackageDir, modelTypesImport, "types"},
	}
}

// buildLayout is the layout of a build of the compiler, which a checks
// module written in Go is a package module of.
func buildLayout() layout {
	return layout{
		defs:   goPackage{defsPackageDir, defsImport, "defs"},
		checks: goPackage{modulePackageDir, moduleImport, "module"},
		types:  goPackage{typesPackageDir, typesImport, "types"},
	}
}
