package grs

import (
	"errors"
	"fmt"
	"reflect"

	"github.com/appqtl/grs/internal"
)

type SourceGraph interface {
	Build() (func() (any, error), error)
	Run() (any, error)
}

type SourceGraphBuilder func() any

func (sgb SourceGraphBuilder) Build() (func() (any, error), error) {
	source := sgb()
	if source == nil {
		return nil, errors.New("given source is nil")
	}
	svalue := reflect.ValueOf(source)
	switch internal.GrsType(svalue.Type()) {
	case internal.GRS_TYPE_INPUT:
		return func() (any, error) { return source, nil }, nil
	case internal.GRS_TYPE_SOURCE_FUNC:
		return func() (any, error) {
			values := svalue.Call(nil)
			var err error
			if verr := values[1].Interface(); verr != nil {
				err = verr.(error)
			}
			return values[0].Interface(), err
		}, nil
	case internal.GRS_TYPE_SOURCE_FUNC_NO_ERROR:
		return func() (any, error) {
			values := svalue.Call(nil)
			return values[0].Interface(), nil
		}, nil
	}
	return nil, fmt.Errorf("unsupported source type %T", source)
}

func (sgb SourceGraphBuilder) Run() (any, error) {
	f, err := sgb.Build()
	if err != nil {
		return nil, err
	}
	return f()
}

func NewSourceGraph(a any) SourceGraph {
	return SourceGraphBuilder(func() any { return a })
}
