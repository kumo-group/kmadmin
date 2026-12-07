package response

import (
	"time"

	"github.com/kumo-group/kmadmin/plugin/customform/model"
)

type DefinitionSummary struct {
	ID                   uint       `json:"ID"`
	CreatedAt            time.Time  `json:"CreatedAt"`
	UpdatedAt            time.Time  `json:"UpdatedAt"`
	Name                 string     `json:"name"`
	Code                 string     `json:"code"`
	Description          string     `json:"description"`
	Status               string     `json:"status"`
	Revision             uint       `json:"revision"`
	PublishedRevision    uint       `json:"publishedRevision"`
	CurrentVersionID     uint       `json:"currentVersionID"`
	CurrentVersionNumber uint       `json:"currentVersionNumber"`
	PublishedAt          *time.Time `json:"publishedAt"`
}

type RuntimeForm struct {
	ID          uint          `json:"ID"`
	Name        string        `json:"name"`
	Code        string        `json:"code"`
	Description string        `json:"description"`
	Version     model.Version `json:"version"`
}
