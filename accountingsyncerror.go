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
// reviewed transactions to the ERP. List the categorization rules that code future
// transactions, and create one. Turn Auto-sync on or off.
//
// AccountingSyncErrorService contains methods and other services that help with
// interacting with the mercury API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewAccountingSyncErrorService] method instead.
type AccountingSyncErrorService struct {
	options []option.RequestOption
}

// NewAccountingSyncErrorService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewAccountingSyncErrorService(opts ...option.RequestOption) (r AccountingSyncErrorService) {
	r = AccountingSyncErrorService{}
	r.options = opts
	return
}

// Return how many transactions failed to sync, grouped by the reason shown on the
// transaction. Each group has that message, where the failure came from (platform,
// rutter, mercury, or unknown), and the count. The message is the one GET
// /transaction already returns for that transaction. A platform failure shows the
// platform's own text. Any other failure shows that text only when it is marked
// safe to display, and otherwise the generic sentence. atCap is true when those
// groups cover the newest 1,000 errored transactions, the same cap as the Needs
// Review counts, so the counts are not the full set. Call this to explain a sync
// failure without listing every errored transaction. Pass accountingStatus=errored
// to GET /transactions when the rows are needed. An organization with no sync
// failures returns an empty groups list.
func (r *AccountingSyncErrorService) Get(ctx context.Context, opts ...option.RequestOption) (res *AccountingSyncErrorsResponse, err error) {
	opts = slices.Concat(r.options, opts)
	path := "accounting/sync-errors"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}
