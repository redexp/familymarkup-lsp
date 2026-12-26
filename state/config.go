package state

type Configuration struct {
	Locale                       string `json:"locale" mapstructure:"locale"`
	WarnChildrenWithoutRelations bool   `json:"warnChildrenWithoutRelations" mapstructure:"warnChildrenWithoutRelations"`
	InlineMarkdownLink           bool   `json:"inlineMarkdownLink" mapstructure:"inlineMarkdownLink"`
}
