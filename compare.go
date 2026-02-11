package gosort

import (
	"cmp"
	"reflect"
)

type CompareFn[T any] func(a, b T) int

func compareInt[T any](a, b T) int {
	vA := reflect.ValueOf(a)
	vB := reflect.ValueOf(b)
	return cmp.Compare(vA.Int(), vB.Int())
}

func compareUint[T any](a, b T) int {
	vA := reflect.ValueOf(a)
	vB := reflect.ValueOf(b)
	return cmp.Compare(vA.Uint(), vB.Uint())
}

func compareFloat[T any](a, b T) int {
	vA := reflect.ValueOf(a)
	vB := reflect.ValueOf(b)
	return cmp.Compare(vA.Float(), vB.Float())
}

func compareUintPtr[T any](a, b T) int {
	vA := reflect.ValueOf(a)
	vB := reflect.ValueOf(b)
	return cmp.Compare(vA.Pointer(), vB.Pointer())
}

func compareString[T any](a, b T) int {
	vA := reflect.ValueOf(a)
	vB := reflect.ValueOf(b)
	return cmp.Compare(vA.String(), vB.String())
}

func CompareFunc[T any](t T) CompareFn[T] {
	var f any = t

	switch reflect.TypeOf(t).Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return compareInt
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return compareUint
	case reflect.Float32, reflect.Float64:
		return compareFloat
	case reflect.Uintptr:
		return compareUintPtr
	case reflect.String:
		return compareString
	default:
		if m, ok := f.(Comparable[T]); ok {
			return m.Compare
		} else {
			return nil
		}
	}
}
