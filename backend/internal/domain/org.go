package domain

import "time"

type Organization struct {
	ID               string
	Name             string // display name as user typed it
	NameLower        string // lowercased, used for uniqueness checks
	StripeCustomerID string
	Plan             string // "trial", "pro", etc.
	SeatsLimit       int
	AnalysesPerMonth int
	CreatedAt        time.Time
}

type OrgMember struct {
	OrgID     string
	UserID    string
	Email     string
	Role      string // "admin", "member"
	CreatedAt time.Time
}

// OrgInvite holds a pending invitation for an email address to join an org.
// When the invited user first logs in, OrgMiddleware finds this record and
// places them into the org automatically.
type OrgInvite struct {
	ID        string
	OrgID     string
	Email     string // stored lowercase
	CreatedBy string // user_id of the admin who sent it
	CreatedAt time.Time
}
