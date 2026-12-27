package providers

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"unicode"

	"github.com/redexp/familymarkup-lsp/v2/layout"
	. "github.com/redexp/familymarkup-lsp/v2/state"
	. "github.com/redexp/familymarkup-lsp/v2/types"
	. "github.com/redexp/familymarkup-lsp/v2/utils"
	fm "github.com/redexp/familymarkup-parser"
	proto "github.com/tliron/glsp/protocol_3_16"
)

const SymbolKindFamily = proto.SymbolKindConstant
const SymbolKindMember = proto.SymbolKindField

func DocSymbols(_ *Ctx, params *proto.DocumentSymbolParams) (res any, err error) {
	uri := NormalizeUri(params.TextDocument.URI)

	err = root.UpdateDirty()

	if err != nil {
		return
	}

	list := make([]proto.DocumentSymbol, 0)

	for f := range root.FamiliesByUriIter(uri) {
		symbol := proto.DocumentSymbol{
			Kind:           proto.SymbolKindNamespace,
			Name:           f.Name,
			Range:          LocToRange(f.Node.Loc),
			SelectionRange: LocToRange(f.Node.Name.Loc()),
			Children:       make([]proto.DocumentSymbol, 0),
		}

		for mem := range f.MembersIter() {
			r := LocToRange(mem.Person.Name.Loc())

			symbol.Children = append(symbol.Children, proto.DocumentSymbol{
				Kind:           SymbolKindMember,
				Name:           mem.Name,
				Detail:         new(fmt.Sprintf("%s %s", f.Name, mem.Name)),
				Range:          r,
				SelectionRange: r,
			})
		}

		list = append(list, symbol)
	}

	return list, nil
}

func AllSymbols(_ *Ctx, params *WorkspaceSymbolParams) (list []SymbolInformation, err error) {
	defer func() {
		if err != nil {
			return
		}

		if list == nil {
			list = make([]SymbolInformation, 0)
			return
		}

		if len(list) < 2 {
			return
		}

		slices.SortFunc(list, func(a, b SymbolInformation) int {
			dir := strings.Compare(a.Name, b.Name)

			if dir == 0 && a.Kind == SymbolKindMember && b.Kind == SymbolKindMember {
				return strings.Compare(*a.ContainerName, *b.ContainerName)
			}

			return dir
		})

		indexes := make(map[int]struct{})

		for i := 1; i < len(list); i++ {
			item := list[i]
			prev := list[i-1]

			if item.Kind == SymbolKindMember &&
				prev.Kind == SymbolKindMember &&
				item.Name == prev.Name &&
				*item.ContainerName == *prev.ContainerName {
				indexes[i] = struct{}{}
				indexes[i-1] = struct{}{}
			}
		}

		for index := range indexes {
			p := list[index].member.Person

			if p.Side == fm.SideTargets {
				list[index].Details = L("child_of_source", p.Relation.Sources.Format())
			} else {
				list[index].Details = p.Relation.Sources.Format()
			}
		}
	}()

	parts := splitQuery(params.Query)
	count := len(parts)

	addFamily := func(f *Family, name string) {
		if params.OnlyMembers {
			return
		}

		list = append(list, SymbolInformation{
			SymbolInformation: proto.SymbolInformation{
				Kind: SymbolKindFamily,
				Name: name,
				Location: proto.Location{
					URI:   f.Uri,
					Range: LocToRange(f.Node.Name.Loc()),
				},
			},
		})
	}

	addMember := func(f *Family, mem *Member, name string, surname string) {
		list = append(list, SymbolInformation{
			member: mem,
			SymbolInformation: proto.SymbolInformation{
				Kind:          SymbolKindMember,
				Name:          name,
				ContainerName: &surname,
				Location: proto.Location{
					URI:   f.Uri,
					Range: LocToRange(mem.Person.Name.Loc()),
				},
			},
		})
	}

	if count == 0 {
		for f := range root.FamilyIter() {
			addFamily(f, f.Name)

			for mem := range f.MembersIter() {
				addMember(f, mem, mem.Name, f.Name)
			}
		}

		return
	}

	surnameQuery := parts[count-1]

	for f := range root.FamilyIter() {
		surname := ""

		for name := range f.NamesIter() {
			if startsWith(name, surnameQuery) {
				surname = name
				break
			}
		}

		if count == 1 && surname != "" {
			addFamily(f, surname)
			continue
		}

		if params.ExactMatch && count > 1 && surname == "" {
			continue
		}

		for mem := range f.MembersIter() {
			for name := range mem.NamesIter() {
				if !startsWith(name, parts[0]) {
					continue
				}

				if params.ExactMatch && surname != "" {
					addMember(f, mem, name, surname)
					break
				}

				title := name

				if surname != "" {
					title = fmt.Sprintf("%s %s", name, surname)
				}

				addMember(f, mem, title, f.Name)

				break
			}
		}
	}

	return
}

