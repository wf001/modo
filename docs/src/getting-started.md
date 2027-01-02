# Getting started

See the [README](https://github.com/wf001/modo#%EF%B8%8F-installation) for how to install modo and LLVM.

## Your first program

Save this as `hello.modo`:

```clojure
(def main :: int
  (fn []
    (prn "Hello, modo!")))
```

```text
Hello, modo!
```

Every program needs a function named `main`. The program starts there.

`prn` prints its arguments, separated by spaces, and then a newline.

## Running a program

| Command | What it does |
|---|---|
| `modo run hello.modo` | Runs the program with `lli` |
| `modo run --exec '(def main :: int (fn [] (prn 1)))'` | Runs the program given as text |
| `modo build hello.modo -o hello` | Writes an executable named `hello` |
| `modo repl` | Starts an interactive session |

Without `-o`, `modo build` writes the executable to `./main`.

In the REPL, type one expression at a time, such as `(+ 1 2)`. The REPL prints its value. You cannot define your own functions there. Type `exit` to quit.

Add `--verbose` or `--debug` to see what the compiler does.

## If the build cannot find the library 'System'

On macOS, `modo build` can fail with `ld: library 'System' not found`. This happens when Homebrew's `clang` looks for a macOS SDK that is not installed. `modo run` still works, because it does not use `clang`.

Put Apple's `clang` first in `PATH` for the build:

```sh
mkdir -p ~/.local/modo-clang
ln -s /usr/bin/clang ~/.local/modo-clang/clang
PATH="$HOME/.local/modo-clang:$PATH" modo build hello.modo -o hello
```
