package layout

import (
	"errors"
	"fmt"
	"slices"
	"sync"

	"github.com/dominikbraun/graph"
	. "github.com/redexp/familymarkup-lsp/v2/state"
	"github.com/redexp/familymarkup-lsp/v2/types"
	fm "github.com/redexp/familymarkup-parser"
)

func CreateGraphFamilies(root *Root) ([]*GraphFamily, []*GraphRelation) {
	personMem := make(map[*fm.Person]*Member)

	for ref := range root.RefsIter() {
		switch ref.Type {
		case RefTypeName, RefTypeNameSurname:
			mem := ref.Member

			if mem.Origin != nil {
				mem = mem.Origin
			}

			personMem[ref.Person] = mem

		case RefTypeOrigin:
			personMem[ref.Person] = ref.Member.Origin
		}
	}

	memGP := make(map[*Member]*GraphPerson)

	findGP := func(p *fm.Person) (gp *GraphPerson, mem *Member) {
		mem, ok := personMem[p]

		if ok {
			gp = memGP[mem]
		}

		return
	}

	var list []*GraphFamily

	for f, doc := range root.FmFamilyIter() {
		gf := &GraphFamily{
			Uri:  doc.Uri,
			Name: f.Name,
		}

		list = append(list, gf)

		for _, rel := range f.Relations {
			if !rel.IsFamilyDef {
				continue
			}

			var mainPerson *fm.Person
			restPersons := make([]*fm.Person, 0, len(rel.Sources.Persons))

			for _, p := range rel.Sources.Persons {
				if !isValidPerson(p) {
					continue
				}

				if mainPerson == nil && p.Surname == nil {
					mainPerson = p
					continue
				}

				restPersons = append(restPersons, p)
			}

			if mainPerson == nil {
				if len(restPersons) == 0 {
					continue
				}

				mainPerson = restPersons[0]
				restPersons = restPersons[1:]
			}

			var gp *GraphPerson
			partners := make([]*GraphPerson, len(restPersons))
			var mem *Member

			gp, mem = findGP(mainPerson)

			if gp == nil || gp.isPartner {
				gp = createGraphPerson(gf, mainPerson)
				memGP[mem] = gp
				gf.RootPersons = append(gf.RootPersons, gp)
			}

			for i, p := range restPersons {
				partner := createGraphPerson(gf, p)
				partner.isPartner = true

				mem = personMem[p]

				if mem != nil {
					if _, ok := memGP[mem]; !ok {
						memGP[mem] = partner
					}
				}

				partners[i] = partner
			}

			gr := &GraphRelation{
				Partners: partners,
			}

			for _, sep := range rel.Sources.Separators {
				gr.Separators = append(gr.Separators, sep.Text)
			}

			if rel.Label != nil {
				gr.Label = rel.Label.Text
			}

			gp.Relations = append(gp.Relations, gr)

			if rel.Targets == nil {
				continue
			}

			for _, p := range rel.Targets.Persons {
				if !isValidPerson(p) {
					continue
				}

				child := createGraphPerson(gf, p)
				gr.Children = append(gr.Children, child)

				mem = personMem[p]

				if mem != nil {
					memGP[mem] = child
				}
			}
		}
	}

	setLink := func(p *GraphPerson) {
		mem := personMem[p.Person]

		if mem == nil {
			return
		}

		if link, ok := memGP[mem]; ok && p != link {
			p.Link = link
		}
	}

	var wg sync.WaitGroup

	wg.Go(func() {
		for _, gf := range list {
			gf.WalkSkipPartners(func(p *GraphPerson) {
				setLink(p)

				for _, rel := range p.Relations {
					for _, partner := range rel.Partners {
						setLink(partner)
					}
				}
			})
		}
	})

	var relations []*GraphRelation

	wg.Go(func() {
		for f := range root.FmFamilyIter() {
			for _, rel := range f.Relations {
				if rel.IsFamilyDef {
					continue
				}

				gr := &GraphRelation{
					Partners: make([]*GraphPerson, 0, len(rel.Sources.Persons)),
				}

				if rel.Label != nil {
					gr.Label = rel.Label.Text
				}

				for _, p := range rel.Sources.Persons {
					gp, _ := findGP(p)

					if gp == nil {
						continue
					}

					gr.Partners = append(gr.Partners, gp)
				}

				if rel.Targets != nil {
					gr.Children = make([]*GraphPerson, 0, len(rel.Targets.Persons))

					for _, p := range rel.Targets.Persons {
						gp, _ := findGP(p)

						if gp == nil {
							continue
						}

						gr.Children = append(gr.Children, gp)
					}
				}

				if len(gr.Partners)+len(gr.Children) < 2 {
					continue
				}

				relations = append(relations, gr)
			}
		}
	})

	wg.Wait()

	return list, relations
}

