# UCUM Unit Converter & Validator

A small browser tool for [UCUM](https://ucum.org) (Unified Code for Units of
Measure): it converts values between units and validates UCUM unit codes.

Everything runs locally in the browser — the UCUM implementation is compiled to
WebAssembly, so no requests leave the page.

Live: <https://iimos.github.io/ucum-conv/>

## Features

- **Conversion** — converts a number from one unit to another, including
  compound and annotated units (`kg/m2`, `mm[Hg]`, `[lb_av]`, `Cel`, `[degF]`).
- **Validation** — checks whether a string is a valid UCUM unit expression and
  reports the parser error with its position (`unknown unit "zzz" at position 0`).
- **Exact arithmetic** — conversion factors are applied as rational numbers
  (`math/big.Rat`), not floats. Terminating decimals are printed exactly; other
  results are rounded to 15 significant digits and shown with `≈`.
- **Flexible numbers** — `1.5`, `1,5`, `1e-3`, `1/3`, negatives; spaces,
  non-breaking spaces and apostrophes are ignored as digit separators.
- **Convenience** — live conversion while typing, unit swap button, example
  chips, 76 common UCUM codes in an autocomplete list, and a copy button.
- **Shareable links** — the value and both units are mirrored into the page URL
  (`?value=100&from=Cel&to=%5BdegF%5D`), so a link opens the same conversion.
  A **Copy link** button copies the current address.
- Everything degrades gracefully: inputs and examples stay disabled until the
  WebAssembly module has loaded.

## Usage

Requires Go 1.26+ (js/wasm target).

```sh
./build.sh
```

The script builds `main.wasm`, refreshes `wasm_exec.js` from the local Go
toolchain (the two must match), and prints how to serve the page:

```sh
python3 -m http.server 8080
# open http://localhost:8080
```

A web server is required: browsers refuse to instantiate WebAssembly fetched
from a `file://` URL.

## Development

`main.wasm` is committed, so the page works without a build step, but it must be
rebuilt after any Go change:

```sh
GOOS=js GOARCH=wasm go build -o main.wasm .
```

Run the tests with the normal (non-wasm) toolchain:

```sh
go test ./...
```

The tests cover number parsing, exact/rounded formatting, conversion, error
handling and a guard that every unit offered by `index.html` is valid UCUM.

### JavaScript API

```js
validateUCUM("kg/m2");
// { valid: true, reason: "UCUM is valid" }

convertUCUM("1", "kg", "[lb_av]");
// { ok: true, value: "2.20462262184878", from: "kg", to: "[lb_av]", exact: false }
```

On failure the result is `{ valid: false, reason }` or `{ ok: false, error }`.

## Credits

Conversion and parsing are provided by the [iimos/ucum](https://github.com/iimos/ucum)
library.
