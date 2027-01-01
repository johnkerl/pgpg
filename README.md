# pgpg

PGPG is the Pretty Good Parser Generator.

## CI status

[![Go build status](https://github.com/johnkerl/pgpg/actions/workflows/ci-go.yml/badge.svg)](https://github.com/johnkerl/pgpg/actions/workflows/ci-go.yml)
[![Python build status](https://github.com/johnkerl/pgpg/actions/workflows/ci-py.yml/badge.svg)](https://github.com/johnkerl/pgpg/actions/workflows/ci-py.yml)
[![JS build status](https://github.com/johnkerl/pgpg/actions/workflows/ci-js.yml/badge.svg)](https://github.com/johnkerl/pgpg/actions/workflows/ci-js.yml)

## Sample apps

You might take a look at [pgpg-experiments](https://github.com/johnkerl/pgpg-experiments) which is intended as
an evolving template for ways to use PGPG.

## Goals

* Implement a few basic algorithms.
* Reuse code whenever possible
  * Across multiple algorithms like LALR/LR
* Make good use of classes---e.g. `lexer.match()` rather than global `match()` which are commonly used in intro-to-parsing textbooks.
* Be lucid above all else. Lexing/parsing is ubiquitous in the modern world, and forms a large part of our world. Yet sadly such tools are too often arcane and confusing. PGPG is transparent, inclusive, and explains itself openly.
* Offer choices.
  * Sometimes a parser-generator is overkill---for simpler grammars, a hand-written lexer and a hand-written recursive-descent parser are quite satisfactory. PGPG offers reusable, easy-to-understand examples here.
  * Sometimes a hand-written lexer/parser is underkill---yet parser-generators can be complex and intimidating. Here, too, PGPG offers reusable, easy-to-understand examples.
  * PGPG offers classes that reduce code-duplication for various lex/parse implementations: you can reuse what you want, and hand-write what you want.
  * PGPG offers grammar-to-parser all in one process invocation, or parser-generate to language-independent storage (probably JSON), or traditional parser-generate directly to implementation-language code.

## Languages

* Implementation initially in Go
  * Maybe Python and/or JavaScript and/or Rust later
  * Aim for non-clever abstraction and concept reuse
  * Try to use language-independent data structures when possible
* Generator initially in Go
  * Maybe Python and/or JavaScript and/or Rust later
  * Try to use language-independent data structures when possible

## Applications

* Self-education and experimentation
* Promotion of parser-generation knowledge
* Use this in [Miller](https://github.com/johnkerl/miller)
* I'd love to get the latency lowered and flexibility increased to the point where I can
  simply play around with language design at will.

## Build commands

```bash
# Build everything (lib, generator, apps/go/generated, apps/go) and run tests
make
make -C lib/go test
make -C generators/go test

# Build and test individual modules
make -C lib/go             # Build lib (core libraries for generators)
make -C lib/go test        # Run lib tests
make -C generators/go      # Build generator executables
make -C generators/go test # Run generator tests
make -C apps/go/generated  # Generate lexers/parsers (output: apps/go/generated, apps/jsons)
make -C apps/go            # Build CLI runner tools

# Format code
make -C lib/go fmt
make -C generators/go fmt
make -C apps/go/generated fmt
make -C apps/go fmt

# Static analysis (requires: go install honnef.co/go/tools/cmd/staticcheck@latest)
make -C generators/go staticcheck

# Pre-push check (fmt + build + test)
make -C lib/go dev
make -C generators/go dev
```

## Running a single test

```bash
cd lib/go    && go test ./pkg/lexers/ -run TestEBNFLexer
cd generators/go && go test ./pkg/lexgen/ -run TestCodegen
```

## Testing parsers interactively

```bash
# Manual (hand-written) parsers: prefix "m:"
./apps/go/tryparse -e m:pemdas '1*2+3'
./apps/go/tryparse -e m:vic 'x = x + 1'

# Generated parsers: prefix "g:"
./apps/go/tryparse -e g:pemdas '1+2*3'
./apps/go/tryparse -e g:json '{"a": [1, 2, 3]}'
./apps/go/tryparse -e g:lisp '(+ 1 (* 2 3))'

# Debug flags (flags before parser name)
./apps/go/tryparse -tokens -states -stack -e g:pemdas '1+2'

# Test lexers
./apps/go/trylex -e m:pemdas '1+2*3'
./apps/go/trylex -e g:pemdas '1+2*3'
```

## Releasing

From an up-to-date `main`, run [mktags.sh](mktags.sh) with the new version, which must be of the form `vN.N.N`:

```bash
git checkout main
git pull
./mktags.sh v1.2.3
```

This creates two tags on the current commit, and pushes both to `origin`:

* `v1.2.3` is for the repo as a whole.
* `go/v1.2.3` is for the Go module, which is in the `go/` subdirectory. Go requires that prefix in order to find the version.

The script tags whatever commit is checked out: it does not check the branch, or whether it is up to date.

Projects which use PGPG can then upgrade:

```bash
go get github.com/johnkerl/pgpg/go@v1.2.3
go mod tidy
```

They should also regenerate their lexers and parsers, since changes to the code-generation templates only take effect in regenerated code.
