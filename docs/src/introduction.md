# Introduction

modo is a statically typed, functional programming language. Its syntax comes from Clojure, and its type signatures are inspired by Haskell. The compiler generates LLVM IR.

This reference describes modo 0.0.15 for people who write modo programs. modo is at an early stage, and the language can still change. [Current limitations](limitations.md) lists what does not work yet.

Code examples are followed by the output they print.

The functions `prn`, `nth`, `conj`, `get` and `assoc` are described on the pages where they are used. `map`, `filter` and `reduce` also exist, and will be described in a separate chapter.
