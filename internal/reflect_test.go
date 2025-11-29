package internal

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGrsTypeOf(t *testing.T) {
	testMap := map[grsReflectType]any{
		GRS_TYPE_UNKNOWN:                        1,
		GRS_TYPE_SOURCE_FUNC:                    func() (int, error) { return 0, nil },
		GRS_TYPE_SOURCE_FUNC_NO_ERROR:           func() int { return 0 },
		GRS_TYPE_FLOW_FUNC:                      func(int) (int, error) { return 0, nil },
		GRS_TYPE_FLOW_FUNC_NO_ERROR:             func(int) int { return 0 },
		GRS_TYPE_FLOW_FUNC_INPUT_ERROR:          func(int, error) (int, error) { return 0, nil },
		GRS_TYPE_FLOW_FUNC_INPUT_ERROR_NO_ERROR: func(int, error) int { return 0 },
		GRS_TYPE_SINK_FUNC:                      func(int) error { return nil },
		GRS_TYPE_SINK_FUNC_NO_ERROR:             func(int) {},
		GRS_TYPE_SINK_FUNC_INPUT_ERROR:          func(int, error) error { return nil },
		GRS_TYPE_SINK_FUNC_INPUT_ERROR_NO_ERROR: func(int, error) {},
	}
	for expectedType, value := range testMap {
		assert.Equal(t, expectedType, GrsTypeOf(value))
	}
}
