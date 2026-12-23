// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package mercury

import (
	"context"
	"fmt"
	"net/http"
	"slices"

	"github.com/MercuryTechnologies/mercury-go/internal/apijson"
	"github.com/MercuryTechnologies/mercury-go/internal/requestconfig"
	"github.com/MercuryTechnologies/mercury-go/option"
	"github.com/MercuryTechnologies/mercury-go/packages/param"
	"github.com/MercuryTechnologies/mercury-go/packages/respjson"
)

// Manage Spend Management card and limit increase requests
//
// SpendRequestSettingService contains methods and other services that help with
// interacting with the mercury API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewSpendRequestSettingService] method instead.
type SpendRequestSettingService struct {
	options []option.RequestOption
}

// NewSpendRequestSettingService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewSpendRequestSettingService(opts ...option.RequestOption) (r SpendRequestSettingService) {
	r = SpendRequestSettingService{}
	r.options = opts
	return
}

// Turn Spend Requests on or off for the organization. Turning them off cancels
// every pending Spend Request, so send the `confirmationVersion` from the latest
// `GET /spend/spend-requests/settings`; it is required when `enabled` is false.
// Only an active Administrator of the organization can change the setting. The
// token needs the `spend_requests:manage` scope or Read and Write access. Missing
// or stale confirmation versions and blocked approvals change nothing, so a
// corrected retry may reuse its `Idempotency-Key`. After a server error or
// timeout, check the original request’s outcome before retrying because the change
// may have committed.
func (r *SpendRequestSettingService) Update(ctx context.Context, params SpendRequestSettingUpdateParams, opts ...option.RequestOption) (res *SpendRequestSettingsUpdateResponse, err error) {
	if !param.IsOmitted(params.IdempotencyKey) {
		opts = append(opts, option.WithHeader("Idempotency-Key", fmt.Sprintf("%v", params.IdempotencyKey.Value)))
	}
	opts = slices.Concat(r.options, opts)
	path := "spend/spend-requests/settings"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Read whether the organization accepts Spend Requests, how many are pending, and
// the `confirmationVersion` to send when turning them off. Only an active
// Administrator of the organization can read the setting. The token needs the
// `spend_requests:read` scope or Read access.
func (r *SpendRequestSettingService) Get(ctx context.Context, opts ...option.RequestOption) (res *SpendRequestSettings, err error) {
	opts = slices.Concat(r.options, opts)
	path := "spend/spend-requests/settings"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// The organization's Spend Requests setting.
type SpendRequestSettings struct {
	// Send this back when turning the setting off. It changes whenever the setting or
	// the pending Spend Requests change.
	ConfirmationVersion string `json:"confirmationVersion" api:"required"`
	// Whether members can submit new Spend Requests.
	Enabled bool `json:"enabled" api:"required"`
	// How many pending Spend Requests turning the setting off would cancel.
	PendingCount int64 `json:"pendingCount" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ConfirmationVersion respjson.Field
		Enabled             respjson.Field
		PendingCount        respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SpendRequestSettings) RawJSON() string { return r.JSON.raw }
func (r *SpendRequestSettings) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SpendRequestSettingsUpdateResponse struct {
	// How many pending Spend Requests this update cancelled. Zero when the setting
	// already had the requested value.
	CancelledCount int64 `json:"cancelledCount" api:"required"`
	Enabled        bool  `json:"enabled" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CancelledCount respjson.Field
		Enabled        respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SpendRequestSettingsUpdateResponse) RawJSON() string { return r.JSON.raw }
func (r *SpendRequestSettingsUpdateResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SpendRequestSettingUpdateParams struct {
	// Whether members can submit new Spend Requests. Turning this off cancels every
	// pending Spend Request.
	Enabled bool `json:"enabled" api:"required"`
	// Required when turning the setting off: the @confirmationVersion@ from reading
	// the settings.
	ConfirmationVersion param.Opt[string] `json:"confirmationVersion,omitzero"`
	IdempotencyKey      param.Opt[string] `header:"Idempotency-Key,omitzero" json:"-"`
	paramObj
}

func (r SpendRequestSettingUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow SpendRequestSettingUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SpendRequestSettingUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
