package scule_test

import (
	"fmt"

	"tangled.org/given.tngl.sh/go-scule"
)

func ExamplePascalCase() {
	fmt.Println(scule.PascalCase("foo-bar_baz", false))
	fmt.Println(scule.PascalCase("FooBAR", true))
	// Output:
	// FooBarBaz
	// FooBar
}

func ExampleCamelCase() {
	fmt.Println(scule.CamelCase("foo-bar_baz", false))
	// Output: fooBarBaz
}

func ExampleKebabCase() {
	fmt.Println(scule.KebabCase("fooBar_Baz"))
	fmt.Println(scule.KebabCase("foo--bar"))
	// Output:
	// foo-bar-baz
	// foo-bar
}

func ExampleSnakeCase() {
	fmt.Println(scule.SnakeCase("foo-barBaz"))
	// Output: foo_bar_baz
}

func ExampleFlatCase() {
	fmt.Println(scule.FlatCase("foo-barBaz"))
	// Output: foobarbaz
}

func ExampleTrainCase() {
	fmt.Println(scule.TrainCase("FooBARb", false))
	fmt.Println(scule.TrainCase("WWWAuthenticate", false))
	fmt.Println(scule.TrainCase("WWWAuthenticate", true))
	// Output:
	// Foo-BA-Rb
	// WWW-Authenticate
	// Www-Authenticate
}

func ExampleTitleCase() {
	fmt.Println(scule.TitleCase("this-IS-aTitle", false))
	fmt.Println(scule.TitleCase("--foo--bar", false))
	// Output:
	// This is a Title
	// Foo Bar
}

func ExampleUpperFirst() {
	fmt.Println(scule.UpperFirst("hello world!"))
	fmt.Println(scule.LowerFirst("Hello world!"))
	// Output:
	// Hello world!
	// hello world!
}

func ExampleSplitByCase() {
	fmt.Printf("%q\n", scule.SplitByCase("FOOBar"))
	fmt.Printf("%q\n", scule.SplitByCase("foo//Bar.fizBaz", "//", "."))
	fmt.Printf("%q\n", scule.SplitByCase("a//b/c", "/", "//"))
	fmt.Printf("%q\n", scule.SplitByCase("fooÉcole"))
	fmt.Printf("%q\n", scule.SplitByCase("École"))
	// Output:
	// ["FOO" "Bar"]
	// ["foo" "Bar" "fiz" "Baz"]
	// ["a" "b" "c"]
	// ["foo" "École"]
	// ["École"]
}
