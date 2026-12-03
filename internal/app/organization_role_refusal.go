package app

import (
	"errors"
	"net/http"
	"slices"
	"strings"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// An organization's request its person may not make is answered by who
// they are to it. A member whose role doesn't cover it — a member with no
// admin role, the owner it was handed on from — knows the organization
// already: they are told 403 with the role that does it, not that it isn't
// there, which left people and agents guessing (2026-12-02: a former owner
// asking for the audit log was told "Organization not found."). Anyone
// else, a guest of its workspaces too, is told it isn't there, as before,
// so its being there isn't given away.

// organizationRoleError is a member's refusal for a role they don't hold;
// it is a permission refusal as every other (isPermissionDenied).
type organizationRoleError struct {
	requirement organizationPermissionRequirement
}

func (err organizationRoleError) Error() string { return errorCodePermissionDenied }

func (err organizationRoleError) Unwrap() error { return permissionDenied() }

// organizationRefusalOf is the refusal of a membership whose role doesn't
// cover the requirement: by role for a member, a plain one for a guest.
func organizationRefusalOf(authorization organizationAuthorization, requirement organizationPermissionRequirement) error {
	if authorization.Role == organizationRoleGuest {
		return permissionDenied()
	}
	return organizationRoleError{requirement: requirement}
}

// organizationRoleHolders name, beside the organization's owner, who does
// what a requirement asks; "" where only the owner does.
var organizationRoleHolders = map[organizationPermissionRequirement]string{
	permissionOrganizationPeopleAdmin:       "its people admins",
	permissionOrganizationSecurityAdmin:     "its IT admins",
	permissionOrganizationIdentityAdmin:     "its IT admins",
	permissionOrganizationIntegrationsAdmin: "its IT admins",
	permissionOrganizationBillingAdmin:      "its billing admins",
	permissionOrganizationAuditLog:          "its compliance admins",
	permissionOrganizationContentSearch:     "its compliance admins",
	permissionOrganizationLegalHolds:        "its compliance admins",
	permissionOrganizationAnalytics:         "its analytics viewers",
	permissionOrganizationAdmin:             "its admins",
	permissionOrganizationOwner:             "",
}

// organizationRefusal is the status, code and words a refused organization
// request is answered with: 403 and who does it, for a member whose role
// doesn't; 404, the organization not found, for anyone else. A request any
// of several roles may make joins their refusals (errors.Join), and is told
// every role that does it (2026-12-03: a DLP policy, which its IT and its
// compliance admins read, told a member only of the compliance admins).
func organizationRefusal(err error) (int, string, string) {
	holders, named := []string{}, false
	for _, role := range organizationRoleRefusals(err) {
		holder, known := organizationRoleHolders[role.requirement]
		named = named || known
		if known && holder != "" && !slices.Contains(holders, holder) {
			holders = append(holders, holder)
		}
	}
	if !named {
		return http.StatusNotFound, errorCodeOrganizationNotFound, "Organization not found."
	}
	switch len(holders) {
	case 0:
		return http.StatusForbidden, errorCodePermissionDenied, "Only the organization's owner does this."
	case 1:
		return http.StatusForbidden, errorCodePermissionDenied, "Only the organization's owner and " + holders[0] + " do this."
	}
	last := len(holders) - 1
	return http.StatusForbidden, errorCodePermissionDenied,
		"Only the organization's owner, " + strings.Join(holders[:last], ", ") + " and " + holders[last] + " do this."
}

// organizationRoleRefusals are the role refusals an error holds, through
// wrapping and joining.
func organizationRoleRefusals(err error) []organizationRoleError {
	switch typed := err.(type) {
	case nil:
		return nil
	case organizationRoleError:
		return []organizationRoleError{typed}
	case interface{ Unwrap() []error }:
		found := []organizationRoleError{}
		for _, each := range typed.Unwrap() {
			found = append(found, organizationRoleRefusals(each)...)
		}
		return found
	}
	return organizationRoleRefusals(errors.Unwrap(err))
}

// organizationRefused answers a refused organization request (organizationRefusal).
func organizationRefused(event *core.RequestEvent, err error) error {
	status, code, message := organizationRefusal(err)
	return apiError(event, status, code, message)
}
