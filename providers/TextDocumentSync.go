package providers

import (
	"strings"

	. "github.com/redexp/familymarkup-lsp/v2/state"
	"github.com/redexp/familymarkup-lsp/v2/utils"
	proto "github.com/tliron/glsp/protocol_3_16"
)

func DocOpen(_ *Ctx, params *proto.DidOpenTextDocumentParams) (err error) {
	uri := NormalizeUri(params.TextDocument.URI)

	if !utils.IsFamilyUri(uri) {
		return
	}

	text := params.TextDocument.Text

	if doc, ok := root.Docs[uri]; ok && doc.Text == text {
		doc.Open = true
		return
	}

	root.DirtyUris.SetText(uri, UriOpen, text)

	return
}

func DocClose(_ *Ctx, params *proto.DidCloseTextDocumentParams) (err error) {
	uri := NormalizeUri(params.TextDocument.URI)

	root.CloseDoc(uri)

	return
}

func DocChange(_ *Ctx, params *proto.DidChangeTextDocumentParams) (err error) {
	uri := NormalizeUri(params.TextDocument.URI)

	for _, wrap := range params.ContentChanges {
		switch change := wrap.(type) {
		case proto.TextDocumentContentChangeEventWhole:
			root.DirtyUris.SetText(uri, UriChange, change.Text)

		case proto.TextDocumentContentChangeEvent:
			if change.Range == nil {
				root.DirtyUris.SetText(uri, UriChange, change.Text)
				continue
			}

			doc, ok := root.Docs[uri]

			if !ok {
				root.DirtyUris.SetText(uri, UriChange, change.Text)
				continue
			}

			root.DirtyUris.ChangeText(doc, change.Range, change.Text)
		}
	}

	return
}

func DocCreate(ctx *Ctx, params *proto.CreateFilesParams) error {
	sendMdRefresh := false

	for _, file := range params.Files {
		uri := NormalizeUri(file.URI)

		if utils.IsMarkdownUri(uri) {
			root.MdFiles.Add(uri, root.FindFolder(uri))
			sendMdRefresh = true
		}
	}

	if sendMdRefresh {
		go ctx.Notify("workspace/codeLens/refresh", nil)
	}

	return nil
}

func DocRename(ctx *Ctx, params *proto.RenameFilesParams) error {
	sendMdRefresh := false

	for _, file := range params.Files {
		oldUri := NormalizeUri(file.OldURI)
		newUri := NormalizeUri(file.NewURI)

		doc, ok := root.Docs[oldUri]

		if ok {
			root.DirtyUris.Set(oldUri, UriDelete)

			if _, ok = root.Docs[newUri]; !ok {
				root.DirtyUris.SetText(newUri, UriCreate, doc.Text)
			}

			continue
		}

		if utils.IsMarkdownUri(newUri) {
			root.MdFiles.Add(newUri, root.FindFolder(newUri))
		}

		if utils.IsMarkdownUri(oldUri) {
			delete(root.MdFiles, oldUri)
			sendMdRefresh = true
			continue
		}

		if utils.IsFamilyUri(oldUri) {
			continue
		}

		oldFolder := toFolderUri(oldUri)
		newFolder := toFolderUri(newUri)

		for uri, doc := range root.Docs {
			if !strings.HasPrefix(uri, oldFolder) {
				continue
			}

			root.DirtyUris.Set(uri, UriDelete)

			newUri = strings.Replace(uri, oldFolder, newFolder, 1)

			if _, ok := root.Docs[newUri]; ok {
				continue
			}

			root.DirtyUris.SetText(newUri, UriCreate, doc.Text)
		}

		for uri := range root.MdFiles {
			if !strings.HasPrefix(uri, oldFolder) {
				continue
			}

			delete(root.MdFiles, uri)
			sendMdRefresh = true

			newUri = strings.Replace(uri, oldFolder, newFolder, 1)

			if _, ok := root.MdFiles[newUri]; ok {
				continue
			}

			root.MdFiles.Add(newUri, root.FindFolder(newUri))
		}
	}

	if sendMdRefresh {
		go ctx.Notify("workspace/codeLens/refresh", nil)
	}

	return nil
}

func DocDelete(ctx *Ctx, params *proto.DeleteFilesParams) error {
	sendMdRefresh := false

	for _, file := range params.Files {
		uri := NormalizeUri(file.URI)

		if _, ok := root.Docs[uri]; ok {
			root.DirtyUris.Set(uri, UriDelete)
			continue
		}

		if utils.IsMarkdownUri(uri) {
			delete(root.MdFiles, uri)
			sendMdRefresh = true
			continue
		}

		if utils.IsFamilyUri(uri) {
			continue
		}

		folder := toFolderUri(uri)

		for u := range root.Docs {
			if strings.HasPrefix(u, folder) {
				root.DirtyUris.Set(u, UriDelete)
			}
		}

		for u := range root.MdFiles {
			if strings.HasPrefix(u, folder) {
				delete(root.MdFiles, u)
				sendMdRefresh = true
			}
		}
	}

	if sendMdRefresh {
		go ctx.Notify("workspace/codeLens/refresh", nil)
	}

	return nil
}

func toFolderUri(uri string) string {
	if !strings.HasSuffix(uri, "/") {
		uri += "/"
	}

	return uri
}
