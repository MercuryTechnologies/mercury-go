// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package mercury

import (
	"context"
	"net/http"
	"net/url"
	"slices"

	"github.com/MercuryTechnologies/mercury-go/internal/apiquery"
	"github.com/MercuryTechnologies/mercury-go/internal/requestconfig"
	"github.com/MercuryTechnologies/mercury-go/option"
	"github.com/MercuryTechnologies/mercury-go/packages/param"
)

// Read the connected accounting integration, its GL codes, classes, departments,
// vendors, and customers, the Needs Review counts, and sync errors grouped by
// reason. Code a transaction, mark it reviewed, keep it out of sync, or sync
// reviewed transactions to the ERP. List the categorization rules that code future
// transactions, and create one. Turn Auto-sync on or off.
//
// AccountingNeedsReviewService contains methods and other services that help with
// interacting with the mercury API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewAccountingNeedsReviewService] method instead.
type AccountingNeedsReviewService struct {
	options []option.RequestOption
}

// NewAccountingNeedsReviewService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewAccountingNeedsReviewService(opts ...option.RequestOption) (r AccountingNeedsReviewService) {
	r = AccountingNeedsReviewService{}
	r.options = opts
	return
}

// Return how many transactions are in each Needs Review group on the Accounting
// page, with the same groups and the same 1,000-row cap as that page.
// readyToApprove is coded by the similarity checker or set by hand, and is
// blocker-free. needsReview is blocker-free but coded by a user rule or AI, or is
// not eligible to mark ready. missingCoding is missing a GL code or a required
// vendor or customer. missingReceiptOrNote is fully coded, but a spend policy
// still requires a receipt or note. unmappedAccountTransactions counts Needs
// Review rows on a Mercury account with no GL account mapping. Mapping the account
// fixes those rows, not coding each one. atCap is true when the four groups hit
// the cap. Optional start and end filter on posted time, which is created time
// until a transaction posts. GET /transactions filters start and end on created
// time, so a reviewGroup list with dates can differ from these counts. Pass one
// group to GET /transactions as reviewGroup to list its rows. Call this for the
// queue counts, not for the rows. Returns zeros when the organization uses Mercury
// Books.
func (r *AccountingNeedsReviewService) Get(ctx context.Context, query AccountingNeedsReviewGetParams, opts ...option.RequestOption) (res *AccountingNeedsReviewResponse, err error) {
	opts = slices.Concat(r.options, opts)
	path := "accounting/needs-review"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

type AccountingNeedsReviewGetParams struct {
	// YYYY-MM-DD. Filters on posted time, which is created time until a transaction
	// posts. Must be on or after start when both are set. GET /transactions filters
	// end on created time, so the same date can return a different set there.
	End param.Opt[string] `query:"end,omitzero" json:"-"`
	// YYYY-MM-DD. Filters on posted time, which is created time until a transaction
	// posts. GET /transactions filters start on created time, so the same date can
	// return a different set there.
	Start param.Opt[string] `query:"start,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [AccountingNeedsReviewGetParams]'s query parameters as
// `url.Values`.
func (r AccountingNeedsReviewGetParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
