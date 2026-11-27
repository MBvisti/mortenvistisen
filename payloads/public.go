package payloads

import "time"

type PublicPost struct {
	Slug             string     `json:"slug"`
	Title            string     `json:"title"`
	Excerpt          *string    `json:"excerpt"`
	FirstPublishedAt *time.Time `json:"firstPublishedAt"`
	UpdatedAt        time.Time  `json:"updatedAt"`
	ReadTime         *int32     `json:"readTime"`
	ImageLink        *string    `json:"imageLink"`
	MetaTitle        *string    `json:"metaTitle"`
	MetaDescription  *string    `json:"metaDescription"`
	MetaImageLink    *string    `json:"metaImageLink"`
}

type PublicProject struct {
	Slug            string     `json:"slug"`
	Title           string     `json:"title"`
	Description     string     `json:"description"`
	StartedAt       *time.Time `json:"startedAt"`
	UpdatedAt       time.Time  `json:"updatedAt"`
	Status          string     `json:"status"`
	ImageLink       *string    `json:"imageLink"`
	ProjectURL      *string    `json:"projectUrl"`
	MetaTitle       string     `json:"metaTitle"`
	MetaDescription string     `json:"metaDescription"`
	MetaImageLink   *string    `json:"metaImageLink"`
}

type PublicNewsletter struct {
	Slug            string     `json:"slug"`
	Title           string     `json:"title"`
	ReleasedAt      *time.Time `json:"releasedAt"`
	UpdatedAt       time.Time  `json:"updatedAt"`
	MetaDescription string     `json:"metaDescription"`
	ImageLink       *string    `json:"imageLink"`
	MetaTitle       string     `json:"metaTitle"`
	MetaImageLink   *string    `json:"metaImageLink"`
}

type PublicHeading struct {
	Text string `json:"text"`
	ID   string `json:"id"`
}

type PublicTag struct {
	Title string `json:"title"`
}

type PublicHomeProps struct {
	Articles    []PublicPost       `json:"articles"`
	Projects    []PublicProject    `json:"projects"`
	Newsletters []PublicNewsletter `json:"newsletters"`
}

type PublicPostsProps struct {
	Items       []PublicPost `json:"items"`
	CurrentPage int64        `json:"currentPage"`
	TotalPages  int64        `json:"totalPages"`
}

type PublicProjectsProps struct {
	Items       []PublicProject `json:"items"`
	CurrentPage int64           `json:"currentPage"`
	TotalPages  int64           `json:"totalPages"`
}

type PublicNewslettersProps struct {
	Items       []PublicNewsletter `json:"items"`
	CurrentPage int64              `json:"currentPage"`
	TotalPages  int64              `json:"totalPages"`
}

type PublicPostProps struct {
	Item        PublicPost      `json:"item"`
	Content     string          `json:"content"`
	Headings    []PublicHeading `json:"headings"`
	Related     []PublicPost    `json:"related"`
	Tags        []PublicTag     `json:"tags"`
	ArchivePage int64           `json:"archivePage"`
}

type PublicProjectProps struct {
	Item     PublicProject   `json:"item"`
	Content  string          `json:"content"`
	Headings []PublicHeading `json:"headings"`
	Related  []PublicProject `json:"related"`
}

type PublicNewsletterProps struct {
	Item     PublicNewsletter   `json:"item"`
	Content  string             `json:"content"`
	Headings []PublicHeading    `json:"headings"`
	Related  []PublicNewsletter `json:"related"`
}
