# Changes against upstream

The `matweb` branch is `d2lang/mathjax-go` v0.1.2 modified for the static site generator of
[matweb.cz](https://www.matweb.cz). The `main` branch mirrors upstream. The reference for the output is
MathJax 3.2.2 itself, configured as on matweb.cz, not the upstream port.

- `mathjax.go`: a single function `Render` returns the whole `<mjx-container>` and its glyphs separately. `options.go` is gone.
- `internal/svg`: glyphs are drawn with `<use>` from a cache shared by the page (`fontCache: 'global'`).
- `internal/mml/serialize.go`: assistive MathML (`mjx-assistive-mml`), missing upstream.
- `internal/ordered`, `internal/svg/dom.go`: faster and with fewer allocations.
- `internal/tex`:
  - the physics package is removed, it changes the meaning of common commands (`\div`, `\qty`, brackets). `\bra`, `\ket`
    and `\braket` come from the braket package;
  - attributes are set in a fixed order, not in random map order;
  - `\text`, `\mbox` and similar are read as by the textmacros package, other commands inside them are an error;
  - `\det` and `\Pr` are operators with limits, accents and overlines have the same attributes as in MathJax.
- An invalid formula returns an error instead of red text.
- Tests: upstream tests of the changed API and output and their 570 MB of data are removed. `mathjax_test.go` compares
  a sample of formulas with the original MathJax byte by byte.
- Code that `Render` never reaches is removed.

## Using it

The module keeps its upstream name, so merging upstream stays simple:

```
require github.com/d2lang/mathjax-go v0.1.2
replace github.com/d2lang/mathjax-go => github.com/lukashavrlant/mathjax-go v0.1.2-matweb.2
```
