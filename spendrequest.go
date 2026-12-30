// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package mercury

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"time"

	"github.com/MercuryTechnologies/mercury-go/internal/apijson"
	"github.com/MercuryTechnologies/mercury-go/internal/apiquery"
	"github.com/MercuryTechnologies/mercury-go/internal/requestconfig"
	"github.com/MercuryTechnologies/mercury-go/option"
	"github.com/MercuryTechnologies/mercury-go/packages/pagination"
	"github.com/MercuryTechnologies/mercury-go/packages/param"
	"github.com/MercuryTechnologies/mercury-go/packages/respjson"
)

// Manage Spend Management card and limit increase requests
//
// SpendRequestService contains methods and other services that help with
// interacting with the mercury API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewSpendRequestService] method instead.
type SpendRequestService struct {
	options []option.RequestOption
	// Manage Spend Management card and limit increase requests
	Settings SpendRequestSettingService
}

// NewSpendRequestService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewSpendRequestService(opts ...option.RequestOption) (r SpendRequestService) {
	r = SpendRequestService{}
	r.options = opts
	r.Settings = NewSpendRequestSettingService(opts...)
	return
}

// Submit a new spend request as the token's user: either a new card request
// (`type: "card"`) or a limit increase request on an existing open card owned by
// the requester (`type: "limit"`). For limit requests, `amount` is the requested
// new total spending limit on `cardLimit`-funded cards, or the requested
// additional budget allocation increase on `budgets`-funded cards. Returns the new
// spend request id.
func (r *SpendRequestService) New(ctx context.Context, params SpendRequestNewParams, opts ...option.RequestOption) (res *SpendRequestIDResponse, err error) {
	if !param.IsOmitted(params.IdempotencyKey) {
		opts = append(opts, option.WithHeader("Idempotency-Key", fmt.Sprintf("%v", params.IdempotencyKey.Value)))
	}
	opts = slices.Concat(r.options, opts)
	path := "spend/spend-requests"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Update the mutable fields of a pending spend request. Only pending requests can
// be edited. Omitting `duration` keeps the stored duration. For card requests,
// resend `amount` to keep the requested spending limit; omitting `amount` or
// sending `null` clears the stored limit. For limit requests, `amount` is required
// and is the requested new total spending limit on `cardLimit`-funded cards or the
// requested additional budget allocation increase on `budgets`-funded cards. When
// `extendsTemporaryLimit` is true, the request asks only for more time on the
// card's temporary limit: only `memo` and `expirationDate` can change, so resend
// the current `amount`.
func (r *SpendRequestService) Update(ctx context.Context, spendRequestID string, params SpendRequestUpdateParams, opts ...option.RequestOption) (res *SpendRequest, err error) {
	if !param.IsOmitted(params.IdempotencyKey) {
		opts = append(opts, option.WithHeader("Idempotency-Key", fmt.Sprintf("%v", params.IdempotencyKey.Value)))
	}
	opts = slices.Concat(r.options, opts)
	if spendRequestID == "" {
		err = errors.New("missing required spendRequestId parameter")
		return nil, err
	}
	path := fmt.Sprintf("spend/spend-requests/%s", spendRequestID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Retrieve a paginated list of spend requests (card requests and spend limit
// increase requests) for the organization. Reviewers with card management access
// see all card requests and limit requests on accounts they can access; other
// members see only their own requests. Filter by status, type (`card` or `limit`),
// requesterId, or cardId. Supports cursor-based pagination with limit, order,
// start_at, start_after, and end_before query parameters.
func (r *SpendRequestService) List(ctx context.Context, query SpendRequestListParams, opts ...option.RequestOption) (res *pagination.CursorIDSpendRequests[SpendRequest], err error) {
	var raw *http.Response
	opts = slices.Concat(r.options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "spend/spend-requests"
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

// Retrieve a paginated list of spend requests (card requests and spend limit
// increase requests) for the organization. Reviewers with card management access
// see all card requests and limit requests on accounts they can access; other
// members see only their own requests. Filter by status, type (`card` or `limit`),
// requesterId, or cardId. Supports cursor-based pagination with limit, order,
// start_at, start_after, and end_before query parameters.
func (r *SpendRequestService) ListAutoPaging(ctx context.Context, query SpendRequestListParams, opts ...option.RequestOption) *pagination.CursorIDSpendRequestsAutoPager[SpendRequest] {
	return pagination.NewCursorIDSpendRequestsAutoPager(r.List(ctx, query, opts...))
}

// Cancel a pending spend request as its requester. Only pending requests can be
// cancelled.
func (r *SpendRequestService) Cancel(ctx context.Context, spendRequestID string, body SpendRequestCancelParams, opts ...option.RequestOption) (err error) {
	if !param.IsOmitted(body.IdempotencyKey) {
		opts = append(opts, option.WithHeader("Idempotency-Key", fmt.Sprintf("%v", body.IdempotencyKey.Value)))
	}
	opts = slices.Concat(r.options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if spendRequestID == "" {
		err = errors.New("missing required spendRequestId parameter")
		return err
	}
	path := fmt.Sprintf("spend/spend-requests/%s/cancel", spendRequestID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, nil, opts...)
	return err
}

// Deny a pending spend request on behalf of the organization. Requires card
// management permissions and access to the card's funding account for limit
// requests.
func (r *SpendRequestService) Deny(ctx context.Context, spendRequestID string, body SpendRequestDenyParams, opts ...option.RequestOption) (err error) {
	if !param.IsOmitted(body.IdempotencyKey) {
		opts = append(opts, option.WithHeader("Idempotency-Key", fmt.Sprintf("%v", body.IdempotencyKey.Value)))
	}
	opts = slices.Concat(r.options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if spendRequestID == "" {
		err = errors.New("missing required spendRequestId parameter")
		return err
	}
	path := fmt.Sprintf("spend/spend-requests/%s/deny", spendRequestID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, nil, opts...)
	return err
}

// Retrieve details of a specific spend request (card request or limit increase
// request) by its id.
func (r *SpendRequestService) Get(ctx context.Context, spendRequestID string, opts ...option.RequestOption) (res *SpendRequest, err error) {
	opts = slices.Concat(r.options, opts)
	if spendRequestID == "" {
		err = errors.New("missing required spendRequestId parameter")
		return nil, err
	}
	path := fmt.Sprintf("spend/spend-requests/%s", spendRequestID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Unified spend request resource returned by GET and list endpoints.
type SpendRequest struct {
	// Stable identifier for this spend request.
	ID string `json:"id" api:"required" format:"uuid"`
	// Timestamp when the request was created.
	CreatedAt string `json:"createdAt" api:"required" format:"yyyy-mm-ddThh:MM:ssZ"`
	// Reason or note supplied by the requester.
	Memo string `json:"memo" api:"required"`
	// ID for the user
	RequesterUserID string `json:"requesterUserId" api:"required" format:"uuid"`
	// Lifecycle status of the spend request.
	//
	// Any of "pending", "approved", "denied", "cancelled", "expired".
	Status SpendRequestStatus `json:"status" api:"required"`
	// Kind of spend request: `card` (request a new card) or `limit` (increase limit on
	// an existing card).
	//
	// Any of "card", "limit".
	Type SpendRequestType `json:"type" api:"required"`
	// Timestamp when the request was last updated.
	UpdatedAt string `json:"updatedAt" api:"required" format:"yyyy-mm-ddThh:MM:ssZ"`
	// A dollar amount
	Amount float64 `json:"amount" api:"nullable"`
	// Target card for a limit request, or the issued card for an approved card
	// request.
	CardID string `json:"cardId" api:"nullable" format:"uuid"`
	// Requested card kind (@debit@ or @credit@) for card requests.
	//
	// Any of "debit", "credit".
	CardKind SpendRequestCardKind `json:"cardKind" api:"nullable"`
	// Requested card realm (@virtual@ or @physical@) for card requests.
	CardRealm string `json:"cardRealm" api:"nullable"`
	// Whether a limit increase is @permanent@ or @temporary@.
	//
	// Any of "permanent", "temporary".
	Duration SpendRequestDuration `json:"duration" api:"nullable"`
	// Requested expiration date (custom card expiry for card requests, or end date for
	// temporary limit requests).
	ExpirationDate time.Time `json:"expirationDate" api:"nullable" format:"date"`
	// Whether a @limit@ request asks only to move the last day of the card's current
	// temporary limit, keeping its amount. Only @memo@ and @expirationDate@ of such a
	// request can be updated. Omitted on @card@ requests.
	ExtendsTemporaryLimit bool `json:"extendsTemporaryLimit" api:"nullable"`
	// Card issued when a card request was approved.
	IssuedCardID string `json:"issuedCardId" api:"nullable" format:"uuid"`
	// Limit reset period for card requests (@daily@, @weekly@, @monthly@, or
	// @yearly@).
	//
	// Any of "daily", "weekly", "monthly", "yearly".
	LimitPeriod SpendRequestLimitPeriod `json:"limitPeriod" api:"nullable"`
	// Optional card nickname requested on a card request.
	Nickname string `json:"nickname" api:"nullable"`
	// Timestamp when the request was approved, denied, or cancelled.
	ReviewedAt string `json:"reviewedAt" api:"nullable" format:"yyyy-mm-ddThh:MM:ssZ"`
	// ID for the user
	ReviewedByUserID string `json:"reviewedByUserId" api:"nullable" format:"uuid"`
	// How the target card's purchase spending is controlled (@cardLimit@ or
	// @budgets@). Present on @limit@ requests; omitted on @card@ requests.
	//
	// Any of "cardLimit", "budgets".
	SpendLimitType SpendRequestSpendLimitType `json:"spendLimitType" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                    respjson.Field
		CreatedAt             respjson.Field
		Memo                  respjson.Field
		RequesterUserID       respjson.Field
		Status                respjson.Field
		Type                  respjson.Field
		UpdatedAt             respjson.Field
		Amount                respjson.Field
		CardID                respjson.Field
		CardKind              respjson.Field
		CardRealm             respjson.Field
		Duration              respjson.Field
		ExpirationDate        respjson.Field
		ExtendsTemporaryLimit respjson.Field
		IssuedCardID          respjson.Field
		LimitPeriod           respjson.Field
		Nickname              respjson.Field
		ReviewedAt            respjson.Field
		ReviewedByUserID      respjson.Field
		SpendLimitType        respjson.Field
		ExtraFields           map[string]respjson.Field
		raw                   string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SpendRequest) RawJSON() string { return r.JSON.raw }
func (r *SpendRequest) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// How the target card's purchase spending is controlled (@cardLimit@ or
// @budgets@). Present on @limit@ requests; omitted on @card@ requests.
type SpendRequestSpendLimitType string

const (
	SpendRequestSpendLimitTypeCardLimit SpendRequestSpendLimitType = "cardLimit"
	SpendRequestSpendLimitTypeBudgets   SpendRequestSpendLimitType = "budgets"
)

type SpendRequestCardKind string

const (
	SpendRequestCardKindDebit  SpendRequestCardKind = "debit"
	SpendRequestCardKindCredit SpendRequestCardKind = "credit"
)

type SpendRequestDuration string

const (
	SpendRequestDurationPermanent SpendRequestDuration = "permanent"
	SpendRequestDurationTemporary SpendRequestDuration = "temporary"
)

type SpendRequestIDResponse struct {
	ID string `json:"id" api:"required" format:"uuid"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SpendRequestIDResponse) RawJSON() string { return r.JSON.raw }
func (r *SpendRequestIDResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SpendRequestLimitPeriod string

const (
	SpendRequestLimitPeriodDaily   SpendRequestLimitPeriod = "daily"
	SpendRequestLimitPeriodWeekly  SpendRequestLimitPeriod = "weekly"
	SpendRequestLimitPeriodMonthly SpendRequestLimitPeriod = "monthly"
	SpendRequestLimitPeriodYearly  SpendRequestLimitPeriod = "yearly"
)

// Lifecycle status of the spend request.
type SpendRequestStatus string

const (
	SpendRequestStatusPending   SpendRequestStatus = "pending"
	SpendRequestStatusApproved  SpendRequestStatus = "approved"
	SpendRequestStatusDenied    SpendRequestStatus = "denied"
	SpendRequestStatusCancelled SpendRequestStatus = "cancelled"
	SpendRequestStatusExpired   SpendRequestStatus = "expired"
)

// Kind of spend request: `card` (request a new card) or `limit` (increase limit on
// an existing card).
type SpendRequestType string

const (
	SpendRequestTypeCard  SpendRequestType = "card"
	SpendRequestTypeLimit SpendRequestType = "limit"
)

type SpendRequestNewParams struct {
	// Non-empty reason for the spend request (at most 140 characters).
	Memo string `json:"memo" api:"required"`
	// Kind of spend request: `card` (request a new card) or `limit` (increase limit on
	// an existing card).
	//
	// Any of "card", "limit".
	Type SpendRequestType `json:"type,omitzero" api:"required"`
	// A dollar amount
	Amount param.Opt[float64] `json:"amount,omitzero"`
	// Existing open card owned by the requester. Required for @limit@ requests;
	// omitted for @card@ requests.
	CardID param.Opt[string] `json:"cardId,omitzero" format:"uuid"`
	// Optional card realm for @card@ requests; defaults to @virtual@.
	CardRealm param.Opt[string] `json:"cardRealm,omitzero"`
	// Optional end date for temporary limit requests or one-time card requests.
	ExpirationDate param.Opt[time.Time] `json:"expirationDate,omitzero" format:"date"`
	// Optional nickname for @card@ requests.
	Nickname       param.Opt[string] `json:"nickname,omitzero"`
	IdempotencyKey param.Opt[string] `header:"Idempotency-Key,omitzero" json:"-"`
	// Optional card kind for @card@ requests; defaults to @credit@.
	//
	// Any of "debit", "credit".
	CardKind SpendRequestCardKind `json:"cardKind,omitzero"`
	// @permanent@ or @temporary@. Defaults to @permanent@.
	//
	// Any of "permanent", "temporary".
	Duration SpendRequestDuration `json:"duration,omitzero"`
	// Optional limit period for @card@ requests; defaults to @monthly@.
	//
	// Any of "daily", "weekly", "monthly", "yearly".
	LimitPeriod SpendRequestLimitPeriod `json:"limitPeriod,omitzero"`
	paramObj
}

func (r SpendRequestNewParams) MarshalJSON() (data []byte, err error) {
	type shadow SpendRequestNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SpendRequestNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SpendRequestUpdateParams struct {
	// Updated non-empty reason (at most 140 characters).
	Memo string `json:"memo" api:"required"`
	// A dollar amount
	Amount param.Opt[float64] `json:"amount,omitzero"`
	// When true, clears a previously set expiration date on a temporary limit request.
	// Cannot be combined with @expirationDate@, or used when @extendsTemporaryLimit@
	// is true.
	ClearExpirationDate param.Opt[bool] `json:"clearExpirationDate,omitzero"`
	// Updated expiration date. Cannot be combined with @clearExpirationDate: true@.
	// When @extendsTemporaryLimit@ is true, it must be after the temporary limit's
	// current last day.
	ExpirationDate param.Opt[time.Time] `json:"expirationDate,omitzero" format:"date"`
	IdempotencyKey param.Opt[string]    `header:"Idempotency-Key,omitzero" json:"-"`
	// Updated @permanent@ or @temporary@ duration. Omit to keep the stored duration.
	// When @extendsTemporaryLimit@ is true, only @temporary@ is accepted.
	//
	// Any of "permanent", "temporary".
	Duration SpendRequestDuration `json:"duration,omitzero"`
	paramObj
}

func (r SpendRequestUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow SpendRequestUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SpendRequestUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SpendRequestListParams struct {
	// Unique identifier for a card
	CardID param.Opt[string] `query:"cardId,omitzero" format:"uuid" json:"-"`
	// The ID of the spend request to end the page before (exclusive). When provided,
	// results will end just before this ID and work backwards. Use this for reverse
	// pagination or to retrieve previous pages. Cannot be combined with start_after.
	EndBefore param.Opt[string] `query:"end_before,omitzero" format:"uuid" json:"-"`
	// Maximum number of results to return. Allowed range: 1 to 1000. Defaults to 1000
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// ID for the user
	RequesterID param.Opt[string] `query:"requesterId,omitzero" format:"uuid" json:"-"`
	// The ID of the spend request to start the page after (exclusive). When provided,
	// results will begin with the spend request immediately following this ID. Use
	// this for standard forward pagination to get the next page of results. Cannot be
	// combined with end_before.
	StartAfter param.Opt[string] `query:"start_after,omitzero" format:"uuid" json:"-"`
	// The ID of the spend request to start the page at (inclusive). Cannot be combined
	// with start_after or end_before.
	StartAt param.Opt[string] `query:"start_at,omitzero" format:"uuid" json:"-"`
	// Sort order. Can be 'asc' or 'desc'. Defaults to 'asc'
	//
	// Any of "asc", "desc".
	Order SpendRequestListParamsOrder `query:"order,omitzero" json:"-"`
	// Any of "pending", "approved", "denied", "cancelled", "expired".
	Status SpendRequestListParamsStatus `query:"status,omitzero" json:"-"`
	// Any of "card", "limit".
	Type SpendRequestListParamsType `query:"type,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [SpendRequestListParams]'s query parameters as `url.Values`.
func (r SpendRequestListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Sort order. Can be 'asc' or 'desc'. Defaults to 'asc'
type SpendRequestListParamsOrder string

const (
	SpendRequestListParamsOrderAsc  SpendRequestListParamsOrder = "asc"
	SpendRequestListParamsOrderDesc SpendRequestListParamsOrder = "desc"
)

type SpendRequestListParamsStatus string

const (
	SpendRequestListParamsStatusPending   SpendRequestListParamsStatus = "pending"
	SpendRequestListParamsStatusApproved  SpendRequestListParamsStatus = "approved"
	SpendRequestListParamsStatusDenied    SpendRequestListParamsStatus = "denied"
	SpendRequestListParamsStatusCancelled SpendRequestListParamsStatus = "cancelled"
	SpendRequestListParamsStatusExpired   SpendRequestListParamsStatus = "expired"
)

type SpendRequestListParamsType string

const (
	SpendRequestListParamsTypeCard  SpendRequestListParamsType = "card"
	SpendRequestListParamsTypeLimit SpendRequestListParamsType = "limit"
)

type SpendRequestCancelParams struct {
	IdempotencyKey param.Opt[string] `header:"Idempotency-Key,omitzero" json:"-"`
	paramObj
}

type SpendRequestDenyParams struct {
	IdempotencyKey param.Opt[string] `header:"Idempotency-Key,omitzero" json:"-"`
	paramObj
}
