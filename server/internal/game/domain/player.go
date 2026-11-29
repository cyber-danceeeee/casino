package domain

type PlayerContact struct {
	Email string
	Phone string
}

// Implemented only by suppliers that require contact information for real play.
type PlayerContactRequirement interface{ RequiresPlayerContact() bool }

type CreatePlayerRequest struct {
	PlayerContact
	ProviderCode           string
	UserID                 string
	ExternalPlayerID       string
	ProviderPlayerPassword string
	Currency               string
}

type ProviderPlayer struct {
	ProviderCode     string
	UserID           string
	ProviderPlayerID string
	Currency         string
}
