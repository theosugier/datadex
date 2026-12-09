package models

import "html/template"

type Breach struct {
	Name        string        `json:"Name"`
	Title       string        `json:"Title"`
	Domain      string        `json:"Domain"`
	BreachDate  string        `json:"BreachDate"`
	DataClasses []string      `json:"DataClasses"`
	IsVerified  bool          `json:"IsVerified"`
	PwnCount    int           `json:"PwnCount"`
	Description template.HTML `json:"Description"`
	LogoPath    string        `json:"LogoPath"`
}
