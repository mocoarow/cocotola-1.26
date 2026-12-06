package archfit

import "go/types"

// newAggregateShape returns an interface with the method set of versioned.Entity, so aggregates are found without importing it.
func newAggregateShape() *types.Interface {
	intType := types.Typ[types.Int]
	version := types.NewFunc(0, nil, "Version", types.NewSignatureType(nil, nil, nil, nil,
		types.NewTuple(types.NewVar(0, nil, "", intType)), false))
	setVersion := types.NewFunc(0, nil, "SetVersion", types.NewSignatureType(nil, nil, nil,
		types.NewTuple(types.NewVar(0, nil, "", intType)), nil, false))

	iface := types.NewInterfaceType([]*types.Func{version, setVersion}, nil)
	iface.Complete()

	return iface
}

// isAggregate reports whether t or *t has the methods of versioned.Entity.
func isAggregate(t types.Type) bool {
	shape := newAggregateShape()

	return types.Implements(t, shape) || types.Implements(types.NewPointer(t), shape)
}
