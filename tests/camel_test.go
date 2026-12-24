package scule_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"tangled.org/given.tngl.sh/go-scule"
)

func TestCamelCase(t *testing.T) {
	testCases := [][2]string{
		{"FooBarBaz", "fooBarBaz"},
		{"FOO_BAR", "fOOBAR"},
	}

	for _, test := range testCases {
		assert.Equal(t, test[1], scule.CamelCase(test[0], false))
	}
}

func TestCamelCaseWithNormalization(t *testing.T) {
	testCases := [][2]string{
		{"FooBarBaz", "fooBarBaz"},
		{"FOO_BAR", "fooBar"},
	}

	for _, test := range testCases {
		assert.Equal(t, test[1], scule.CamelCase(test[0], true))
	}
}
