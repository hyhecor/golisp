package gopkg

import (
	"reflect"

	"github.com/mattn/golisp/extended"
)

var (
	Packages     = map[string]map[string]reflect.Value{}
	PackageTypes = make(map[string]map[string]reflect.Type)
)

func init() {
	extended.LoadPackages(func() map[string]map[string]reflect.Value {
		return Packages
	})
	extended.LoadPackageTypes(func() map[string]map[string]reflect.Type {
		return PackageTypes
	})
	extended.LoadBasicTypes(func() map[string]reflect.Type {
		return BasicTypes
	})
}
