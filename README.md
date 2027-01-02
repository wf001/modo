<div align="center">
<picture align="center">
  <!-- ダークテーマ用 -->
  <source srcset="https://raw.githubusercontent.com/wf001/mkdirp.com/refs/heads/dev/project/modo/static/logo_large_light.svg" width="70%" media="(prefers-color-scheme: dark)" />
  
  <!-- ライトテーマ用（デフォルト） -->
  <img src="https://raw.githubusercontent.com/wf001/mkdirp.com/refs/heads/dev/project/modo/static/logo_large_dark.svg" width="70%" alt="Logo" />
</picture>
</div>

# modo, Programming language

![GitHub release (latest by date)](https://img.shields.io/github/v/release/wf001/modo)
![GitHub go.mod Go version (subdirectory of monorepo)](https://img.shields.io/github/go-mod/go-version/wf001/modo?filename=go.mod)
![GitHub Workflow Status](https://img.shields.io/github/actions/workflow/status/wf001/modo/ci.yaml?branch=dev)

**modo** is a statically typed, functional programming language inspired by Clojure and Haskell. 

Designed with simplicity and clarity in mind, it embraces the principles that,
- Explicit is better than implicit 
- there should be one — and preferably only one — obvious way to do it. 

modo uses LLVM as its backend, enabling high-performance native code generation.


## ✨ Features
- **Functional-first** language design
- **Static type system** inspired by Haskell
- **Minimal, clean syntax** inspired by Clojure
- **LLVM backend** for native code generation


## 📦 Example: FizzBuzz in modo

``` clojure
(def fizzbuzz :: int => int => nil
  (fn [n max] 
    (let [fizz ::int 3
          buzz ::int 5]
      (if (= n max)
        nil
        (if (= 0 (mod n (* fizz buzz)))
          (prn "FizzBuzz")
          (if (= 0 (mod n fizz))
            (prn "Fizz")
            (if (= 0 (mod n buzz))
              (prn "Buzz")
              (prn n)))))
      (fizzbuzz (+ 1 n) max))))

(def main :: int
  (fn []
    (fizzbuzz 1 20)))

```

## 🛠️ Installation
modo is tested on macOS (Apple Silicon) with LLVM 17. Other environments are untested.

### 1. Install LLVM
modo uses `lli` to run programs, and `llc` and `clang` to build executables. They must be in your `PATH`.

``` sh
brew install llvm@17
export PATH="$(brew --prefix llvm@17)/bin:$PATH"
```

### 2. Install modo
Download the binary for Apple Silicon:

``` sh
curl -LO https://github.com/wf001/modo/releases/download/v0.0.15/modo0.0.15.arm64-apple.tar.gz
tar -xzf modo0.0.15.arm64-apple.tar.gz
./modo/bin/modo --version
```

Or build it from source with Go 1.23.2 or later. This creates `modo` in the current directory:

``` sh
git clone https://github.com/wf001/modo.git
cd modo
make init
make build
./modo --version
```

Put the `modo` binary in a directory in your `PATH` to use the commands below.

## 🚀 Usage
Save the FizzBuzz example as `fizzbuzz.modo`.

``` sh
modo run fizzbuzz.modo                  # run a program
modo build fizzbuzz.modo -o fizzbuzz    # build an executable
modo repl                               # start an interactive session
```

If `modo build` fails with `library 'System' not found`, see [Getting started](docs/src/getting-started.md#if-the-build-cannot-find-the-library-system).

## 🚧 Status
modo is at an early stage, and the language can still change.

- **Works:** `int`, `double`, `string`, `bool`, `nil`, vectors, schemas (`defschema`), functions, recursion, `let`, `if`, and built-in functions such as `prn`, `map`, `filter` and `reduce`
- **Does not work yet:** comments, `cond`, `->`, `->>`, `pop` and empty vectors

See [Current limitations](docs/src/limitations.md) for the full list.

## 📚 Documentation
Read [the modo Language Reference](docs/src/SUMMARY.md).

It is written with [mdBook](https://rust-lang.github.io/mdBook/). To read it in a browser, install mdBook and run:

``` sh
mdbook serve docs --open
```

## 🤝 Contributing
(TBD)

## 📄 License
modo is provided under the [MIT License](LICENSE).

