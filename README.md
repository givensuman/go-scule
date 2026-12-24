![go-scule logo](./assets/logo.svg)

# go-scule

[![Go Reference](https://pkg.go.dev/badge/tangled.org/given.tngl.sh/go-scule.svg)](https://pkg.go.dev/tangled.org/given.tngl.sh/go-scule)

Developed on [Tangled](https://tangled.org/given.tngl.sh/go-scule). The [GitHub repository](https://github.com/givensuman/go-scule) is a mirror.

## Installation

```bash
go get tangled.org/given.tngl.sh/go-scule
```

```go
import "tangled.org/given.tngl.sh/go-scule"
```

## Usage

### `PascalCase(str string, normalize bool) string`

Splits string and joins by PascalCase convention:

```go
scule.PascalCase("foo-bar_baz", false)
// FooBarBaz
```

**Notice:** If an uppercase letter is followed by other uppercase letters (like `FooBAR`), they are preserved. You can use the `normalize` parameter for strictly following pascalCase convention.

### `CamelCase(str string, normalize bool) string`

Splits string and joins by camelCase convention:

```go
scule.CamelCase("foo-bar_baz", false)
// fooBarBaz
```

### `KebabCase(str string) string`

Splits string and joins by kebab-case convention:

```go
scule.KebabCase("fooBar_Baz")
// foo-bar-baz
```

**Notice:** It does **not** preserve case.

### `SnakeCase(str string) string`

Splits string and joins by snake_case convention:

```go
scule.SnakeCase("foo-barBaz")
// foo_bar_baz
```

### `FlatCase(str string) string`

Splits string and joins by flatcase convention:

```go
scule.FlatCase("foo-barBaz")
// foobarbaz
```

### `TrainCase(str string, normalize bool) string`

Split string and joins by Train-Case (a.k.a. HTTP-Header-Case) convention:

```go
scule.TrainCase("FooBARb", false)
// Foo-BA-Rb
```

**Notice:** If an uppercase letter is followed by other uppercase letters (like `WWWAuthenticate`), they are preserved (=> `WWW-Authenticate`). You can use the `normalize` parameter for strictly only having the first letter uppercased.

### `TitleCase(str string, normalize bool) string`

With Title Case all words are capitalized, except for minor words.
A compact regex of common minor words (such as `a`, `for`, `to`) is used to automatically keep them lower case.

```go
scule.TitleCase("this-IS-aTitle", false)
// This is a Title
```

### `UpperFirst(str string) string`

Converts first character to upper case:

```go
scule.UpperFirst("hello world!")
// Hello world!
```

### `LowerFirst(str string) string`

Converts first character to lower case:

```go
scule.LowerFirst("Hello world!")
// hello world!
```

### `SplitByCase(str string, splitters ...string) []string`

- Splits at the splitters provided, which may be longer than one character (default: `"-"`, `"_"`, `"/"`, `"."`, `" "`)
- Keeps an empty part between two adjacent splitters
- Splits when case changes from lower to upper or upper to lower
- Ignores numbers for case changes
- Case is preserved in returned value
- Is an irreversible function since splitters are omitted

## Requirements

Requires Go 1.24 or later.

## Acknowledgement

This was a port of [unjs/scule](https://unjs.io/packages/scule) to Go.

## License

[MIT](./LICENSE)
