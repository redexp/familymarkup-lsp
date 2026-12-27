package layout

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/redexp/familymarkup-lsp/v2/state"
	"github.com/redexp/familymarkup-lsp/v2/types"
)

func TestAlignTree(t *testing.T) {
	tests := []struct {
		name string
		text string
		want []string
	}{
		{
			name: "family without relations",
			text: "Fam\n",
			want: nil,
		},
		{
			name: "partner becomes main person of another relation",
			text: "Fam\n\nIvan + Olha =\nPetro\n\nOlha + Stepan =\nMaria\n",
			want: []string{
				"Ivan(+Olha(Petro))",
				"Olha(+Stepan(Maria))",
			},
		},
		{
			name: "child becomes main person of another relation",
			text: "Fam\n\nIvan + Olha =\nPetro\n\nPetro + Anna =\nMaria\n",
			want: []string{
				"Ivan(+Olha(Petro(+Anna(Maria))))",
			},
		},
		{
			name: "children without partner before relation with partner",
			text: "Fam\n\nIvan =\nPetro\nAnna\n\nIvan + Olha =\nMaria\n",
			want: []string{
				"Ivan(Petro Anna +Olha(Maria))",
			},
		},
		{
			name: "children without partner after relation with partner",
			text: "Fam\n\nIvan + Olha =\nMaria\n\nIvan =\nPetro\nAnna\n",
			want: []string{
				"Ivan(+Olha(Maria) Petro Anna)",
			},
		},
		{
			name: "children without partner between relations with partners",
			text: "Fam\n\nIvan + Olha =\nMaria\n\nIvan =\nPetro\nAnna\n\nIvan + Nina =\nTaras\n",
			want: []string{
				"Ivan(+Olha(Maria) Petro Anna +Nina(Taras))",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := alignText(t, tt.text)

			var got []string

			for _, p := range f.Roots {
				got = append(got, personToString(p))
			}

			if !slices.Equal(got, tt.want) {
				t.Errorf("\n got: %q\nwant: %q", got, tt.want)
			}

			if len(f.Bounding) == 0 {
				t.Error("family has no bounding")
			}
		})
	}
}

func TestAlignPartnerLinks(t *testing.T) {
	f := alignText(t, "Fam\n\nIvan + Olha =\nPetro\n\nOlha + Stepan =\nMaria\n")

	if len(f.Roots) != 2 || len(f.Roots[0].Children) != 1 {
		t.Fatalf("unexpected roots: %d", len(f.Roots))
	}

	partner := f.Roots[0].Children[0]
	main := f.Roots[1]

	// partner has no surname, so its label is empty
	wantLinks(t, "partner", partner, SvgPersonLink{Rect: main.AbsRect()})
	wantLinks(t, "main", main, SvgPersonLink{Label: "Fam", Rect: partner.AbsRect()})
}

func wantLinks(t *testing.T, name string, p *SvgPerson, want ...SvgPersonLink) {
	t.Helper()

	if !slices.Equal(p.Links, want) {
		t.Errorf("%s links\n got: %+v\nwant: %+v", name, p.Links, want)
	}
}

func alignText(t *testing.T, text string) *SvgFamily {
	t.Helper()

	dir := t.TempDir()

	if err := os.WriteFile(filepath.Join(dir, "test.fml"), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}

	root := state.CreateRoot()
	root.SetFolders([]types.Uri{dir})

	if err := root.UpdateDirty(); err != nil {
		t.Fatal(err)
	}

	families, _ := Align(root, AlignParams{FontRatio: 0.615})

	if len(families) != 1 {
		t.Fatalf("len(families) = %d, want 1", len(families))
	}

	return families[0]
}

// personToString formats person as "[separator]Name(child child)"
func personToString(p *SvgPerson) string {
	s := p.Name

	if p.Rel != nil {
		s = p.Rel.Separator + s
	}

	if len(p.Children) == 0 {
		return s
	}

	children := make([]string, len(p.Children))

	for i, child := range p.Children {
		children[i] = personToString(child)
	}

	return s + "(" + strings.Join(children, " ") + ")"
}
