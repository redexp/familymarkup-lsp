package providers

import (
	"strings"

	proto "github.com/tliron/glsp/protocol_3_16"
)

func TypeDefinition(_ *Ctx, params *proto.TypeDefinitionParams) (res any, err error) {
	fa, err := getDefinition(params.TextDocument.URI, params.Position)

	if err != nil || fa == nil || fa.Member == nil {
		return
	}

	mem := fa.Member

	files := root.MdFiles.Find(mem.Family.Name, mem.Name)

	if len(files) == 0 {
		return
	}

	uri := files[0]

	if len(files) > 1 {
		uris := make([]string, 4)
		values := []string{mem.Name + ".", "index.", "main.", "bio."}

		for _, path := range files {
			for i, value := range values {
				if strings.Contains(path, value) {
					uris[i] = path
					break
				}
			}
		}

		for _, path := range uris {
			if path != "" {
				uri = path
				break
			}
		}
	}

	res = proto.Location{
		URI: uri,
		Range: proto.Range{
			Start: proto.Position{
				Line:      0,
				Character: 0,
			},
			End: proto.Position{
				Line:      0,
				Character: 0,
			},
		},
	}

	return
}
