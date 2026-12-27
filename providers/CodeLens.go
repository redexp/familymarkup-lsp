package providers

import (
	"fmt"

	"github.com/redexp/familymarkup-lsp/v2/utils"
	proto "github.com/tliron/glsp/protocol_3_16"
)

func CodeLens(_ *Ctx, params *proto.CodeLensParams) (list []proto.CodeLens, err error) {
	if !root.Config.InlineMarkdownLink {
		return
	}

	uri := NormalizeUri(params.TextDocument.URI)

	for f := range root.FamiliesByUriIter(uri) {
		for mem := range f.MembersIter() {
			if mem.Person.Unknown != nil || mem.Origin != nil {
				continue
			}

			files := root.MdFiles.Find(f.Name, mem.Name)

			if len(files) == 0 {
				continue
			}

			count := ""

			if len(files) > 1 {
				count = fmt.Sprintf(" %d", len(files))
			}

			r := utils.TokenToRange(mem.Person.Name)

			locations := make([]proto.Location, 0, len(files))

			for _, path := range files {
				locations = append(locations, proto.Location{
					URI: path,
				})
			}

			list = append(list, proto.CodeLens{
				Range: r,
				Command: &proto.Command{
					Title:   "📝" + count,
					Command: "familymarkup.codeLens",
					Arguments: []any{
						params.TextDocument.URI,
						r.Start,
						locations,
						"peek",
					},
				},
			})
		}
	}

	return
}
