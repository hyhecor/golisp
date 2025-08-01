package golisp

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/mattn/golisp/extended"
	_ "github.com/mattn/golisp/gopkg"
)

func LoadGoBuiltin(ops map[string]FnInfo) {
	ops["go:make-slice"] = makeFn(FtSpecial, doGoMakeSlice)
	ops["go:append"] = makeFn(FtBuiltin, doGoAppend)

	ops["go:bool"] = makeFn(FtBuiltin, doGoBool)
	ops["go:bytes"] = makeFn(FtBuiltin, doGoBytes)
	ops["go:float32"] = makeFn(FtBuiltin, doGoFloat32)
	ops["go:float64"] = makeFn(FtBuiltin, doGoFloat64)
	ops["go:string"] = makeFn(FtBuiltin, doGoString)
	ops["go:uint32"] = makeFn(FtBuiltin, doGoUint32)
	ops["go:int32"] = makeFn(FtBuiltin, doGoInt32)
	ops["go:int"] = makeFn(FtBuiltin, doGoInt)
	ops["go:uint"] = makeFn(FtBuiltin, doGoUint)
	ops["go:type-of"] = makeFn(FtBuiltin, doGoTypeOf)
}

func doGoMakeSlice(env *Env, node *Node) (*Node, error) {
	name := fmt.Sprint(node.car.v)

	name = strings.TrimPrefix(name, "go:")

	goType, ok := extended.BasicTypes()[name]
	if !ok {
		return nil, fmt.Errorf("invalid type name: %v", name)
	}

	var (
		length   int = 0
		capacity int = 0
	)

	curr := node.cdr
	for i := 0; curr != nil && curr.car != nil; i++ {
		arg, err := eval(env, curr.car)
		if err != nil {
			return nil, err
		}

		curr = curr.cdr

		i64 := arg.v.(int64)

		switch i {
		case 0:
			length = int(i64)
		case 1:
			capacity = int(i64)
		}
	}

	sliceType := reflect.SliceOf(goType)

	sliceValue := reflect.MakeSlice(sliceType, length, capacity)

	return &Node{
		t: NodeGoValue,
		v: sliceValue,
	}, nil
}

func doGoAppend(env *Env, node *Node) (*Node, error) {

	slice := node.car.v.(reflect.Value)

	curr := node.cdr
	for i := 0; curr != nil && curr.car != nil; i++ {
		arg, err := eval(env, curr.car)
		if err != nil {
			return nil, err
		}

		curr = curr.cdr

		if arg.v != nil {
			rv := reflect.ValueOf(arg.v)
			slice = reflect.Append(slice, rv)
		}

		if arg.v == nil && arg.car != nil && arg.car.v != nil {
			rv := reflect.ValueOf(arg.car.v)
			slice = reflect.Append(slice, rv)
		}

	}

	return &Node{
		t: NodeGoValue,
		v: slice,
	}, nil
}

func doGoBool(env *Env, node *Node) (*Node, error) {

	switch v := node.car.v.(type) {
	case float64:
		return &Node{
			t: NodeGoValue,
			v: reflect.ValueOf(v != 0),
		}, nil

	case int64:
		return &Node{
			t: NodeGoValue,
			v: reflect.ValueOf(v != 0),
		}, nil

	case bool:
		return &Node{
			t: NodeGoValue,
			v: reflect.ValueOf(v),
		}, nil

	case nil:
		return &Node{
			t: NodeGoValue,
			v: reflect.ValueOf(false),
		}, nil

	}

	return nil, fmt.Errorf("expected bool, got %T(%v", node.car.v, node.car.v)
}

func doGoString(env *Env, node *Node) (*Node, error) {
	switch v := node.car.v.(type) {
	case string:
		return &Node{
			t: NodeGoValue,
			v: reflect.ValueOf(v),
		}, nil

	case []byte:
		return &Node{
			t: NodeGoValue,
			v: reflect.ValueOf(string(v)),
		}, nil

	case reflect.Value:

		if v.Kind() == reflect.String {
			return &Node{
				t: NodeGoValue,
				v: reflect.ValueOf(string(v.String())),
			}, nil
		}

		if v.Kind() == reflect.Slice && v.Type().Elem().Kind() == reflect.Uint8 {
			return &Node{
				t: NodeGoValue,
				v: reflect.ValueOf(string(v.Bytes())),
			}, nil
		}
	}

	return nil, fmt.Errorf("expected string, got %T(%v)", node.car.v, node.car.v)
}