func ShortestPath(root *Root, members []*Member, includeSiblings bool) (list []*GraphPerson, relTypes []GraphPersonRelType, err error) {
	if len(members) < 2 {
		err = fmt.Errorf("members_length_invalid - expect 2, got %d", len(members))
		return
	}

	personHash := func(p *GraphPerson) *GraphPerson {
		return p
	}

	g := graph.New(personHash)

	families, _ := CreateGraphFamilies(root)

	persons := make([]*GraphPerson, len(members))

	found := 0

	edge := func(a *GraphPerson, b *GraphPerson, t GraphPersonRelType) {
		_ = g.AddEdge(a, b, graph.EdgeAttribute("type", string(t)))
	}

	var add func(*GraphPerson)

	add = func(p *GraphPerson) {
		err := g.AddVertex(p)

		if err != nil {
			return
		}

		if p.Link != nil {
			add(p.Link)
			edge(p, p.Link, GraphLinkRel)
		}

		if found == len(persons) {
			return
		}

		for i, mem := range members {
			if p.Person == mem.Person {
				persons[i] = p
				found++
				break
			}
		}
	}

	for _, f := range families {
		f.WalkSkipPartners(func(p *GraphPerson) {
			for _, rel := range p.Relations {
				for _, child := range rel.Children {
					add(child)
					edge(p, child, GraphChildRel)
				}

				for _, partner := range rel.Partners {
					add(partner)
					edge(p, partner, GraphPartnerRel)

					for _, child := range rel.Children {
						edge(partner, child, GraphChildRel)
					}
				}

				if includeSiblings {
					for i := 0; i < len(rel.Children); i++ {
						for j := i + 1; j < len(rel.Children); j++ {
							edge(rel.Children[i], rel.Children[j], GraphSiblingRel)
						}
					}
				}
			}
		})
	}

	for i, person := range persons {
		if person == nil {
			err = fmt.Errorf("graph_person_not_found - person %d", i)
			return
		}
	}

	list, err = graph.ShortestPath(g, persons[0], persons[1])

	if err != nil {
		if errors.Is(err, graph.ErrTargetNotReachable) {
			err = fmt.Errorf("path_not_found")
		}

		return
	}

	for i := 0; i < len(list)-1; i++ {
		p := list[i]
		next := list[i+1]

		e, _ := g.Edge(p, next)
		t := GraphPersonRelType(e.Properties.Attributes["type"])

		if t == GraphChildRel && (p.IsParentOf(next) || p.Person.Side == fm.SideSources) {
			t = GraphParentRel
		}

		relTypes = append(relTypes, t)
	}

	return
}

type GraphFamily struct {
	Name        *fm.Token
	RootPersons []*GraphPerson

	Uri       types.Uri
	svgFamily *SvgFamily
}

func (f *GraphFamily) Walk(cb func(*GraphPerson)) {
	for _, p := range f.RootPersons {
		p.Walk(cb)
	}
}

func (f *GraphFamily) WalkSkipPartners(cb func(*GraphPerson)) {
	for _, p := range f.RootPersons {
		p.WalkSkipPartners(cb)
	}
}

type GraphPerson struct {
	Family    *GraphFamily
	Person    *fm.Person
	Link      *GraphPerson
	Relations []*GraphRelation

	isPartner bool
	svgPerson *SvgPerson
}

func (p *GraphPerson) Token() (token *fm.Token) {
	if p.Person == nil {
		return nil
	}

	if p.Person.Unknown != nil {
		token = p.Person.Unknown
	} else {
		token = p.Person.Name
	}

	return
}

func (p *GraphPerson) Walk(cb func(*GraphPerson)) {
	cb(p)

	for _, rel := range p.Relations {
		for _, partner := range rel.Partners {
			cb(partner)
		}

		for _, child := range rel.Children {
			child.Walk(cb)
		}
	}
}

func (p *GraphPerson) WalkSkipPartners(cb func(*GraphPerson)) {
	cb(p)

	for _, rel := range p.Relations {
		for _, child := range rel.Children {
			child.Walk(cb)
		}
	}
}

func (p *GraphPerson) IsParentOf(child *GraphPerson) bool {
	for _, rel := range p.Relations {
		if slices.Contains(rel.Children, child) {
			return true
		}
	}

	return false
}

type GraphRelation struct {
	Separators []string
	Label      string
	Partners   []*GraphPerson
	Children   []*GraphPerson
}

type GraphPersonRelType string

const (
	GraphPartnerRel GraphPersonRelType = "partner"
	GraphParentRel  GraphPersonRelType = "parent"
	GraphChildRel   GraphPersonRelType = "child"
	GraphSiblingRel GraphPersonRelType = "sibling"
	GraphLinkRel    GraphPersonRelType = "link"
)

func createGraphPerson(f *GraphFamily, p *fm.Person) *GraphPerson {
	return &GraphPerson{
		Family: f,
		Person: p,
	}
}

func isValidPerson(p *fm.Person) bool {
	return p.Name != nil || p.Unknown != nil
}

type PersonId struct {
	Uri types.Uri
	Pos fm.Position
}
