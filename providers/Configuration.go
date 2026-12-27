package providers

import (
	"encoding/json"

	"github.com/mitchellh/mapstructure"
	"github.com/redexp/familymarkup-lsp/v2/state"
)

func ConfigurationChange(ctx *Ctx, config *state.Configuration) (err error) {
	if config.Locale != "" {
		err = SetLocale(config.Locale)
	}

	if root.Config.WarnChildrenWithoutRelations != config.WarnChildrenWithoutRelations {
		for _, doc := range root.Docs {
			doc.NeedDiagnostic = true
		}

		go ctx.Notify("workspace/diagnostic/refresh", nil)
	}

	if root.Config.InlineMarkdownLink != config.InlineMarkdownLink {
		go ctx.Notify("workspace/codeLens/refresh", nil)
	}

	root.Config = *config

	return
}

func GetClientConfiguration(src any) (res state.Configuration, err error) {
	err = mapstructure.Decode(src, &res)

	return
}

type ConfigurationHandlers struct {
	Change ConfigChangeFunc
}

func (req *ConfigurationHandlers) Handle(ctx *Ctx) (res any, validMethod bool, validParams bool, err error) {
	switch ctx.Method {
	case ConfigChangeMethod:
		validMethod = true

		var params state.Configuration
		if err = json.Unmarshal(ctx.Params, &params); err == nil {
			validParams = true
			err = req.Change(ctx, &params)
		}
	}

	return
}

const ConfigChangeMethod = "config/change"

type ConfigChangeFunc func(*Ctx, *state.Configuration) error
