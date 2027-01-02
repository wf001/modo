# Current limitations

This page lists what does not work in modo 0.0.15.

## Not supported

| Feature | What to do instead |
|---|---|
| Comments (`;`) | None |
| `cond` | Nest `if` |
| `->` and `->>` | Nest the calls |
| `pop` | None |
| `not`, `<=`, `>=` | Combine `=`, `<`, `>` and `or`, or use `if` |
| Functions without a name as arguments | Define the function with `def` and pass its name |
| `nil` after the first argument, as in `(prn 1 nil)` | None |
| Empty vectors (`[]`) | None |
| Vectors of schemas (`[Person]`) | None |
| Reading fields of a schema value passed as a parameter | Call `get` where the value is created, and pass the field |

## Known problems

- **Comparing strings.** `=` can return `true` for two different strings. For example, `(= "foo" "bar")` is `true`.
- **Argument checks.** The compiler does not check the number or the types of the arguments in a function call. A wrong call can print a wrong value instead of an error.
- **Line breaks.** modo joins the lines of a file without adding a space. Indent every line inside an expression. Without indentation, the last word of one line and the first word of the next become one word.
- **Error messages.** Some mistakes give an unclear message, such as `invalid memory address or nil pointer dereference`. Messages do not include a line number.
