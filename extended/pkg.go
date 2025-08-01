package extended

import (
	"maps"
	"reflect"
	"sync"
)

type (
	PackagesType     = map[string]map[string]reflect.Value
	PackageTypesType = map[string]map[string]reflect.Type
	BasicTypesType   = map[string]reflect.Type
)

var (
	packagesFuncs     []func() map[string]map[string]reflect.Value
	packageTypesFuncs []func() map[string]map[string]reflect.Type
	basicTypesFuncs   []func() map[string]reflect.Type
)

func LoadPackages(pkgs func() map[string]map[string]reflect.Value) {
	packagesFuncs = append(packagesFuncs, pkgs)
}

func LoadPackageTypes(types func() map[string]map[string]reflect.Type) {
	packageTypesFuncs = append(packageTypesFuncs, types)
}

func LoadBasicTypes(types func() map[string]reflect.Type) {
	basicTypesFuncs = append(basicTypesFuncs, types)
}

// var (
// 	packages         = make(map[string]map[string]reflect.Value, 50)
// 	packageTypes     = make(map[string]map[string]reflect.Type, 50)
// 	basicTypes       = make(map[string]reflect.Type, 50)
// 	packagesOnce     = sync.Once{}
// 	packageTypesOnce = sync.Once{}
// 	basicTypesOnce   = sync.Once{}
// )

var Packages = func() func() map[string]map[string]reflect.Value {
	var (
		packages = make(map[string]map[string]reflect.Value, 50)
		once     sync.Once
	)
	return func() map[string]map[string]reflect.Value {
		once.Do(func() {
			for _, fn := range packagesFuncs {
				pkg := fn()
				for name, funcs := range pkg {
					if _, ok := packages[name]; !ok {
						packages[name] = make(map[string]reflect.Value)
					}
					// for funcName, fnValue := range funcs {
					// 	packages[name][funcName] = fnValue
					// }
					maps.Copy(packages[name], funcs)
				}
			}
		})

		return packages
	}
}()

var PackageTypes = func() func() map[string]map[string]reflect.Type {
	var (
		packageTypes = make(map[string]map[string]reflect.Type, 50)
		once         sync.Once
	)
	return func() map[string]map[string]reflect.Type {
		once.Do(func() {
			for _, fn := range packageTypesFuncs {
				pkg := fn()
				for name, types := range pkg {
					if _, ok := packageTypes[name]; !ok {
						packageTypes[name] = make(map[string]reflect.Type)
					}
					// for typeName, typ := range types {
					// 	packageTypes[name][typeName] = typ
					// }
					maps.Copy(packageTypes[name], types)
				}
			}
		})

		return packageTypes
	}
}()

var BasicTypes = func() func() map[string]reflect.Type {
	var (
		basicTypes = make(map[string]reflect.Type, 50)
		once       sync.Once
	)
	return func() map[string]reflect.Type {
		once.Do(func() {
			for _, fn := range basicTypesFuncs {
				types := fn()
				// for name, typ := range types {
				// 	basicTypes[name] = typ
				// }
				maps.Copy(basicTypes, types)
			}
		})

		return basicTypes
	}
}()
