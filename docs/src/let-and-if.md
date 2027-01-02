# let and if

## let

`let` names values for use inside its body. Each binding is a name, a type and a value. A binding can use the ones before it.

```clojure
(def main :: int
  (fn []
    (let [x :: int 1
          y :: int (+ x 2)]
      (prn x)
      (prn y))))
```

```text
1
3
```

The value of `let` is the value of the last expression in its body.

A name bound with `let` must be unique in the whole file, even between functions. Using `y` in two `let` expressions is an error.

## if

`if` takes a condition, an expression for true and an expression for false. All three are required.

```clojure
(def sign :: int => string
  (fn [n]
    (if (< n 0)
      "negative"
      (if (= n 0)
        "zero"
        "positive"))))

(def main :: int
  (fn []
    (prn (sign -5) (sign 0) (sign 8))))
```

```text
negative zero positive
```

When there is nothing to do in one case, write `nil`.

`if` cannot be passed directly as an argument, as in `(prn (if ...))`. Put the `if` in a function and call it, as above.
