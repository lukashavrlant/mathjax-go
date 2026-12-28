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
