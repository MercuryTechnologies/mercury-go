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
// AccountingDepartmentService contains methods and other services that help with
// interacting with the mercury API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewAccountingDepartmentService] method instead.
type AccountingDepartmentService struct {
	options []option.RequestOption
}

// NewAccountingDepartmentService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewAccountingDepartmentService(opts ...option.RequestOption) (r AccountingDepartmentService) {
	r = AccountingDepartmentService{}
	r.options = opts
	return
}

// Retrieve a paginated list of the active departments synced from the
// organization's connected accounting integration, ordered by name. QuickBooks
// calls this a location. NetSuite calls it a department. Each row has an id, a
// name, and platformUrl when the sync stored a link. Call this to look up that ERP
// department by name. Do not use it for Mercury teams, for NetSuite locations, for
// ERP classes, or for GL codes. The list is empty when none have synced.
func (r *AccountingDepartmentService) List(ctx context.Context, query AccountingDepartmentListParams, opts ...option.RequestOption) (res *pagination.CursorIDDepartments[AccountingDepartment], err error) {
	var raw *http.Response
	opts = slices.Concat(r.options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "accounting/departments"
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

// Retrieve a paginated list of the active departments synced from the
// organization's connected accounting integration, ordered by name. QuickBooks
// calls this a location. NetSuite calls it a department. Each row has an id, a
// name, and platformUrl when the sync stored a link. Call this to look up that ERP
// department by name. Do not use it for Mercury teams, for NetSuite locations, for
// ERP classes, or for GL codes. The list is empty when none have synced.
func (r *AccountingDepartmentService) ListAutoPaging(ctx context.Context, query AccountingDepartmentListParams, opts ...option.RequestOption) *pagination.CursorIDDepartmentsAutoPager[AccountingDepartment] {
	return pagination.NewCursorIDDepartmentsAutoPager(r.List(ctx, query, opts...))
}

type AccountingDepartmentListParams struct {
	// The ID of the department to end the page before (exclusive). When provided,
	// results will end just before this ID and work backwards. Use this for reverse
	// pagination or to retrieve previous pages. Cannot be combined with start_after.
	EndBefore param.Opt[string] `query:"end_before,omitzero" format:"uuid" json:"-"`
	// Maximum number of results to return. Allowed range: 1 to 1000. Defaults to 1000
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// The ID of the department to start the page after (exclusive). When provided,
	// results will begin with the department immediately following this ID. Use this
	// for standard forward pagination to get the next page of results. Cannot be
	// combined with end_before.
	StartAfter param.Opt[string] `query:"start_after,omitzero" format:"uuid" json:"-"`
	// The ID of the department to start the page at (inclusive). Cannot be combined
	// with start_after or end_before.
	StartAt param.Opt[string] `query:"start_at,omitzero" format:"uuid" json:"-"`
	// Sort order. Can be 'asc' or 'desc'. Defaults to 'asc'
	//
	// Any of "asc", "desc".
	Order AccountingDepartmentListParamsOrder `query:"order,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [AccountingDepartmentListParams]'s query parameters as
// `url.Values`.
func (r AccountingDepartmentListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Sort order. Can be 'asc' or 'desc'. Defaults to 'asc'
type AccountingDepartmentListParamsOrder string

const (
	AccountingDepartmentListParamsOrderAsc  AccountingDepartmentListParamsOrder = "asc"
	AccountingDepartmentListParamsOrderDesc AccountingDepartmentListParamsOrder = "desc"
)