func doGoBytes(env *Env, node *Node) (*Node, error) {

	if node.car != nil && node.car.t == NodeCell && node.car.car.t == NodeInt {

		var b []byte
		curr := node.car
		for curr != nil && curr.car != nil && curr.car.t == NodeInt {

			b = append(b, byte(curr.car.v.(int64)))

			curr = curr.cdr
		}

		return &Node{
			t: NodeGoValue,
			v: reflect.ValueOf([]byte(b)),
		}, nil
	}

	switch v := node.car.v.(type) {
	case string:
		return &Node{
			t: NodeGoValue,
			v: reflect.ValueOf([]byte(v)),
		}, nil

	case []byte:
		return &Node{
			t: NodeGoValue,
			v: reflect.ValueOf(v),
		}, nil
	}

	return nil, fmt.Errorf("expected []byte, got %T(%v)", node.car.v, node.car.v)

}

func doGoInt(env *Env, node *Node) (*Node, error) {
	switch v := node.car.v.(type) {
	case float64:
		return &Node{
			t: NodeGoValue,
			v: reflect.ValueOf(int(v)),
		}, nil
	case int64:
		return &Node{
			t: NodeGoValue,
			v: reflect.ValueOf(int(v)),
		}, nil
	}

	return nil, fmt.Errorf("expected int, got %T(%v)", node.car.v, node.car.v)
}

func doGoInt32(env *Env, node *Node) (*Node, error) {
	switch v := node.car.v.(type) {
	case float64:
		return &Node{
			t: NodeGoValue,
			v: reflect.ValueOf(int32(v)),
		}, nil
	case int64:
		return &Node{
			t: NodeGoValue,
			v: reflect.ValueOf(int32(v)),
		}, nil
	}

	return nil, fmt.Errorf("expected int32, got %T(%v)", node.car.v, node.car.v)
}

func doGoUint(env *Env, node *Node) (*Node, error) {
	switch v := node.car.v.(type) {
	case float64:
		return &Node{
			t: NodeGoValue,
			v: reflect.ValueOf(uint(v)),
		}, nil
	case int64:
		return &Node{
			t: NodeGoValue,
			v: reflect.ValueOf(uint(v)),
		}, nil
	}

	return nil, fmt.Errorf("expected uint, got %T(%v)", node.car.v, node.car.v)
}

func doGoUint32(env *Env, node *Node) (*Node, error) {
	switch v := node.car.v.(type) {
	case float64:
		return &Node{
			t: NodeGoValue,
			v: reflect.ValueOf(uint(v)),
		}, nil
	case int64:
		return &Node{
			t: NodeGoValue,
			v: reflect.ValueOf(uint(v)),
		}, nil
	}

	return nil, fmt.Errorf("expected uint32, got %T(%v)", node.car.v, node.car.v)
}

func doGoFloat32(env *Env, node *Node) (*Node, error) {
	switch v := node.car.v.(type) {
	case float64:
		return &Node{
			t: NodeGoValue,
			v: reflect.ValueOf(float32(v)),
		}, nil
	case int64:
		return &Node{
			t: NodeGoValue,
			v: reflect.ValueOf(float32(v)),
		}, nil
	}

	return nil, fmt.Errorf("expected float32, got %T(%v)", node.car.v, node.car.v)
}

func doGoFloat64(env *Env, node *Node) (*Node, error) {
	switch v := node.car.v.(type) {
	case float64:
		return &Node{
			t: NodeGoValue,
			v: reflect.ValueOf(float64(v)),
		}, nil
	case int64:
		return &Node{
			t: NodeGoValue,
			v: reflect.ValueOf(float64(v)),
		}, nil
	}

	return nil, fmt.Errorf("expected float64, got %T(%v)", node.car.v, node.car.v)
}

func doGoTypeOf(env *Env, node *Node) (*Node, error) {

	v, ok := node.car.v.(reflect.Value)

	if !ok {
		return nil, fmt.Errorf("expected reflect.Value, got %T(%v)", node.car.v, node.car.v)
	}

	return &Node{
		t: NodeGoValue,
		v: v.Type(),
	}, nil
}
