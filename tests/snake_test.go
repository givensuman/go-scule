package scule_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"tangled.org/given.tngl.sh/go-scule"
)

func TestSnakeCase(t *testing.T) {
	testCases := [][2]string{
		{"FooBarBaz", "foo_bar_baz"},
		{"FOO_BAR", "foo_bar"},
	}

	for _, test := range testCases {
		assert.Equal(t, test[1], scule.SnakeCase(test[0]))
	}
}
