package fofa

import "mdnsmap/internal/model"

type APIResponse struct {
	Error   bool    `json:"error"`
	ErrMsg  string  `json:"errmsg"`
	Results [][]any `json:"results"`
	Size    int     `json:"size"`
}

type SampleFile struct {
	Results []model.FOFAResult `json:"results"`
}
