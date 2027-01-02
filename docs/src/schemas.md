# Schemas

`defschema` declares a type with named fields. Each field has a type.

```clojure
(defschema Person
  {:name :: string
   :age :: int})

(def main :: int
  (fn []
    (let [ada :: Person {:name "Ada" :age 36}]
      (prn (get ada :name) (get ada :age)))))
```

```text
Ada 36
```

## get

`(get value :field)` returns one field. `prn` cannot print a whole value, so print its fields.

## assoc

`(assoc value :field new)` returns a copy with one field changed. The original does not change.

```clojure
(defschema Person
  {:name :: string
   :age :: int})

(def main :: int
  (fn []
    (let [ada :: Person {:name "Ada" :age 36}
          older :: Person (assoc ada :age 37)]
      (prn (get ada :age) (get older :age)))))
```

```text
36 37
```

## Schemas inside schemas

A field can have another schema as its type, or the schema itself.

```clojure
(defschema Country
  {:name :: string})

(defschema Person
  {:name :: string
   :country :: Country})

(def main :: int
  (fn []
    (let [uk :: Country {:name "UK"}
          ada :: Person {:name "Ada" :country uk}]
      (prn (get (get ada :country) :name)))))
```

```text
UK
```

## Omitted fields

Set every field when you create a value. The compiler accepts a value with missing fields, but modo does not define what they contain.
