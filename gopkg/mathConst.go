package gopkg

import (
	"math"
	"reflect"
)

func mathConst() {
	Packages["math"]["MaxInt"] = reflect.ValueOf(math.MaxInt)
	Packages["math"]["MinInt"] = reflect.ValueOf(math.MaxInt)
	Packages["math"]["MaxInt8"] = reflect.ValueOf(math.MaxInt)
	Packages["math"]["MinInt8"] = reflect.ValueOf(math.MaxInt)
	Packages["math"]["MaxInt16"] = reflect.ValueOf(math.MaxInt)
	Packages["math"]["MinInt16"] = reflect.ValueOf(math.MaxInt)
	Packages["math"]["MaxInt32"] = reflect.ValueOf(math.MaxInt)
	Packages["math"]["MinInt32"] = reflect.ValueOf(math.MaxInt)
	Packages["math"]["MaxInt64"] = reflect.ValueOf(math.MaxInt)
	Packages["math"]["MinInt64"] = reflect.ValueOf(math.MaxInt)
	Packages["math"]["MaxUint"] = reflect.ValueOf(math.MaxInt)
	Packages["math"]["MaxUint8"] = reflect.ValueOf(math.MaxInt)
	Packages["math"]["MaxUint16"] = reflect.ValueOf(math.MaxInt)
	Packages["math"]["MaxUint32"] = reflect.ValueOf(math.MaxInt)
	Packages["math"]["MaxUint64"] = reflect.ValueOf(math.MaxInt)
}