func ResolveSymbol(_ *Ctx, symbol *WorkspaceSymbol) (res *proto.SymbolInformation, err error) {
	res = &proto.SymbolInformation{
		Kind:          symbol.Kind,
		Name:          symbol.Name,
		ContainerName: symbol.ContainerName,
	}

	getFamily := func(name string) (*Family, error) {
		f, exist := root.Families[name]

		if !exist {
			return nil, fmt.Errorf("family not found")
		}

		return f, nil
	}

	var f *Family

	if symbol.Kind == proto.SymbolKindNamespace || (symbol.Kind == SymbolKindFamily && symbol.ContainerName == nil) {
		f, err = getFamily(symbol.Name)

		if err != nil {
			return
		}

		res.Location = proto.Location{
			URI:   f.Uri,
			Range: LocToRange(f.Node.Loc),
		}
	} else if symbol.Kind == SymbolKindFamily {
		f, err = getFamily(*symbol.ContainerName)

		if err != nil {
			return
		}

		parts := strings.Split(symbol.Name, " ")
		name := parts[0]

		mem, exist := f.Members[name]

		if !exist {
			return nil, fmt.Errorf("member not found")
		}

		res.Location = proto.Location{
			URI:   f.Uri,
			Range: LocToRange(mem.Person.Name.Loc()),
		}
	}

	return
}

func MemberSymbol(_ *Ctx, params *MemberSymbolParams) (res *proto.SymbolInformation, err error) {
	uri := NormalizeUri(params.URI)

	ref := root.GetRefByPosition(uri, params.Position)

	if ref == nil || ref.Member == nil {
		return
	}

	mem := ref.Member

	res = &proto.SymbolInformation{
		Kind:          SymbolKindMember,
		Name:          mem.Name,
		ContainerName: new(mem.Family.Name),
		Location: proto.Location{
			URI:   mem.Family.Uri,
			Range: LocToRange(mem.Person.Name.Loc()),
		},
	}

	return
}

func PathBetweenSymbols(_ *Ctx, params *PathBetweenSymbolsParams) (res PathBetweenSymbolsResult, err error) {
	if len(params.Persons) < 2 {
		err = fmt.Errorf("persons_length_invalid - expected 2, got %d", len(params.Persons))
		return
	}

	members := make([]*Member, 0, len(params.Persons))

	for i, p := range params.Persons {
		name := strings.TrimSpace(p.Name)
		surname := strings.TrimSpace(p.Surname)

		if name == "" {
			err = fmt.Errorf("name_required - person %d", i)
			return
		}
		if surname == "" {
			err = fmt.Errorf("surname_required - person %d", i)
			return
		}

		f, mem := root.FindMember(surname, name)

		if mem == nil {
			if f == nil {
				err = fmt.Errorf("member_not_found - person %d", i)
			} else {
				err = fmt.Errorf("member_in_family_not_found - person %d, family %s, name %s", i, f.Name, name)
			}
			return
		}

		members = append(members, mem)
	}

	list, relTypes, err := layout.ShortestPath(root, members, false)

	if err != nil {
		return
	}

	res.Path = make([]SymbolInformation, 0, len(list))

	for i, p := range list {
		token := p.Token()

		if token == nil {
			err = fmt.Errorf("invalid graph person token")
			return
		}

		item := SymbolInformation{
			SymbolInformation: proto.SymbolInformation{
				Kind:          SymbolKindMember,
				Name:          token.Text,
				ContainerName: &p.Family.Name.Text,
				Location: proto.Location{
					URI:   p.Family.Uri,
					Range: LocToRange(token.Loc()),
				},
			},
		}

		if i+1 < len(list) {
			item.Details = string(relTypes[i])
		}

		res.Path = append(res.Path, item)
	}

	return
}

