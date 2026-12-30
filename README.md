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
| a reason on a condition | `if x is under 3 because "the base case"` … `why` prints the last decision and its reason |
| a checkpoint | `remember` saves every name, `rewind` puts them all back |

`of` and `at` bind tight: `fib of n plus 1` is `(fib of n) + 1`; use brackets for
`fib of (n minus 1)`.

## Two things other languages do not have

**A condition can carry its reason.** Write `because "…"` after the condition of an `if` or a
`while`, and the language keeps it: every time that condition is tested the reason and its
answer are recorded, and the statement `why` prints the last one.

```
if n is under 2 because "the base case"
  give n
done
why
```

```
line 4: the base case — false
```

It is a trace that is part of the grammar rather than a debugger: the explanation lives in the
program, next to the test it explains.

**A program can put its own state back.** `remember` saves a copy of every named value,
`rewind` restores the most recent copy — in the middle of a run, as an ordinary statement.
Nothing is re-executed and nothing is undone by the host; the VM restores the whole set of
names at once.

```
make x be 1
remember
set x to 99
say x        psst 99
rewind
say x        psst 1
```

## Maths

The host library is shared by the browser and the command line:

`pi`, `e`, `sin`, `cos`, `tan`, `asin`, `acos`, `atan`, `atan2`, `sqrt`, `cbrt`, `pow`, `hypot`,
`exp`, `log`, `log10`, `abs`, `floor`, `ceil`, `round`, `min`, `max`, `random`

```
say host "sin" with (host "pi") over 2
say host "pow" with 2, 10
```

## Run it

```sh
go build -o plank .
./plank run examples/fib.plk     # compile and run a program
./plank dump examples/fib.plk    # print the bytecode it compiles to
./plank repl                     # type a line, run it
```

## Drawing

Inside the browser the host functions include a small canvas API, so a program can paint:

| host call | what it draws |
| --- | --- |
| `host "clear" with "#0b1016"` | fill the box with a colour |
| `host "rect" with x, y, w, h, "#fff"` | a filled rectangle |
| `host "circle" with x, y, r, "#fff"` | a filled circle |
| `host "line" with x1, y1, x2, y2, "#fff"` | a line |
| `host "text" with x, y, "hi", "#fff"` | a word |
| `host "width"` · `host "height"` | the size of the box |

and a few numbers: `host "random"`, `host "sin" with x`, `host "cos" with x`, `host "sqrt" with x`,
`host "abs" with x`, `host "floor" with x`.

A program that defines **`to frame with t`** is called once for every screen refresh, so it can
draw a moving picture — `t` counts the frames. `examples/draw/` has five of them: rain, bounce,
stars, wave, and the wallpaper that runs in the strip on the page.

```
psst bounce.plk — one ball, gravity, and the floor.
make x be 160
make y be 40
make vx be 2.4
make vy be 0

to frame with t
  set vy to vy plus 0.4
  set x to x plus vx
  set y to y plus vy
  if y is over (host "height") minus 12
    set y to (host "height") minus 12
    set vy to -vy times 0.82
  done
  host "clear" with "#101418"
  host "circle" with x, y, 11, "#f0b429"
done
```

## In the browser

`plank.wasm` is the same compiler built with `GOOS=js GOARCH=wasm`. `index.html` is a plain
page: a text box for the program, a text box for the output, a picture box when the program
draws, a `run` button, a `dump` button, ten examples to load, and a link that carries the whole
program in the URL hash so you can send someone a running program.

- **Open a `.plk` file** with the file picker on the page, or link to one with
  `?file=examples/draw/rain.plk`.
- **The wallpaper** at the bottom of the page is a plank program (`examples/draw/wallpaper.plk`)
  that the page calls once per frame, like any other drawing example.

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
in plank. `examples/draw/` holds the five drawing programs; they need a canvas, so the
browser check runs them. That last one is the proof that the language is Turing complete: it runs a real
Brainfuck program and prints `Hello World!`.

The error tests check the message and the line number for the things that go wrong: an
unclosed string, a name that was never made, `give` outside a function, `bail` outside a
loop, the wrong number of arguments, a division by zero, an index outside a list, a block
with no `done`, a stray word at the end of a line, a character the lexer does not know.

MIT.
