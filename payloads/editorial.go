package payloads

import "time"

type EditorialValidationRule struct {
	Code    string         `json:"code"`
	Message string         `json:"message"`
	Params  map[string]any `json:"params,omitempty"`
}

type EditorialPagination struct{ Page, PageSize, TotalCount, TotalPages int64 }
type EditorialFilters struct{ Status string }

type TagItem struct {
	ID                   int32
	CreatedAt, UpdatedAt time.Time
	Title                string
	ArticleCount         int64
}
type ArticleItem struct {
	ID                                                                         int32
	CreatedAt, UpdatedAt, FirstPublishedAt                                     time.Time
	Published                                                                  bool
	Title, Excerpt, MetaTitle, MetaDescription, Slug, ImageLink, MetaImageLink string
	ReadTime                                                                   int32
	Content                                                                    string
	Tags                                                                       *[]TagItem
}
type ProjectItem struct {
	ID                                                                                             int32
	CreatedAt, UpdatedAt                                                                           time.Time
	Published                                                                                      bool
	Title, Slug                                                                                    string
	StartedAt                                                                                      time.Time
	Status, Description, MetaTitle, MetaDescription, ImageLink, MetaImageLink, Content, ProjectUrl string
}
type NewsletterItem struct {
	ID                                      int32
	CreatedAt, UpdatedAt                    time.Time
	Title, Slug, MetaTitle, MetaDescription string
	IsPublished                             bool
	ReleasedAt                              time.Time
	ImageLink, MetaImageLink, Content       string
}

type ArticleIndexPageProps struct {
	Items      []ArticleItem       `json:"items"`
	Pagination EditorialPagination `json:"pagination"`
	Filters    EditorialFilters    `json:"filters"`
}
type ArticleShowPageProps struct {
	Item ArticleItem `json:"item"`
}
type ArticleCreatePageProps struct {
	ValidationRules map[string]any `json:"validationRules"`
	TagOptions      []TagItem      `json:"tagOptions"`
}
type ArticleEditPageProps struct {
	Item            ArticleItem    `json:"item"`
	ValidationRules map[string]any `json:"validationRules"`
	TagOptions      []TagItem      `json:"tagOptions"`
}
type ProjectIndexPageProps struct {
	Items []ProjectItem `json:"items"`
}
type ProjectShowPageProps struct {
	Item ProjectItem `json:"item"`
}
type ProjectCreatePageProps struct {
	ValidationRules map[string]any `json:"validationRules"`
}
type ProjectEditPageProps struct {
	Item            ProjectItem    `json:"item"`
	ValidationRules map[string]any `json:"validationRules"`
}
type NewsletterIndexPageProps struct {
	Items      []NewsletterItem    `json:"items"`
	Pagination EditorialPagination `json:"pagination"`
}
type NewsletterShowPageProps struct {
	Item NewsletterItem `json:"item"`
}
type NewsletterCreatePageProps struct {
	ValidationRules map[string]any `json:"validationRules"`
}
type NewsletterEditPageProps struct {
	Item            NewsletterItem `json:"item"`
	ValidationRules map[string]any `json:"validationRules"`
}
type TagIndexPageProps struct {
	Items           []TagItem           `json:"items"`
	Pagination      EditorialPagination `json:"pagination"`
	ValidationRules map[string]any      `json:"validationRules"`
}

type ArticlePayload struct {
	Published       bool     `json:"published"`
	Title           string   `json:"title"`
	Excerpt         string   `json:"excerpt"`
	MetaTitle       string   `json:"metaTitle"`
	MetaDescription string   `json:"metaDescription"`
	Slug            string   `json:"slug"`
	ReadTime        int32    `json:"readTime"`
	Content         string   `json:"content"`
	TagIDs          []int32  `json:"tagIds"`
	NewTags         []string `json:"newTags"`
	RemoveCover     bool     `json:"removeCover"`
	RemoveMetaImage bool     `json:"removeMetaImage"`
}
type ProjectPayload struct {
	Published       bool   `json:"published"`
	Title           string `json:"title"`
	Slug            string `json:"slug"`
	StartedAt       string `json:"startedAt"`
	Status          string `json:"status"`
	Description     string `json:"description"`
	MetaTitle       string `json:"metaTitle"`
	MetaDescription string `json:"metaDescription"`
	Content         string `json:"content"`
	ProjectUrl      string `json:"projectUrl"`
	RemoveCover     bool   `json:"removeCover"`
	RemoveMetaImage bool   `json:"removeMetaImage"`
}
type NewsletterPayload struct {
	Title           string `json:"title"`
	Slug            string `json:"slug"`
	MetaTitle       string `json:"metaTitle"`
	MetaDescription string `json:"metaDescription"`
	IsPublished     bool   `json:"isPublished"`
	Content         string `json:"content"`
	RemoveCover     bool   `json:"removeCover"`
	RemoveMetaImage bool   `json:"removeMetaImage"`
}
type TagPayload struct {
	Title string `json:"title"`
}
