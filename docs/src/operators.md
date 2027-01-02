# Operators

Operators come first, as in `(+ 1 2)`. Each one takes two arguments of the same type. Nest them to combine more values: `(+ 1 (+ 2 3))`.

| Operator | Meaning | Types | Result |
|---|---|---|---|
| `+` `-` `*` `/` | Arithmetic | `int`, `double` | Same as the arguments |
| `mod` | Remainder | `int`, `double` | Same as the arguments |
| `=` | Equal | `int`, `double`, `bool` | `bool` |
| `<` `>` | Less than, greater than | `int`, `double` | `bool` |
| `and` `or` | Logical and, or | `bool` | `bool` |

```clojure
(def main :: int
  (fn []
    (prn (+ 1 2) (/ 5 2) (/ 5.0 2.0) (mod 17 5))
    (prn (= 3 3) (< 2 1) (and true false) (or true false))))
```

```text
3 2 2.5 2
true false false true
```

Dividing one `int` by another drops the fraction.

Using `/` or `mod` on an `int` with zero as the second argument stops the program with a runtime error.

`=` also accepts strings, but the result can be wrong. See [Current limitations](limitations.md).
