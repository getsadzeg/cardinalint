package cardinalint

import (
	"fmt"
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/ctrlflow"
	"golang.org/x/tools/go/ssa"
)

// A production is the analyzed package without its _test.go files, which
// are part of it when a driver analyzes it for testing.
type production struct {
	pkg   *types.Package
	info  *types.Info
	files []*ast.File
	// declared maps the functions of pkg to those of the driver's
	// package, which facts are about.
	declared map[*types.Func]*types.Func
}

// productionOf returns the production code of the package of pass. With
// test files it is type-checked again: their declarations can change what
// the names and methods in production code mean.
func productionOf(pass *analysis.Pass) (*production, error) {
	p := &production{
		pkg:      pass.Pkg,
		info:     pass.TypesInfo,
		files:    productionFiles(pass),
		declared: map[*types.Func]*types.Func{},
	}
	if len(p.files) < len(pass.Files) {
		if err := p.check(pass); err != nil {
			return nil, fmt.Errorf("%s without its test files: %w", pass.Pkg.Path(), err)
		}
	}
	for id, obj := range p.info.Defs {
		if fn, ok := obj.(*types.Func); ok {
			p.declared[fn] = pass.TypesInfo.Defs[id].(*types.Func)
		}
	}
	return p, nil
}

func (p *production) check(pass *analysis.Pass) error {
	imports := importMap{}
	for _, f := range p.files {
		for _, spec := range f.Imports {
			if name := pass.TypesInfo.PkgNameOf(spec); name != nil {
				imports[strings.Trim(spec.Path.Value, "`\"")] = name.Imported()
			}
		}
	}
	conf := types.Config{
		Importer:  imports,
		Sizes:     pass.TypesSizes,
		GoVersion: pass.Pkg.GoVersion(),
	}
	p.info = &types.Info{
		Types:        map[ast.Expr]types.TypeAndValue{},
		Instances:    map[*ast.Ident]types.Instance{},
		Defs:         map[*ast.Ident]types.Object{},
		Uses:         map[*ast.Ident]types.Object{},
		Implicits:    map[ast.Node]types.Object{},
		Selections:   map[*ast.SelectorExpr]*types.Selection{},
		Scopes:       map[ast.Node]*types.Scope{},
		FileVersions: map[*ast.File]string{},
	}
	var err error
	p.pkg, err = conf.Check(pass.Pkg.Path(), pass.Fset, p.files, p.info)
	return err
}

// ssa builds the SSA form of the package and returns its functions, the
// package initializer included.
func (p *production) ssa(pass *analysis.Pass) []*ssa.Function {
	cfgs := pass.ResultOf[ctrlflow.Analyzer].(*ctrlflow.CFGs)
	prog := ssa.NewProgram(pass.Fset, 0)
	prog.SetNoReturn(func(fn *types.Func) bool {
		if own := p.declared[fn]; own != nil {
			fn = own
		}
		return cfgs.NoReturn(fn)
	})
	for _, imported := range p.pkg.Imports() {
		prog.CreatePackage(imported, nil, nil, true)
	}
	pkg := prog.CreatePackage(p.pkg, p.files, p.info, false)
	pkg.Build()
	var fns []*ssa.Function
	for _, f := range p.files {
		for _, d := range f.Decls {
			if d, ok := d.(*ast.FuncDecl); ok {
				fns = append(fns, prog.FuncValue(p.info.Defs[d.Name].(*types.Func)))
			}
		}
	}
	return append(fns, pkg.Func("init"))
}

// productionFiles returns the files of the package that are not test files.
func productionFiles(pass *analysis.Pass) []*ast.File {
	var out []*ast.File
	for _, f := range pass.Files {
		if !strings.HasSuffix(pass.Fset.File(f.FileStart).Name(), "_test.go") {
			out = append(out, f)
		}
	}
	return out
}

// importMap imports packages from a map by import path.
type importMap map[string]*types.Package

func (m importMap) Import(path string) (*types.Package, error) {
	if pkg := m[path]; pkg != nil {
		return pkg, nil
	}
	return nil, fmt.Errorf("package %s is not loaded", path)
}
