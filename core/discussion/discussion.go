package discussion

//go:generate mockery --name=Repository -r --case underscore --with-expecter --structname DiscussionRepository --filename discussion_repository.go --output=./mocks

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/goto/compass/core/user"
)

const MAX_ARRAY_FIELD_NUM = 10

// isBlank returns true if the string is empty or whitespace-only.
func isBlank(s string) bool {
	return len(strings.TrimSpace(s)) == 0
}

type Repository interface {
	GetAll(ctx context.Context, filter Filter) ([]Discussion, error)
	Create(ctx context.Context, discussion *Discussion) (string, error)
	Get(ctx context.Context, did string) (Discussion, error)
	Patch(ctx context.Context, discussion *Discussion) error
	GetAllComments(ctx context.Context, discussionID string, filter Filter) ([]Comment, error)
	CreateComment(ctx context.Context, cmt *Comment) (string, error)
	GetComment(ctx context.Context, commentID, discussionID string) (Comment, error)
	UpdateComment(ctx context.Context, cmt *Comment) error
	DeleteComment(ctx context.Context, commentID, discussionID string) error
}

type Discussion struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	Type      Type      `json:"type"`
	State     State     `json:"state"`
	Labels    []string  `json:"labels"`
	Assets    []string  `json:"assets"`
	Assignees []string  `json:"assignees"`
	Owner     user.User `json:"owner"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// IsEmpty returns true if all fields inside discussion are considered empty
func (d Discussion) IsEmpty() bool {
	if !isBlank(d.Title) {
		return false
	}
	if !isBlank(d.Body) {
		return false
	}
	if !isBlank(d.Type.String()) {
		return false
	}
	if !isBlank(d.State.String()) {
		return false
	}
	if d.Labels != nil {
		return false
	}
	if d.Assets != nil {
		return false
	}
	if d.Assignees != nil {
		return false
	}
	return true
}

// Validate checks emptyness required fields and constraint in discussion and return error if the required is empty
func (d Discussion) Validate() error {
	if isBlank(d.Title) {
		return fmt.Errorf("title cannot be empty")
	}

	if isBlank(d.Body) {
		return fmt.Errorf("body cannot be empty")
	}

	if isBlank(d.Type.String()) {
		return fmt.Errorf("type must be specified")
	}

	return d.ValidateConstraint()
}

// ValidateConstraint checks whether non empty/nil fields fulfill the contract
func (d Discussion) ValidateConstraint() error {
	if !isBlank(d.Type.String()) && !IsTypeStringValid(d.Type.String()) {
		return ErrInvalidType
	}

	if !isBlank(d.State.String()) && !IsStateStringValid(d.State.String()) {
		return ErrInvalidState
	}

	for _, field := range []struct {
		name  string
		slice []string
	}{
		{"assignees", d.Assignees},
		{"assets", d.Assets},
		{"labels", d.Labels},
	} {
		if field.slice != nil && len(field.slice) > MAX_ARRAY_FIELD_NUM {
			return fmt.Errorf("%s cannot be more than %d", field.name, MAX_ARRAY_FIELD_NUM)
		}
	}

	return nil
}
