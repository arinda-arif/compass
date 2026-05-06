package discussion

import (
	"strings"

	validator "github.com/goto/compass/core/validator"
)

type Filter struct {
	Type                  string `json:"type" validate:"omitempty,oneof=openended issues qanda all"`
	State                 string `json:"state" validate:"omitempty,oneof=open closed all"`
	Assets                []string
	Owner                 string
	Assignees             []string
	Labels                []string
	SortBy                string `json:"sort" validate:"omitempty,oneof=created_at updated_at"`
	SortDirection         string `json:"direction" validate:"omitempty,oneof=asc desc"`
	Size                  int    `json:"size" validate:"omitempty,gte=0"`
	Offset                int    `json:"offset" validate:"omitempty,gte=0"`
	DisjointAssigneeOwner bool
}

// Validate will check whether fields in the filter fulfills the constraint
func (f *Filter) Validate() error {
	return validator.ValidateStruct(f)
}

// AssignDefault will populate default value to filter
func (f *Filter) AssignDefault() {
	defaults := map[*string]string{
		&f.Type:          "all",
		&f.State:         StateOpen.String(),
		&f.SortBy:        "created_at",
		&f.SortDirection: "desc",
	}
	for field, val := range defaults {
		if len(strings.TrimSpace(*field)) == 0 {
			*field = val
		}
	}
}
