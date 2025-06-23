package utils

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGetArgsMap(t *testing.T) {
	r := require.New(t)

	var val testStruct

	m, ok := GetArgsMap(&val)
	r.True(ok)
	r.NotNil(m)

	expectM := map[string]interface{}{
		"value1": &val.Val1,
		"Val2":   &val.Val2,
	}

	r.Equal(expectM, m)
}

type (
	testStruct struct {
		Val1 string `db:"value1"`
		Val2 int
		Val3 bool `db:"-"`
		val4 interface{}
	}
)
