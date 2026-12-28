package mathjax

import (
	"compress/gzip"
	"encoding/json"
	"os"
	"testing"
)

// pair is a formula and its rendering by the original MathJax 3.2.2.
type pair struct {
	TeX     string
	Display bool
	HTML    string
}

// The sample was picked from all formulas on matweb.cz.
func TestSampleMatchesMathJax(t *testing.T) {
	file, err := os.Open("testdata/sample.json.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	zip, err := gzip.NewReader(file)
	if err != nil {
		t.Fatal(err)
	}
	var sample []pair
	if err := json.NewDecoder(zip).Decode(&sample); err != nil {
		t.Fatal(err)
	}
	if len(sample) < 100 {
		t.Fatalf("sample has only %d formulas", len(sample))
	}
	for _, p := range sample {
		formula, err := Render(p.TeX, p.Display)
		if err != nil {
			t.Errorf("%s: %v", p.TeX, err)
		} else if formula.HTML != p.HTML {
			t.Errorf("%s:\nwant %s\ngot  %s", p.TeX, p.HTML, formula.HTML)
		}
	}
}

func TestInvalidFormulaIsError(t *testing.T) {
	for _, source := range []string{
		`\neexistuje`, `\frac{1}`, `\sqrt{2`, `x}`, `\left( x`, `\begin{matrix} 1`, `a^b^c`, `\begin{neznam}x\end{neznam}`,
		`\text{a \neexistuje}`, `\text{a_1}`, `\mbox{$x}`, `\qty{5}`,
	} {
		if _, err := Render(source, false); err == nil {
			t.Errorf("%s: rendered without an error", source)
		}
	}
}

// Without the physics package its commands are unknown and \ket comes from braket.
func TestNoPhysics(t *testing.T) {
	for _, tex := range []string{`\qty{x}`, `\dv{x}`, `\vb{x}`, `\comm{a}{b}`} {
		if _, err := Render(tex, false); err == nil {
			t.Errorf("%s should be an unknown command", tex)
		}
	}
	for tex, expanded := range map[string]string{
		`\ket{0}`: `{\vert {0} \rangle}`, `\bra{0}`: `{\langle {0} \vert}`, `\ketbra{0}{1}`: `{\vert {0} \rangle\langle {1} \vert}`,
	} {
		got, err := Render(tex, false)
		want, wantErr := Render(expanded, false)
		if err != nil || wantErr != nil || got.HTML != want.HTML {
			t.Errorf("%s differs from %s: %v", tex, expanded, err)
		}
	}
	if _, err := Render(`\braket{a|b}`, false); err != nil {
		t.Error(err)
	}
}
