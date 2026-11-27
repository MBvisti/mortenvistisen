// Package payloads declares the Inertia page props and request bodies the
// frontend consumes. andurel sync payloads emits every exported struct in this
// package to resources/js/types/payloads.ts.
//
// Keep fields to standard-library types, time, and the stdlib uuid package
// the scaffold imports ("uuid"):
// payloads are data, not a place for application packages.
package payloads

type LoginPayload struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginPageProps struct {
	Admin bool `json:"admin"`
}

type AuthPageProps struct {
	Auth AuthState `json:"auth"`
}

type AuthState struct {
	IsAuthenticated bool `json:"isAuthenticated"`
}

type ErrorPageProps struct {
	Message string `json:"message,omitempty"`
}

type SubscribePayload struct {
	Email string `json:"email"`
}

type SubscriberConfirmationPayload struct {
	Code string `json:"code"`
}

type RegistrationPayload struct {
	Email           string `json:"email"`
	Password        string `json:"password"`
	ConfirmPassword string `json:"confirmPassword"`
}

type ConfirmationPayload struct {
	Code string `json:"code"`
}

type PasswordResetRequestPayload struct {
	Email string `json:"email"`
}

type PasswordResetPayload struct {
	Token           string `json:"resetPasswordToken"`
	Password        string `json:"password"`
	ConfirmPassword string `json:"confirmPassword"`
}

type PasswordResetPageProps struct {
	Token string `json:"token"`
}
