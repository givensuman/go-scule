package scule_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"tangled.org/given.tngl.sh/go-scule"
)

func TestPascalCase(t *testing.T) {
	testCases := [][2]string{
		{"", ""},
		{"foo", "Foo"},
		{"foo-bAr", "FooBAr"},
		{"FooBARb", "FooBARb"},
		{"foo_bar-baz/qux", "FooBarBazQux"},
		{"FOO_BAR", "FOOBAR"},
		{"foo--bar-Baz", "FooBarBaz"},
	}

	for _, test := range testCases {
		assert.Equal(t, test[1], scule.PascalCase(test[0], false))
	}
}

func TestPascalCaseWithNormalization(t *testing.T) {
	testCases := [][2]string{
		{"", ""},
		{"foo", "Foo"},
		{"foo-bAr", "FooBAr"},
		{"FooBARb", "FooBaRb"},
		{"foo_bar-baz/qux", "FooBarBazQux"},
		{"FOO_BAR", "FooBar"},
		{"foo--bar-Baz", "FooBarBaz"},
	}

	for _, test := range testCases {
		assert.Equal(t, test[1], scule.PascalCase(test[0], true))
	}
}
