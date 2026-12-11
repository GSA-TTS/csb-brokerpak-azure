// Package tenancycontract validates a draft request; it never invokes Azure.
package tenancycontract

import (
	"errors"
	"regexp"
)

var ErrLiveDisabled = errors.New("tenancy live provisioning is not implemented")

type Request struct {
	InstanceID        string
	Name              string
	Owner             string
	ApprovalReference string
	AcceptsIncomplete bool
}

// Scope supports only the documented EA enrollment-account shape.
// Other billing agreement contracts must be separately implemented and reviewed.
type Scope struct {
	Agreement       string
	BillingScope    string
	ManagementGroup string
}

func (r Request) Validate() error {
	if !regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`).MatchString(r.InstanceID) {
		return errors.New("instance ID must be a canonical UUID")
	}
	if !regexp.MustCompile(`^[a-z][a-z0-9-]{1,38}[a-z0-9]$`).MatchString(r.Name) {
		return errors.New("alias request name must be lowercase DNS-safe with 3-40 characters")
	}
	if r.Owner == "" || r.ApprovalReference == "" {
		return errors.New("owner and approval reference are required")
	}
	if !r.AcceptsIncomplete {
		return errors.New("asynchronous tenancy creation requires accepts_incomplete")
	}
	return nil
}

func (s Scope) Validate() error {
	if s.Agreement != "EnterpriseAgreement" ||
		!regexp.MustCompile(`^/providers/Microsoft.Billing/billingAccounts/[0-9]+/enrollmentAccounts/[0-9]+$`).MatchString(s.BillingScope) {
		return errors.New("this draft requires an approved EA enrollment-account scope")
	}
	if !regexp.MustCompile(`^/providers/Microsoft.Management/managementGroups/[A-Za-z0-9_-]{1,90}$`).MatchString(s.ManagementGroup) {
		return errors.New("approved management group scope is required")
	}
	return nil
}

func Provision(r Request, s Scope) error {
	if err := r.Validate(); err != nil {
		return err
	}
	if err := s.Validate(); err != nil {
		return err
	}
	return ErrLiveDisabled
}
