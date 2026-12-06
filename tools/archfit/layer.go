package archfit

import "strings"

const (
	modulePath = "github.com/mocoarow/cocotola-1.26"
	libPath    = modulePath + "/cocotola-lib"
)

type layer int

const (
	layerOther layer = iota + 1
	layerGateway
	layerUsecase
	layerDomain
)

// layerOf returns the layer named by the first path element that is gateway, usecase or domain.
func layerOf(path string) layer {
	for elem := range strings.SplitSeq(path, "/") {
		switch elem {
		case "gateway":
			return layerGateway
		case "usecase":
			return layerUsecase
		case "domain":
			return layerDomain
		}
	}

	return layerOther
}

// isLib reports whether path is a package of cocotola-lib, which is called but not checked.
func isLib(path string) bool {
	return strings.HasPrefix(path, libPath+"/")
}
