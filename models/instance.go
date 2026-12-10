package models

type Instance struct {
	Version  string   `json:"version"`
	Protocol string   `json:"protocol"`
	Domain   string   `json:"domain"`
	Name     string   `json:"name"`
	PubKey   string   `json:"pubkey"`
	Entities []string `json:"entities"`
	Blocked  []string `json:"blocked"`
}
