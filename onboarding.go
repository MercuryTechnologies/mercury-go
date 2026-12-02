// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package mercury

import (
	"github.com/MercuryTechnologies/mercury-go/option"
)

// OnboardingService contains methods and other services that help with interacting
// with the mercury API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewOnboardingService] method instead.
type OnboardingService struct {
	options []option.RequestOption
}

// NewOnboardingService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewOnboardingService(opts ...option.RequestOption) (r OnboardingService) {
	r = OnboardingService{}
	r.options = opts
	return
}
