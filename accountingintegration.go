// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package mercury

import (
	"context"
	"net/http"
	"slices"

	"github.com/MercuryTechnologies/mercury-go/internal/requestconfig"
	"github.com/MercuryTechnologies/mercury-go/option"
)

// Read the connected accounting integration, its GL codes, classes, departments,
// vendors, and customers, the Needs Review counts, and sync errors grouped by
// reason. Code a transaction, mark it reviewed, keep it out of sync, or sync
// reviewed transactions to the ERP.
//
// AccountingIntegrationService contains methods and other services that help with
// interacting with the mercury API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewAccountingIntegrationService] method instead.
type AccountingIntegrationService struct {
	options []option.RequestOption
}

// NewAccountingIntegrationService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewAccountingIntegrationService(opts ...option.RequestOption) (r AccountingIntegrationService) {
	r = AccountingIntegrationService{}
	r.options = opts
	return
}

// Read which ERP is connected before syncing. Returns the platform (QuickBooks,
// Xero, NetSuite, or none), onboarding status, connection health, whether it needs
// a reconnect or a subscription renewal, whether sync is paused, and whether auto
// sync is on and how often it runs (daily or weekly). When auto sync is on,
// reviewed rows go out on the next run and a sync call is optional. Call this for
// the connection, its health, or the auto sync setting.
func (r *AccountingIntegrationService) Get(ctx context.Context, opts ...option.RequestOption) (res *AccountingIntegrationResponse, err error) {
	opts = slices.Concat(r.options, opts)
	path := "accounting/integration"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}
