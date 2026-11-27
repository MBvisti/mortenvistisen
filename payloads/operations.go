package payloads

import (
	"encoding/json"
	"time"
)

type OperationsPagination struct {
	Page, PageSize, TotalCount, TotalPages int64
}

type OperationsValidationRule struct {
	Code    string         `json:"code"`
	Message string         `json:"message"`
	Params  map[string]any `json:"params,omitempty"`
}
type OperationsSubscriberValidationRules struct {
	Email        []OperationsValidationRule `json:"email"`
	SubscribedAt []OperationsValidationRule `json:"subscribedAt"`
	Referer      []OperationsValidationRule `json:"referer"`
}

type AdminDashboardStats struct{ Subscribers, Articles, Newsletters int64 }
type AdminDashboardSubscriber struct {
	ID         int32
	UpdatedAt  time.Time
	Email      string
	IsVerified bool
}
type AdminDashboardArticle struct {
	ID        int32
	UpdatedAt time.Time
	Published bool
	Title     string
}
type AdminDashboardNewsletter struct {
	ID          int32
	UpdatedAt   time.Time
	Title       string
	IsPublished bool
}
type AdminDashboardPageProps struct {
	Stats       AdminDashboardStats        `json:"stats"`
	Subscribers []AdminDashboardSubscriber `json:"subscribers"`
	Articles    []AdminDashboardArticle    `json:"articles"`
	Newsletters []AdminDashboardNewsletter `json:"newsletters"`
}

type AdminSubscriber struct {
	ID                   int32
	CreatedAt, UpdatedAt time.Time
	Email                string
	SubscribedAt         time.Time
	Referer              string
	IsVerified           bool
}
type AdminSubscriberIndexPageProps struct {
	Items      []AdminSubscriber    `json:"items"`
	Pagination OperationsPagination `json:"pagination"`
}
type AdminSubscriberShowPageProps struct {
	Item AdminSubscriber `json:"item"`
}
type AdminSubscriberCreatePageProps struct {
	ValidationRules OperationsSubscriberValidationRules `json:"validationRules"`
}
type AdminSubscriberEditPageProps struct {
	Item            AdminSubscriber                     `json:"item"`
	ValidationRules OperationsSubscriberValidationRules `json:"validationRules"`
}
type AdminSubscriberPayload struct {
	Email        string `json:"email"`
	SubscribedAt string `json:"subscribedAt"`
	Referer      string `json:"referer"`
	IsVerified   bool   `json:"isVerified"`
}
type AdminSubscriberBulkDestroyPayload struct {
	IDs []int32 `json:"subscriberIds"`
}

type AdminJobSummary struct {
	ID                   int64
	State                string
	Attempt, MaxAttempts int16
	AttemptedAt          *time.Time
	CreatedAt            time.Time
	FinalizedAt          *time.Time
	ScheduledAt          time.Time
	Priority             int16
	Kind, Queue          string
}
type AdminJobAttemptError struct {
	At      time.Time `json:"at"`
	Attempt int       `json:"attempt"`
	Error   string    `json:"error"`
	Trace   string    `json:"trace"`
}
type AdminJob struct {
	ID                                       int64
	State                                    string
	Attempt, MaxAttempts                     int
	AttemptedAt                              *time.Time
	AttemptedBy                              []string
	CreatedAt                                time.Time
	FinalizedAt                              *time.Time
	ScheduledAt                              time.Time
	Priority                                 int
	Args                                     json.RawMessage
	Errors                                   []AdminJobAttemptError
	Kind                                     string
	Metadata                                 json.RawMessage
	Queue                                    string
	Tags                                     []string
	UniqueKey                                string
	UniqueStates                             []string
	CanRun, CanRestart, CanCancel, CanDelete bool
}
type AdminJobFilters struct{ State, Search string }
type AdminJobStats struct {
	Total   int64
	ByState map[string]any
}
type AdminJobIndexPageProps struct {
	Items      []AdminJobSummary    `json:"items"`
	Pagination OperationsPagination `json:"pagination"`
	Filters    AdminJobFilters      `json:"filters"`
	Stats      AdminJobStats        `json:"stats"`
}
type AdminJobShowPageProps struct {
	Item AdminJob `json:"item"`
}
