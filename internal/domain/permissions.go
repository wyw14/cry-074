package domain

type Role string

const (
	RoleOperator Role = "operator"
	RoleDesigner Role = "designer"
	RoleReviewer Role = "reviewer"
	RoleAdmin    Role = "admin"
)

type Actor struct {
	ID          string `json:"id"`
	DisplayName string `json:"display_name"`
	Role        Role   `json:"role"`
}

type capability uint8

const (
	capabilityEdit capability = iota + 1
	capabilityReview
	capabilityAdminister
)

var capabilitiesByRole = map[Role]map[capability]struct{}{
	RoleOperator: {capabilityEdit: {}},
	RoleDesigner: {capabilityEdit: {}},
	RoleReviewer: {capabilityReview: {}},
	RoleAdmin: {
		capabilityEdit: {}, capabilityReview: {}, capabilityAdminister: {},
	},
}

func (role Role) Valid() bool {
	_, exists := capabilitiesByRole[role]
	return exists
}

func (actor Actor) allows(wanted capability) bool {
	grants := capabilitiesByRole[actor.Role]
	_, allowed := grants[wanted]
	return allowed
}

func (actor Actor) CanEdit() bool {
	return actor.allows(capabilityEdit)
}

func (actor Actor) CanReview() bool {
	return actor.allows(capabilityReview)
}

func (actor Actor) CanAdminister() bool {
	return actor.allows(capabilityAdminister)
}
