package cataloglist

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// example reads the listing the documentation shows.
func example(t *testing.T) *Listing {
	t.Helper()
	l, err := Load(filepath.Join("..", "..", "testdata", "examples", "catalog-list.json"))
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func TestValidateAcceptsTheDocumentCatalogListWrites(t *testing.T) {
	if p := example(t).Validate(); !p.OK() {
		t.Fatalf("the example reports %v", p.All())
	}
}

func TestValidateRefusesWhatCatalogListCannotWrite(t *testing.T) {
	count := func(n int) *int { return &n }
	for name, mutate := range map[string]func(*Listing){
		"an unnamed model":       func(l *Listing) { l.Models[0].Name = "" },
		"models out of order":    func(l *Listing) { l.Models = []Model{{Name: "b"}, {Name: "a"}} },
		"one model twice":        func(l *Listing) { l.Models = append(l.Models, l.Models[0]) },
		"a zero packaging count": func(l *Listing) { l.Chips[0].Packaging.GPUsPerNode = count(0) },
		"an unnamed drafter":     func(l *Listing) { l.Models[0].Drafters[0].Name = "" },
	} {
		l := example(t)
		mutate(l)
		if p := l.Validate(); p.OK() {
			t.Errorf("%s: accepted", name)
		}
	}
	// A stated count is a count, so a packaging the entry fixes is accepted.
	l := example(t)
	l.Chips[0].Packaging.GPUsPerNode = count(8)
	if p := l.Validate(); !p.OK() {
		t.Errorf("a stated packaging count is refused: %v", p.All())
	}
}

func TestParseRefusesWhatTheStrictDecoderRefuses(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "testdata", "examples", "catalog-list.json"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Parse("t.json", data); err != nil {
		t.Fatalf("the example is refused: %v", err)
	}
	for name, doc := range map[string]string{
		"unknown key":  strings.Replace(string(data), `"models"`, `"notes": "x", "models"`, 1),
		"repeated key": strings.Replace(string(data), `"models"`, `"models": [], "models"`, 1),
		"another case": strings.Replace(string(data), `"fabrics"`, `"Fabrics"`, 1),
	} {
		if _, err := Parse("t.json", []byte(doc)); err == nil {
			t.Errorf("%s: parsed", name)
		}
	}
}