func splitQuery(query string) []string {
	query = strings.TrimSpace(query)

	list := make([]string, 0)

	if query == "" {
		return list
	}

	chars := []rune(query)
	from := 0

	for i, r := range chars {
		if r == ' ' || unicode.IsUpper(r) {
			if i == 0 {
				continue
			}

			str := strings.TrimSpace(string(chars[from:i]))

			if str != "" {
				list = append(list, strings.ToLower(str))
			}

			from = i
		}
	}

	list = append(list, strings.ToLower(string(chars[from:])))

	return list
}

func startsWith(name string, q string) bool {
	return strings.HasPrefix(strings.ToLower(name), q)
}

type WorkspaceSymbolOptions struct {
	ResolveProvider bool `json:"resolveProvider"`
}

type WorkspaceSymbol struct {
	proto.SymbolInformation

	Data any `json:"data,omitempty"`
}

type SymbolInformation struct {
	proto.SymbolInformation

	Details string `json:"details,omitempty"`
	member  *Member
}

type WorkspaceHandler struct {
	WorkspaceSymbol        WorkspaceSymbolFunc
	WorkspaceSymbolResolve WorkspaceSymbolResolveFunc
	MemberSymbol           MemberSymbolFunc
	PathBetweenSymbols     PathBetweenSymbolsFunc
}

func (req *WorkspaceHandler) Handle(ctx *Ctx) (res any, validMethod bool, validParams bool, err error) {
	switch ctx.Method {
	case proto.MethodWorkspaceSymbol:
		validMethod = true

		var params WorkspaceSymbolParams
		if err = json.Unmarshal(ctx.Params, &params); err == nil {
			validParams = true
			res, err = req.WorkspaceSymbol(ctx, &params)
		}

	case MethodWorkspaceSymbolResolve:
		validMethod = true

		var params WorkspaceSymbol
		if err = json.Unmarshal(ctx.Params, &params); err == nil {
			validParams = true
			res, err = req.WorkspaceSymbolResolve(ctx, &params)
		}

	case MethodMemberSymbol:
		validMethod = true

		var params MemberSymbolParams
		if err = json.Unmarshal(ctx.Params, &params); err == nil {
			validParams = true
			res, err = req.MemberSymbol(ctx, &params)
		}

	case MethodPathBetweenSymbols:
		validMethod = true

		var params PathBetweenSymbolsParams
		if err = json.Unmarshal(ctx.Params, &params); err == nil {
			validParams = true
			res, err = req.PathBetweenSymbols(ctx, &params)
		}
	}

	return
}

type WorkspaceSymbolFunc func(ctx *Ctx, params *WorkspaceSymbolParams) ([]SymbolInformation, error)

type WorkspaceSymbolParams struct {
	proto.WorkspaceSymbolParams

	ExactMatch  bool `json:"exactMatch"`
	OnlyMembers bool `json:"onlyMembers"`
}

const MethodWorkspaceSymbolResolve = "workspaceSymbol/resolve"

type WorkspaceSymbolResolveFunc func(ctx *Ctx, symbol *WorkspaceSymbol) (*proto.SymbolInformation, error)

const MethodMemberSymbol = "workspaceSymbol/member"

type MemberSymbolFunc func(ctx *Ctx, params *MemberSymbolParams) (*proto.SymbolInformation, error)

type MemberSymbolParams struct {
	URI      Uri            `json:"URI"`
	Position proto.Position `json:"position"`
}

const MethodPathBetweenSymbols = "workspaceSymbol/path"

type PathBetweenSymbolsFunc func(_ *Ctx, params *PathBetweenSymbolsParams) (res PathBetweenSymbolsResult, err error)

type PathBetweenSymbolsParams struct {
	Persons []NameSurname `json:"persons"`
}

type NameSurname struct {
	Name    string `json:"name"`
	Surname string `json:"surname"`
}

type PathBetweenSymbolsResult struct {
	Path []SymbolInformation `json:"path"`
}
