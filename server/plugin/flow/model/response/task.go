package response

import (
	"time"

	"github.com/google/uuid"
	"github.com/kumo-group/kmadmin/plugin/flow/model"
	"gorm.io/datatypes"
)

type TaskListItem struct {
	Task           model.FlowTask          `json:"task"`
	Work           model.TransitionExample `json:"work"`
	FlowName       string                  `json:"flowName"`
	NodeTitle      string                  `json:"nodeTitle"`
	AllowedActions []AllowedAction         `json:"allowedActions"`
}

type TaskCounts struct {
	Todo     int64 `json:"todo"`
	Done     int64 `json:"done"`
	CCUnread int64 `json:"ccUnread"`
	Started  int64 `json:"started"`
}

type TaskCompleteResult struct {
	Task       model.FlowTask              `json:"task"`
	Step       model.TransitionExampleStep `json:"step"`
	Work       model.TransitionExample     `json:"work"`
	Advanced   bool                        `json:"advanced"`
	Duplicated bool                        `json:"duplicated"`
}

type UrgeResult struct {
	Work      model.TransitionExample `json:"work"`
	TaskCount int                     `json:"taskCount"`
}

type AllowedAction struct {
	Action string `json:"action"`
	TaskID uint   `json:"taskID,omitempty"`
}

type WorkDetail struct {
	Work           model.TransitionExample       `json:"work"`
	Flow           model.Flow                    `json:"flow"`
	Graph          model.Graph                   `json:"graph"`
	Steps          []model.TransitionExampleStep `json:"steps"`
	Tasks          []model.FlowTask              `json:"tasks"`
	RuntimeForms   map[uint]RuntimeForm          `json:"runtimeForms"`
	AllowedActions []AllowedAction               `json:"allowedActions"`
}

type TimelineItem struct {
	ID         string    `json:"id"`
	Kind       string    `json:"kind"`
	Action     string    `json:"action"`
	Title      string    `json:"title"`
	Comment    string    `json:"comment"`
	OperatorID uint      `json:"operatorID"`
	TaskID     uint      `json:"taskID,omitempty"`
	StepID     uint      `json:"stepID,omitempty"`
	CreatedAt  time.Time `json:"createdAt"`
}

type StartableFlow struct {
	UUID                  uuid.UUID           `json:"uuid"`
	Name                  string              `json:"name"`
	Code                  string              `json:"code"`
	Category              string              `json:"category"`
	Description           string              `json:"description"`
	VersionID             uint                `json:"versionID"`
	VersionNumber         uint                `json:"versionNumber"`
	PublishedAt           *time.Time          `json:"publishedAt"`
	DefaultTimeoutMinutes int                 `json:"defaultTimeoutMinutes"`
	StartForm             RuntimeForm         `json:"startForm"`
	OperatorNodes         []StartOperatorNode `json:"operatorNodes"`
}

type StartOperatorNode struct {
	NodeID   string `json:"nodeID"`
	Title    string `json:"title"`
	Required bool   `json:"required"`
}

type FlowOption struct {
	UUID     uuid.UUID `json:"uuid"`
	Name     string    `json:"name"`
	Code     string    `json:"code"`
	Category string    `json:"category"`
}

type RuntimeForm struct {
	Source      string         `json:"source"`
	FormID      uint           `json:"formID,omitempty"`
	VersionID   uint           `json:"versionID,omitempty"`
	Version     uint           `json:"version,omitempty"`
	Name        string         `json:"name,omitempty"`
	Description string         `json:"description,omitempty"`
	Schema      datatypes.JSON `json:"schema" swaggertype:"object"`
	Options     datatypes.JSON `json:"options" swaggertype:"object"`
}

type WorkListItem struct {
	Work           model.TransitionExample `json:"work"`
	FlowName       string                  `json:"flowName"`
	AllowedActions []AllowedAction         `json:"allowedActions"`
}

type VersionListItem struct {
	Version   model.FlowVersion `json:"version"`
	WorkCount int64             `json:"workCount"`
}
