package main_test

import (
	"testing"

	h "github.com/redexp/familymarkup-lsp/v2/providers"
	proto "github.com/tliron/glsp/protocol_3_16"
)

const semanticTokensText = `
Family

Name + Name? =
Name3 (Nam)

Nam + Name? =
Name4


Family2

Name + Name? =
Name5
`

func TestSemanticTokensFull(t *testing.T) {
	_, err := h.Initialize(nil, &proto.InitializeParams{})

	if err != nil {
		t.Fatalf("Initialize: %v", err)
	}

	uri := "file:///test/semanticTokens.family"

	err = h.DocOpen(nil, &proto.DidOpenTextDocumentParams{
		TextDocument: proto.TextDocumentItem{
			URI:  uri,
			Text: semanticTokensText,
		},
	})

	if err != nil {
		t.Fatalf("DocOpen: %v", err)
	}

	res, err := h.SemanticTokensFull(nil, &proto.SemanticTokensParams{
		TextDocument: proto.TextDocumentIdentifier{
			URI: uri,
		},
	})

	if err != nil {
		t.Errorf("SemanticTokensFull: %v", err)
	}

	if res == nil || res.Data == nil {
		t.Errorf("res is nil")
		return
	}

	if len(res.Data) != 5*18 {
		t.Errorf("res.Data len %d expected %d", len(res.Data)/5, 18)
	}

	// unknown document should return empty tokens without error
	res, err = h.SemanticTokensFull(nil, &proto.SemanticTokensParams{
		TextDocument: proto.TextDocumentIdentifier{
			URI: "file:///test/not-exist.family",
		},
	})

	if err != nil {
		t.Errorf("SemanticTokensFull not-exist: %v", err)
	}

	if res == nil || len(res.Data) != 0 {
		t.Errorf("not-exist: expected empty tokens, got %v", res)
	}
}
