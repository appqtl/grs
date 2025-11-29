package internal

import "reflect"

var (
	errorType = reflect.TypeOf((*error)(nil)).Elem()
)

func IsErrorType(gtype reflect.Type) bool {
	return gtype.Implements(errorType)
}

func checkImplements(atype reflect.Type, btype reflect.Type) bool {
	if btype.Kind() == reflect.Interface {
		return atype.Implements(btype)
	} else if atype.Kind() == reflect.Interface {
		return btype.Implements(atype)
	}
	return false
}

func CompareType(atype reflect.Type, btype reflect.Type) bool {
	return atype == btype || checkImplements(atype, btype)
}

type grsReflectType uint8

const (
	GRS_TYPE_UNKNOWN grsReflectType = iota
	// func() (K, error)
	GRS_TYPE_SOURCE_FUNC
	// func() K
	GRS_TYPE_SOURCE_FUNC_NO_ERROR
	// func(T) (K, error)
	GRS_TYPE_FLOW_FUNC
	// func(T) K
	GRS_TYPE_FLOW_FUNC_NO_ERROR
	// func(T, error) (K, error)
	GRS_TYPE_FLOW_FUNC_INPUT_ERROR
	// func(T, error) K
	GRS_TYPE_FLOW_FUNC_INPUT_ERROR_NO_ERROR
	// func(K) error
	GRS_TYPE_SINK_FUNC
	// func(K)
	GRS_TYPE_SINK_FUNC_NO_ERROR
	// func(K, error) error
	GRS_TYPE_SINK_FUNC_INPUT_ERROR
	// func(K, error)
	GRS_TYPE_SINK_FUNC_INPUT_ERROR_NO_ERROR

	GRS_TYPE_INPUT = GRS_TYPE_UNKNOWN
)

func GrsType(t reflect.Type) grsReflectType {
	if t.Kind() == reflect.Func {
		// source-func
		if t.NumIn() == 0 {
			if t.NumOut() == 2 && IsErrorType(t.Out(1)) {
				return GRS_TYPE_SOURCE_FUNC
			}
			if t.NumOut() == 1 {
				return GRS_TYPE_SOURCE_FUNC_NO_ERROR
			}
		}
		if t.NumIn() == 1 {
			if t.NumOut() == 0 {
				return GRS_TYPE_SINK_FUNC_NO_ERROR
			}
			if t.NumOut() == 1 && IsErrorType(t.Out(0)) {
				return GRS_TYPE_SINK_FUNC
			}
			if t.NumOut() == 1 {
				return GRS_TYPE_FLOW_FUNC_NO_ERROR
			}
			if t.NumOut() == 2 && IsErrorType(t.Out(1)) {
				return GRS_TYPE_FLOW_FUNC
			}
		}
		if t.NumIn() == 2 && IsErrorType(t.In(1)) {
			if t.NumOut() == 0 {
				return GRS_TYPE_SINK_FUNC_INPUT_ERROR_NO_ERROR
			}
			if t.NumOut() == 1 && IsErrorType(t.Out(0)) {
				return GRS_TYPE_SINK_FUNC_INPUT_ERROR
			}
			if t.NumOut() == 1 {
				return GRS_TYPE_FLOW_FUNC_INPUT_ERROR_NO_ERROR
			}
			if t.NumOut() == 2 && IsErrorType(t.Out(1)) {
				return GRS_TYPE_FLOW_FUNC_INPUT_ERROR
			}
		}
	}
	return GRS_TYPE_UNKNOWN
}

func GrsTypeOf(a any) grsReflectType {
	return GrsType(reflect.TypeOf(a))
}
