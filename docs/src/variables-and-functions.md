# Variables and functions

`def` gives a name to a value or a function at the top level of a file.

## Values

```clojure
(def greeting :: string "hello")
(def total :: int (+ 1 2))

(def main :: int
  (fn []
    (prn greeting total)))
```

```text
hello 3
```

## Functions

`fn` takes the parameter names in `[]`, followed by one or more expressions. The value of the last expression is the return value.

```clojure
(def add :: int => int => int
  (fn [a b]
    (+ a b)))

(def main :: int
  (fn []
    (prn (add 1 2))))
```

```text
3
```

Define a function before the code that calls it.

## Functions without parameters

Call a function without parameters by its name alone, without parentheses:

```clojure
(def answer :: int
  (fn []
    42))

(def main :: int
  (fn []
    (prn answer)))
```

```text
42
```

## Loops

modo has no loop syntax. Use recursion:

```clojure
(def countdown :: int => nil
  (fn [n]
    (prn n)
    (if (= n 1)
      nil
      (countdown (- n 1)))))

(def main :: int
  (fn []
    (countdown 3)))
```

```text
3
2
1
```

## Names

Use letters, digits and underscores, such as `add_one`. Hyphens are not allowed.

A name cannot contain `def`, `fn`, `let` or `if`, even as part of a longer word. For example, `diff` and `default` are errors.
