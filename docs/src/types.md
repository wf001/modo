# Types and literals

| Type | Example values | Notes |
|---|---|---|
| `int` | `42`, `-7` | 32-bit signed integer |
| `double` | `3.14`, `-0.5` | 64-bit floating point. Needs digits on both sides of the point |
| `string` | `"hello"` | There is no escape for a double quote |
| `bool` | `true`, `false` | |
| `nil` | `nil` | Both a type and its only value |
| `[int]` | `[1 2 3]` | A [vector](vectors.md). `[[int]]` is a vector of vectors |
| `Person` | `{:name "Ada"}` | A type declared with [`defschema`](schemas.md) |

```clojure
(def main :: int
  (fn []
    (prn 42 3.14 "hello" true)
    (prn nil)))
```

```text
42 3.14 hello true
nil
```

## Type signatures

A type signature follows a name and starts with `::`. Every `def` and every `let` binding needs one.

In a function signature, `=>` separates the parameters, and the last type is the return type:

| Signature | Meaning |
|---|---|
| `:: int` | An `int`, or a function without parameters that returns an `int` |
| `:: int => bool` | Takes an `int` and returns a `bool` |
| `:: int => string => nil` | Takes an `int` and a `string`, and returns `nil` |

## Numbers do not convert

modo does not convert between `int` and `double`. `(+ 1 1.5)` is an error. Write `(+ 1.0 1.5)`.

An `int` that goes past the 32-bit range wraps around.

`prn` shows a `double` with up to six significant digits:

```clojure
(def main :: int
  (fn []
    (prn 1.23456789 1.0)))
```

```text
1.23457 1
```
