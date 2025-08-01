package gopkg

import (
	"reflect"
	"time"
)

func timeFormat() {
	Packages["time"]["Layout"] = reflect.ValueOf(time.Layout)
	Packages["time"]["ANSIC"] = reflect.ValueOf(time.ANSIC)
	Packages["time"]["UnixDate"] = reflect.ValueOf(time.UnixDate)
	Packages["time"]["RubyDate"] = reflect.ValueOf(time.RubyDate)
	Packages["time"]["RFC822"] = reflect.ValueOf(time.RFC822)
	Packages["time"]["RFC822Z"] = reflect.ValueOf(time.RFC822Z)
	Packages["time"]["RFC850"] = reflect.ValueOf(time.RFC850)
	Packages["time"]["RFC1123"] = reflect.ValueOf(time.RFC1123)
	Packages["time"]["RFC1123Z"] = reflect.ValueOf(time.RFC1123Z)
	Packages["time"]["RFC3339"] = reflect.ValueOf(time.RFC3339)
	Packages["time"]["RFC3339Nano"] = reflect.ValueOf(time.RFC3339Nano)
	Packages["time"]["Kitchen"] = reflect.ValueOf(time.Kitchen)
	Packages["time"]["Stamp"] = reflect.ValueOf(time.Stamp)
	Packages["time"]["StampMilli"] = reflect.ValueOf(time.StampMilli)
	Packages["time"]["StampMicro"] = reflect.ValueOf(time.StampMicro)
	Packages["time"]["StampNano"] = reflect.ValueOf(time.StampNano)
	Packages["time"]["DateTime"] = reflect.ValueOf(time.DateTime)
	Packages["time"]["DateOnly"] = reflect.ValueOf(time.DateOnly)
	Packages["time"]["TimeOnly"] = reflect.ValueOf(time.TimeOnly)
}
