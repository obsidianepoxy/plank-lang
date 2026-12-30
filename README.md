# plank

A small language that reads like a sentence. Written in Go, compiled to its own bytecode,
and running in the browser through WebAssembly.

**Try it:** https://obsidianepoxy.github.io/plank-lang/

```
psst fib.plk — the first fifteen Fibonacci numbers
to fib with n
  if n is under 2
    give n
  done
  give fib of (n minus 1) plus fib of (n minus 2)
done

make i be 0
while i is under 15
  say fib of i
  set i to i plus 1
done
```

No braces, no semicolons. Every statement is a line that ends with a full stop, comments
start with `psst`, and the words are English.

## The whole language

| what | how |
| --- | --- |
| a name | `make x be 5` |
| change it | `set x to x plus 1` |
| say it | `say x` (a line) · `show x` (no line break) |
| decide | `if x is under 3` … `otherwise` … `done` |
| repeat | `while x is under 10` … `done` (and `bail` to leave early) |
| a function | `to add with a, b` … `give a plus b` … `done`, called `add of 2, 3` |
| maths | `plus minus times over mod`, and `-x` |
| compare | `is`, `is not`, `is under`, `is over`, `is not under`, `is not over` |
| logic | `and or not` (short-circuit) |
| text | `"quoted"`, `join a with b`, `size of s`, `s at 0` |
| lists | `list of 1, 2, 3`, `xs at 0`, `set xs at 0 to 9`, `push 5 to xs`, `size of xs` |
| the outside | `host "name" with a, b` — a host function registered by whoever embeds plank |
| a comment | `psst everything after this word is ignored` |

`of` and `at` bind tight: `fib of n plus 1` is `(fib of n) + 1`; use brackets for
`fib of (n minus 1)`.

## Run it

```sh
go build -o plank .
./plank run examples/fib.plk     # compile and run a program
./plank dump examples/fib.plk    # print the bytecode it compiles to
./plank repl                     # type a line, run it
```

## In the browser

`plank.wasm` is the same compiler built with `GOOS=js GOARCH=wasm`. `index.html` is the
playground: an editor with line numbers and colours that follow the text, the output, a
`dump` button, five examples, a one-screen cheat sheet, and a link that carries the whole
program in the URL hash so you can send someone a running program.

```sh
GOOS=js GOARCH=wasm go build -o plank.wasm .
cp "$(go env GOROOT)/misc/wasm/wasm_exec.js" .
```

## How it is built

```
lexer.go      source → tokens             (line numbers kept for every error)
parser.go     tokens → syntax tree        (one function per precedence level)
ast.go        the tree
compiler.go   tree → bytecode             (locals, globals, jump patching)
bytecode.go   the instructions + the disassembler
vm.go         the stack machine           (30 opcodes, a step budget, a call depth cap)
value.go      numbers, strings, true/false, lists, nothing
main.go       the host functions and the shared run path
cli.go        run / dump / repl
wasm.go       the same compiler behind window.plankRun for the browser
```

Values are numbers (float64), strings, true/false, lists and nothing. Functions are
top-level, recursion works, and locals live on the call frame. `and` and `or` short-circuit.
A program that loops forever stops after 20 million steps with a line number, and a call
stack 1000 deep stops with the function's name.

## Tests

```sh
go test ./...          # examples, the language, the errors, the disassembler, the step limit
node site-check.js     # the playground in a real browser (needs puppeteer-core + Chrome)
```

`examples/` holds seven programs with their expected output in `.out` files: hello, fib,
fizzbuzz, primes, gcd, bubble sort — and **brainfuck.plk**, a Brainfuck interpreter written
in plank. That last one is the proof that the language is Turing complete: it runs a real
Brainfuck program and prints `Hello World!`.

The error tests check the message and the line number for the things that go wrong: an
unclosed string, a name that was never made, `give` outside a function, `bail` outside a
loop, the wrong number of arguments, a division by zero, an index outside a list, a block
with no `done`, a stray word at the end of a line, a character the lexer does not know.

MIT.
