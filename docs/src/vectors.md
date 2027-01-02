# Vectors

A vector holds values of one type. Separate them with spaces, not commas. Its type is the element type in `[]`.

```clojure
(def main :: int
  (fn []
    (let [numbers :: [int] [10 20 30]
          names :: [string] ["Ada" "Grace"]]
      (prn numbers)
      (prn names))))
```

```text
[10 20 30]
[Ada Grace]
```

An empty vector, `[]`, is not supported.

## nth

`(nth vector index)` returns one element. The first index is 0. An index outside the vector gives `nil`.

```clojure
(def main :: int
  (fn []
    (let [numbers :: [int] [10 20 30]]
      (prn (nth numbers 1))
      (prn (nth numbers 3)))))
```

```text
20
nil
```

## conj

`(conj vector value)` returns a new vector with the value added at the end. The original does not change.

```clojure
(def main :: int
  (fn []
    (let [numbers :: [int] [10 20]
          more :: [int] (conj numbers 30)]
      (prn numbers)
      (prn more))))
```

```text
[10 20]
[10 20 30]
```

## Vectors of vectors

```clojure
(def main :: int
  (fn []
    (let [rows :: [[int]] [[1 2] [3]]]
      (prn (nth rows 0))
      (prn (nth (nth rows 0) 1)))))
```

```text
[1 2]
2
```

`prn` cannot print a whole vector of vectors. Take out an inner vector with `nth` first.
