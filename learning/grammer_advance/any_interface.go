package grammer_advance

import "reflect"

func AnySum(a, b any) (any, error) {
	tA := reflect.ValueOf(a)
	tB := reflect.ValueOf(b)
	if tA.Kind() != tB.Kind() {
		return nil, errors.New("a and b must be the same type")
	}
}