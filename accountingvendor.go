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
	"github.com/MercuryTechnologies/mercury-go/packages/pagination"
	"github.com/MercuryTechnologies/mercury-go/packages/param"
)

// Read the connected accounting integration, its GL codes, classes, departments,
// vendors, and customers, the Needs Review counts, and sync errors grouped by
// reason. Code a transaction, mark it reviewed, keep it out of sync, or sync
// reviewed transactions to the ERP. List the categorization rules that code future
// transactions, and create one. Turn Auto-sync on or off.
//
// AccountingVendorService contains methods and other services that help with
// interacting with the mercury API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewAccountingVendorService] method instead.
type AccountingVendorService struct {
	options []option.RequestOption
}

// NewAccountingVendorService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewAccountingVendorService(opts ...option.RequestOption) (r AccountingVendorService) {
	r = AccountingVendorService{}
	r.options = opts
	return
}

// Retrieve a paginated list of the active vendors synced from the connected ERP
// (QuickBooks, Xero, or NetSuite), ordered by name. Each vendor has an id, a name,
// and platformUrl when the sync stored a link. The id is the ERP vendor id to use
// when assigning a vendor to a transaction. These are not Mercury recipients, not
// the recipient-to-vendor mapping, and not Mercury Books counterparties. For an
// ERP customer, use listAccountingCustomers. An organization with no ERP returns
// an empty list.
func (r *AccountingVendorService) List(ctx context.Context, query AccountingVendorListParams, opts ...option.RequestOption) (res *pagination.CursorIDVendors[AccountingVendor], err error) {
	var raw *http.Response
	opts = slices.Concat(r.options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "accounting/vendors"
	cfg, err := requestconfig.NewRequestConfig(ctx, http.MethodGet, path, query, &res, opts...)
	if err != nil {
		return nil, err
	}
	err = cfg.Execute()
	if err != nil {
		return nil, err
	}
	res.SetPageConfig(cfg, raw)
	return res, nil
}

// Retrieve a paginated list of the active vendors synced from the connected ERP
// (QuickBooks, Xero, or NetSuite), ordered by name. Each vendor has an id, a name,
// and platformUrl when the sync stored a link. The id is the ERP vendor id to use
// when assigning a vendor to a transaction. These are not Mercury recipients, not
// the recipient-to-vendor mapping, and not Mercury Books counterparties. For an
// ERP customer, use listAccountingCustomers. An organization with no ERP returns
// an empty list.
func (r *AccountingVendorService) ListAutoPaging(ctx context.Context, query AccountingVendorListParams, opts ...option.RequestOption) *pagination.CursorIDVendorsAutoPager[AccountingVendor] {
	return pagination.NewCursorIDVendorsAutoPager(r.List(ctx, query, opts...))
}

type AccountingVendorListParams struct {
	// The ID of the vendor to end the page before (exclusive). When provided, results
	// will end just before this ID and work backwards. Use this for reverse pagination
	// or to retrieve previous pages. Cannot be combined with start_after.
	EndBefore param.Opt[string] `query:"end_before,omitzero" format:"uuid" json:"-"`
	// Maximum number of results to return. Allowed range: 1 to 1000. Defaults to 1000
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// The ID of the vendor to start the page after (exclusive). When provided, results
	// will begin with the vendor immediately following this ID. Use this for standard
	// forward pagination to get the next page of results. Cannot be combined with
	// end_before.
	StartAfter param.Opt[string] `query:"start_after,omitzero" format:"uuid" json:"-"`
	// The ID of the vendor to start the page at (inclusive). Cannot be combined with
	// start_after or end_before.
	StartAt param.Opt[string] `query:"start_at,omitzero" format:"uuid" json:"-"`
	// Sort order. Can be 'asc' or 'desc'. Defaults to 'asc'
	//
	// Any of "asc", "desc".
	Order AccountingVendorListParamsOrder `query:"order,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [AccountingVendorListParams]'s query parameters as
// `url.Values`.
func (r AccountingVendorListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Sort order. Can be 'asc' or 'desc'. Defaults to 'asc'
type AccountingVendorListParamsOrder string

const (
	AccountingVendorListParamsOrderAsc  AccountingVendorListParamsOrder = "asc"
	AccountingVendorListParamsOrderDesc AccountingVendorListParamsOrder = "desc"
)
