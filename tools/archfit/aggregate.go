package archfit

import "go/types"

const (
	versionedPath = libPath + "/domain/versioned"
	entityName    = "Entity"
)

// entityOf returns versioned.Entity if pkg imports it directly or indirectly.
func entityOf(pkg *types.Package) *types.Interface {
	return findEntity(pkg, map[*types.Package]bool{})
}

func findEntity(pkg *types.Package, seen map[*types.Package]bool) *types.Interface {
	if seen[pkg] {
		return nil
	}

	seen[pkg] = true

	if pkg.Path() == versionedPath {
		return lookupEntity(pkg)
	}

	for _, imp := range pkg.Imports() {
		if entity := findEntity(imp, seen); entity != nil {
			return entity
		}
	}

	return nil
}

func lookupEntity(pkg *types.Package) *types.Interface {
	tn, ok := pkg.Scope().Lookup(entityName).(*types.TypeName)
	if !ok {
		return nil
	}

	iface, ok := tn.Type().Underlying().(*types.Interface)
	if !ok {
		return nil
	}

	return iface
}

// isAggregate reports whether t or *t implements entity.
func isAggregate(t types.Type, entity *types.Interface) bool {
	return types.Implements(t, entity) || types.Implements(types.NewPointer(t), entity)
}
