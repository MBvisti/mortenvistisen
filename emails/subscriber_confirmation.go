package emails

import "github.com/mbvlabs/andurel/pkg/postmand"

type SubscriberConfirmation struct {
	ConfirmationURL  string
	VerificationCode string
}

var _ postmand.Transformer = (*SubscriberConfirmation)(nil)

func (e SubscriberConfirmation) ToHTML() (string, error) {
	e.ConfirmationURL = safeURL(e.ConfirmationURL)
	return templates.HTML("subscriber_confirmation", e)
}

func (e SubscriberConfirmation) ToText() (string, error) {
	return templates.Text("subscriber_confirmation", e)
}
