package model

type StrategyConfig struct {
	Name         string         `json:"name"`
	Category     string         `json:"category"`
	Enabled      bool           `json:"enabled"`
	Params       map[string]any `json:"params"`
	TemplateName string         `json:"templateName"`
	UpdatedAt    string         `json:"updatedAt"`
}

type StrategyMeta struct {
	Name        string     `json:"name"`
	Category    string     `json:"category"`
	DisplayName string     `json:"displayName"`
	Params      []ParamDef `json:"params"`
}

type ParamDef struct {
	Key     string  `json:"key"`
	Label   string  `json:"label"`
	Type    string  `json:"type"`
	Default float64 `json:"default"`
	Min     float64 `json:"min"`
	Max     float64 `json:"max"`
	Step    float64 `json:"step"`
}

type PipelineDefinition struct {
	ID        string         `json:"id"`
	Name      string         `json:"name"`
	Enabled   bool           `json:"enabled"`
	Nodes     []PipelineNode `json:"nodes"`
	Edges     []PipelineEdge `json:"edges"`
	CreatedAt string         `json:"createdAt"`
	UpdatedAt string         `json:"updatedAt"`
}

type PipelineNode struct {
	ID     string         `json:"id"`
	Type   string         `json:"type"`
	Name   string         `json:"name"`
	X      float64        `json:"x"`
	Y      float64        `json:"y"`
	Config map[string]any `json:"config"`
}

type PipelineEdge struct {
	ID     string `json:"id"`
	Source string `json:"source"`
	Target string `json:"target"`
}

type DataSourceConfig struct {
	SourceType string         `json:"sourceType"`
	Provider   string         `json:"provider"`
	APIKey     string         `json:"apiKey,omitempty"`
	Config     map[string]any `json:"config"`
}

type AdvisorConfig struct {
	Provider     string `json:"provider"`
	APIKey       string `json:"apiKey,omitempty"`
	Model        string `json:"model"`
	BaseURL      string `json:"baseUrl,omitempty"`
	SystemPrompt string `json:"systemPrompt"`
}
