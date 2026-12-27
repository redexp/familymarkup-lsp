package providers

import (
	"encoding/json"
	"fmt"

	"github.com/redexp/familymarkup-lsp/v2/layout"
	"github.com/redexp/familymarkup-lsp/v2/state"
	. "github.com/redexp/familymarkup-lsp/v2/types"
	"github.com/redexp/familymarkup-lsp/v2/utils"
	proto "github.com/tliron/glsp/protocol_3_16"
)

func SvgFamilies(_ *Ctx, params *SvgFamiliesParams) (SvgFamiliesResult, error) {
	families, relations := layout.Align(root, layout.AlignParams{
		FontRatio: params.FontRatio,
	})

	return SvgFamiliesResult{
		Families:  families,
		Relations: relations,
	}, nil
}

func SvgPath(_ *Ctx, params *SvgPathParams) (res SvgPathResult, err error) {
	members := make([]*state.Member, 0, len(params.Persons))

	for i, p := range params.Persons {
		ref := root.GetRefByPosition(NormalizeUri(p.URI), p.Position)

		if ref == nil || ref.Member == nil {
			err = fmt.Errorf("person at index %d - not found", i)
			return
		}

		members = append(members, ref.Member)
	}

	list, _, err := layout.ShortestPath(root, members, true)

	if err != nil {
		return
	}

	res.Path = make([]SvgPathPerson, 0, len(list))

	for _, p := range list {
		res.Path = append(res.Path, SvgPathPerson{
			URI:      p.Family.Uri,
			Position: utils.TokenToPosition(p.Token()),
		})
	}

	return
}

type SvgHandlers struct {
	Families SvgFamiliesFunc
	Path     SvgPathFunc
}

func (req *SvgHandlers) Handle(ctx *Ctx) (res any, validMethod bool, validParams bool, err error) {
	switch ctx.Method {
	case SvgFamiliesMethod:
		validMethod = true

		var params SvgFamiliesParams
		if err = json.Unmarshal(ctx.Params, &params); err == nil {
			validParams = true
			res, err = req.Families(ctx, &params)
		}

	case SvgPathMethod:
		validMethod = true

		var params SvgPathParams
		if err = json.Unmarshal(ctx.Params, &params); err == nil {
			validParams = true
			res, err = req.Path(ctx, &params)
		}
	}

	return
}

const SvgFamiliesMethod = "svg/families"

type SvgFamiliesParams struct {
	URI       Uri     `json:"URI"`
	FontRatio float64 `json:"fontRatio"`
}

type SvgFamiliesResult struct {
	Families  []*layout.SvgFamily   `json:"families"`
	Relations []*layout.SvgRelation `json:"relations"`
}

type SvgFamiliesFunc func(*Ctx, *SvgFamiliesParams) (SvgFamiliesResult, error)

const SvgPathMethod = "svg/path"

type SvgPathParams struct {
	Persons []SvgPathPerson `json:"persons"`
}

type SvgPathPerson struct {
	URI      Uri            `json:"uri"`
	Position proto.Position `json:"position"`
}

type SvgPathResult struct {
	Path []SvgPathPerson `json:"path"`
}

type SvgPathFunc func(*Ctx, *SvgPathParams) (SvgPathResult, error)
