package api

type Filter struct {
	FilterType string      `json:"filterType"`
	ColumnName string      `json:"columnName"`
	Comparator string      `json:"comparator"`
	Ftv        interface{} `json:"ftv"`
	Relation   string      `json:"relation"`
	Filts      []Filter    `json:"filts"`
}

type AnalysisFilter struct {
	Relation string   `json:"relation"`
	Filts    []Filter `json:"filts"`
}
