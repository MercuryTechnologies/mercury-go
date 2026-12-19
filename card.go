// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package mercury

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"

	"github.com/MercuryTechnologies/mercury-go/internal/apijson"
	"github.com/MercuryTechnologies/mercury-go/internal/apiquery"
	shimjson "github.com/MercuryTechnologies/mercury-go/internal/encoding/json"
	"github.com/MercuryTechnologies/mercury-go/internal/requestconfig"
	"github.com/MercuryTechnologies/mercury-go/option"
	"github.com/MercuryTechnologies/mercury-go/packages/pagination"
	"github.com/MercuryTechnologies/mercury-go/packages/param"
	"github.com/MercuryTechnologies/mercury-go/packages/respjson"
)

// CardService contains methods and other services that help with interacting with
// the mercury API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewCardService] method instead.
type CardService struct {
	options []option.RequestOption
}

// NewCardService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewCardService(opts ...option.RequestOption) (r CardService) {
	r = CardService{}
	r.options = opts
	return
}

// Issue a new virtual card.
func (r *CardService) New(ctx context.Context, body CardNewParams, opts ...option.RequestOption) (res *Card, err error) {
	opts = slices.Concat(r.options, opts)
	path := "cards"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Update a card's nickname or spending limits.
func (r *CardService) Update(ctx context.Context, cardID string, body CardUpdateParams, opts ...option.RequestOption) (res *Card, err error) {
	opts = slices.Concat(r.options, opts)
	if cardID == "" {
		err = errors.New("missing required cardId parameter")
		return nil, err
	}
	path := fmt.Sprintf("cards/%s", cardID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Retrieve a paginated list of cards.
func (r *CardService) List(ctx context.Context, query CardListParams, opts ...option.RequestOption) (res *pagination.CursorIDCardsPagination[Card], err error) {
	var raw *http.Response
	opts = slices.Concat(r.options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "cards"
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

// Retrieve a paginated list of cards.
func (r *CardService) ListAutoPaging(ctx context.Context, query CardListParams, opts ...option.RequestOption) *pagination.CursorIDCardsPaginationAutoPager[Card] {
	return pagination.NewCursorIDCardsPaginationAutoPager(r.List(ctx, query, opts...))
}

// Permanently cancel a card. This action cannot be undone.
func (r *CardService) Cancel(ctx context.Context, cardID string, opts ...option.RequestOption) (res *Card, err error) {
	opts = slices.Concat(r.options, opts)
	if cardID == "" {
		err = errors.New("missing required cardId parameter")
		return nil, err
	}
	path := fmt.Sprintf("cards/%s/cancel", cardID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

// Temporarily freeze a card. The card must be active.
func (r *CardService) Freeze(ctx context.Context, cardID string, opts ...option.RequestOption) (res *Card, err error) {
	opts = slices.Concat(r.options, opts)
	if cardID == "" {
		err = errors.New("missing required cardId parameter")
		return nil, err
	}
	path := fmt.Sprintf("cards/%s/freeze", cardID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

// Retrieve details of a specific card by its ID.
func (r *CardService) Get(ctx context.Context, cardID string, opts ...option.RequestOption) (res *Card, err error) {
	opts = slices.Concat(r.options, opts)
	if cardID == "" {
		err = errors.New("missing required cardId parameter")
		return nil, err
	}
	path := fmt.Sprintf("cards/%s", cardID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// This Vault endpoint is deprecated and no longer works. Use `createCardRevealUrl`
// (`POST /cards/{cardId}/reveal-url` on `api.mercury.com`) instead.
//
// Deprecated: deprecated
func (r *CardService) Reveal(ctx context.Context, cardID string, opts ...option.RequestOption) (res *CardRevealResponse, err error) {
	opts = slices.Concat(r.options, opts)
	opts = append([]option.RequestOption{option.WithBaseURL("https://vault-api.mercury.com/api/v1/")}, opts...)
	if cardID == "" {
		err = errors.New("missing required cardId parameter")
		return nil, err
	}
	path := fmt.Sprintf("cards/%s/reveal", cardID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Unfreeze a previously frozen card, restoring it to active status.
func (r *CardService) Unfreeze(ctx context.Context, cardID string, opts ...option.RequestOption) (res *Card, err error) {
	opts = slices.Concat(r.options, opts)
	if cardID == "" {
		err = errors.New("missing required cardId parameter")
		return nil, err
	}
	path := fmt.Sprintf("cards/%s/unfreeze", cardID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

type Card struct {
	// Unique identifier for the card.
	ID string `json:"id" api:"required" format:"uuid"`
	// The Mercury account this card is associated with.
	AccountID string `json:"accountId" api:"required"`
	// One entry per active budget linked to this card and cardholder. Empty under
	// cardLimit, or when this response has no active budget for the cardholder.
	Budgets []CardBudget `json:"budgets" api:"required"`
	// Mercury spend-category locks applied to this card, in no particular order. Empty
	// when the card has no category restrictions.
	CategoryLocks []MercuryCategory `json:"categoryLocks" api:"required"`
	// Timestamp when the card was issued.
	CreatedAt string `json:"createdAt" api:"required" format:"yyyy-mm-ddThh:MM:ssZ"`
	// Month and year the card expires.
	Expiration CardExpiration `json:"expiration" api:"required"`
	// Whether the card is managed by the agentic spend-management agent. Only agent
	// cards can have their full details revealed.
	IsAgentCard bool `json:"isAgentCard" api:"required"`
	// Whether the card closes automatically after its first approved purchase. A used
	// single-use card reports a @singleUseConsumed@ status.
	IsSingleUse bool `json:"isSingleUse" api:"required"`
	// Whether the card is a debit or credit card.
	//
	// Any of "debit", "credit".
	Kind CardKind `json:"kind" api:"required"`
	// Last four digits of the card's primary account number (PAN).
	LastFour string `json:"lastFour" api:"required"`
	// Cardholder name printed on the card.
	NameOnCard string `json:"nameOnCard" api:"required"`
	// Whether card-level limits or budgets govern purchase spending.
	//
	// Any of "cardLimit", "budgets".
	SpendLimitType CardSpendLimitType `json:"spendLimitType" api:"required"`
	// Current lifecycle state of the card.
	//
	// Any of "active", "frozen", "cancelled", "inactive", "expired", "suspended",
	// "singleUseConsumed".
	Status CardStatus `json:"status" api:"required"`
	// Whether the card is virtual (digital-only) or physical (printed, supports ATM).
	//
	// Any of "virtual", "physical".
	Type CardType `json:"type" api:"required"`
	// Timestamp of the last modification to the card or its settings.
	UpdatedAt string `json:"updatedAt" api:"required" format:"yyyy-mm-ddThh:MM:ssZ"`
	// Mercury User who owns the card.
	UserID string `json:"userId" api:"required"`
	// Information about a merchant that can be used for spend controls like merchant
	// locking.
	MerchantLock MerchantInfo `json:"merchantLock" api:"nullable"`
	// Optional user-assigned label for the card.
	Nickname string `json:"nickname" api:"nullable"`
	// Activation state of a physical card. Null for virtual cards.
	//
	// Any of "inactive", "active", "locked".
	PhysicalCardStatus PhysicalCardStatus `json:"physicalCardStatus" api:"nullable"`
	// Spending controls applied to a card
	SpendLimit SpendLimit `json:"spendLimit" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                 respjson.Field
		AccountID          respjson.Field
		Budgets            respjson.Field
		CategoryLocks      respjson.Field
		CreatedAt          respjson.Field
		Expiration         respjson.Field
		IsAgentCard        respjson.Field
		IsSingleUse        respjson.Field
		Kind               respjson.Field
		LastFour           respjson.Field
		NameOnCard         respjson.Field
		SpendLimitType     respjson.Field
		Status             respjson.Field
		Type               respjson.Field
		UpdatedAt          respjson.Field
		UserID             respjson.Field
		MerchantLock       respjson.Field
		Nickname           respjson.Field
		PhysicalCardStatus respjson.Field
		SpendLimit         respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r Card) RawJSON() string { return r.JSON.raw }
func (r *Card) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Current-cycle limits for one budget linked to this card and cardholder.
type CardBudget struct {
	// Unique identifier for a budget
	ID string `json:"id" api:"required" format:"uuid"`
	// The cardholder's spend limit for the current budget cycle, in cents.
	AmountCents int64 `json:"amountCents" api:"required"`
	// Display name of the budget.
	Name string `json:"name" api:"required"`
	// Current-cycle limit minus recorded spend, clamped at zero, in cents.
	// Authorization also uses cached allocations and in-flight holds, so its available
	// amount may differ.
	RemainingAmountCents int64 `json:"remainingAmountCents" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                   respjson.Field
		AmountCents          respjson.Field
		Name                 respjson.Field
		RemainingAmountCents respjson.Field
		ExtraFields          map[string]respjson.Field
		raw                  string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CardBudget) RawJSON() string { return r.JSON.raw }
func (r *CardBudget) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Whether card-level limits or budgets govern purchase spending.
type CardSpendLimitType string

const (
	CardSpendLimitTypeCardLimit CardSpendLimitType = "cardLimit"
	CardSpendLimitTypeBudgets   CardSpendLimitType = "budgets"
)

// Month and year the card expires.
type CardExpiration struct {
	// Calendar month.
	Month int64 `json:"month" api:"required"`
	// Four-digit calendar year.
	Year int64 `json:"year" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Month       respjson.Field
		Year        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CardExpiration) RawJSON() string { return r.JSON.raw }
func (r *CardExpiration) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CardKind string

const (
	CardKindDebit  CardKind = "debit"
	CardKindCredit CardKind = "credit"
)

type CardListResponse struct {
	// List of cards in the current page.
	Cards []Card `json:"cards" api:"required"`
	// Pagination cursors for navigating to next/previous pages.
	Page CardListResponsePage `json:"page" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Cards       respjson.Field
		Page        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CardListResponse) RawJSON() string { return r.JSON.raw }
func (r *CardListResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Pagination cursors for navigating to next/previous pages.
type CardListResponsePage struct {
	// Unique identifier for a card
	NextPage string `json:"nextPage" format:"uuid"`
	// Unique identifier for a card
	PreviousPage string `json:"previousPage" format:"uuid"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		NextPage     respjson.Field
		PreviousPage respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CardListResponsePage) RawJSON() string { return r.JSON.raw }
func (r *CardListResponsePage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CardNetwork string

const (
	CardNetworkVisa       CardNetwork = "visa"
	CardNetworkMastercard CardNetwork = "mastercard"
)

// Sensitive card details returned by the card reveal endpoint: the card's full
// number, expiration, and CVC.
type CardRevealResponse struct {
	// The card's full primary account number (PAN).
	CardNumber string `json:"cardNumber" api:"required"`
	// The card's card verification code (CVC).
	Cvc string `json:"cvc" api:"required"`
	// Month and year the card expires.
	Expiration CardExpiration `json:"expiration" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CardNumber  respjson.Field
		Cvc         respjson.Field
		Expiration  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CardRevealResponse) RawJSON() string { return r.JSON.raw }
func (r *CardRevealResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CardStatus string

const (
	CardStatusActive            CardStatus = "active"
	CardStatusFrozen            CardStatus = "frozen"
	CardStatusCancelled         CardStatus = "cancelled"
	CardStatusInactive          CardStatus = "inactive"
	CardStatusExpired           CardStatus = "expired"
	CardStatusSuspended         CardStatus = "suspended"
	CardStatusSingleUseConsumed CardStatus = "singleUseConsumed"
)

type CardType string

const (
	CardTypeVirtual  CardType = "virtual"
	CardTypePhysical CardType = "physical"
)

// The properties Kind, Type, UserID are required.
type CreateCardRequestParam struct {
	// Whether to issue a debit or credit card.
	//
	// Any of "debit", "credit".
	Kind CardKind `json:"kind,omitzero" api:"required"`
	// The type of card to issue.
	//
	// Any of "virtual".
	Type CreateCardRequestType `json:"type,omitzero" api:"required"`
	// ID for the user
	UserID string `json:"userId" api:"required" format:"uuid"`
	// ID for a Mercury account.
	AccountID param.Opt[string] `json:"accountId,omitzero" format:"uuid"`
	// Optional user-assigned label for the card.
	Nickname param.Opt[string] `json:"nickname,omitzero"`
	// The configuration of a card. Used both as the read-side response alongside
	// @cardConfiguration@ and as an alternative input at issuance time.
	CardConfiguration CreateCardRequestCardConfigurationParam `json:"cardConfiguration,omitzero"`
	// Spending controls to apply at issuance.
	SpendLimit CreateCardRequestSpendLimitParam `json:"spendLimit,omitzero"`
	paramObj
}

func (r CreateCardRequestParam) MarshalJSON() (data []byte, err error) {
	type shadow CreateCardRequestParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CreateCardRequestParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The type of card to issue.
type CreateCardRequestType string

const (
	CreateCardRequestTypeVirtual CreateCardRequestType = "virtual"
)

// The configuration of a card. Used both as the read-side response alongside
// @cardConfiguration@ and as an alternative input at issuance time.
//
// The property SingleUse is required.
type CreateCardRequestCardConfigurationParam struct {
	// Whether this card auto-cancels itself on the first approved non-zero
	// authorization. Must be 'False' for physical cards.
	SingleUse bool `json:"singleUse" api:"required"`
	paramObj
}

func (r CreateCardRequestCardConfigurationParam) MarshalJSON() (data []byte, err error) {
	type shadow CreateCardRequestCardConfigurationParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CreateCardRequestCardConfigurationParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Spending controls to apply at issuance.
//
// The properties AmountCents, Interval are required.
type CreateCardRequestSpendLimitParam struct {
	// Maximum total spend allowed per interval, in cents.
	AmountCents int64 `json:"amountCents" api:"required"`
	// Rolling window the limit applies to. Has no effect on single-use cards, which
	// close after their first approved purchase.
	//
	// Any of "daily", "weekly", "monthly", "yearly".
	Interval SpendLimitInterval `json:"interval,omitzero" api:"required"`
	paramObj
}

func (r CreateCardRequestSpendLimitParam) MarshalJSON() (data []byte, err error) {
	type shadow CreateCardRequestSpendLimitParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CreateCardRequestSpendLimitParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Information about a merchant that can be used for spend controls like merchant
// locking.
type MerchantInfo struct {
	ID   string `json:"id" api:"required" format:"uuid"`
	Name string `json:"name" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Name        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MerchantInfo) RawJSON() string { return r.JSON.raw }
func (r *MerchantInfo) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type PhysicalCardStatus string

const (
	PhysicalCardStatusInactive PhysicalCardStatus = "inactive"
	PhysicalCardStatusActive   PhysicalCardStatus = "active"
	PhysicalCardStatusLocked   PhysicalCardStatus = "locked"
)

// Spending controls applied to a card
type SpendLimit struct {
	// Maximum total spend allowed per interval, in cents.
	AmountCents int64 `json:"amountCents" api:"required"`
	// Rolling window the limit applies to. Has no effect on single-use cards, which
	// close after their first approved purchase.
	//
	// Any of "daily", "weekly", "monthly", "yearly".
	Interval SpendLimitInterval `json:"interval" api:"required"`
	// Maximum ATM withdrawal allowed per interval, in cents. Null for virtual cards
	// and credit cards.
	AtmAmountCents int64 `json:"atmAmountCents" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AmountCents    respjson.Field
		Interval       respjson.Field
		AtmAmountCents respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SpendLimit) RawJSON() string { return r.JSON.raw }
func (r *SpendLimit) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this SpendLimit to a SpendLimitParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// SpendLimitParam.Overrides()
func (r SpendLimit) ToParam() SpendLimitParam {
	return param.Override[SpendLimitParam](json.RawMessage(r.RawJSON()))
}

// Spending controls applied to a card
//
// The properties AmountCents, Interval are required.
type SpendLimitParam struct {
	// Maximum total spend allowed per interval, in cents.
	AmountCents int64 `json:"amountCents" api:"required"`
	// Rolling window the limit applies to. Has no effect on single-use cards, which
	// close after their first approved purchase.
	//
	// Any of "daily", "weekly", "monthly", "yearly".
	Interval SpendLimitInterval `json:"interval,omitzero" api:"required"`
	// Maximum ATM withdrawal allowed per interval, in cents. Null for virtual cards
	// and credit cards.
	AtmAmountCents param.Opt[int64] `json:"atmAmountCents,omitzero"`
	paramObj
}

func (r SpendLimitParam) MarshalJSON() (data []byte, err error) {
	type shadow SpendLimitParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SpendLimitParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SpendLimitInterval string

const (
	SpendLimitIntervalDaily   SpendLimitInterval = "daily"
	SpendLimitIntervalWeekly  SpendLimitInterval = "weekly"
	SpendLimitIntervalMonthly SpendLimitInterval = "monthly"
	SpendLimitIntervalYearly  SpendLimitInterval = "yearly"
)

// At least one updateable field must be provided; requests where every field is
// the same are rejected.
type UpdateCardRequestParam struct {
	// Nickname update action. Omit the field to keep the current nickname, send null
	// or an empty/whitespace-only string to clear it, or send a string to set it.
	Nickname param.Opt[string] `json:"nickname,omitzero"`
	// Spending controls applied to a card
	SpendLimit SpendLimitParam `json:"spendLimit,omitzero"`
	paramObj
}

func (r UpdateCardRequestParam) MarshalJSON() (data []byte, err error) {
	type shadow UpdateCardRequestParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *UpdateCardRequestParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CardNewParams struct {
	CreateCardRequest CreateCardRequestParam
	paramObj
}

func (r CardNewParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.CreateCardRequest)
}
func (r *CardNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CardUpdateParams struct {
	// At least one updateable field must be provided; requests where every field is
	// the same are rejected.
	UpdateCardRequest UpdateCardRequestParam
	paramObj
}

func (r CardUpdateParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.UpdateCardRequest)
}
func (r *CardUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CardListParams struct {
	// The ID of the card to end the page before (exclusive). When provided, results
	// will end just before this ID and work backwards. Use this for reverse pagination
	// or to retrieve previous pages. Cannot be combined with start_after.
	EndBefore param.Opt[string] `query:"end_before,omitzero" format:"uuid" json:"-"`
	// Filter cards by whether they are for Agent use.
	IsAgentCard param.Opt[bool] `query:"isAgentCard,omitzero" json:"-"`
	// Filter cards by whether they are Single-use
	IsSingleUse param.Opt[bool] `query:"isSingleUse,omitzero" json:"-"`
	// Maximum number of results to return. Allowed range: 1 to 1000. Defaults to 500
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// The ID of the card to start the page after (exclusive). When provided, results
	// will begin with the card immediately following this ID. Use this for standard
	// forward pagination to get the next page of results. Cannot be combined with
	// end_before.
	StartAfter param.Opt[string] `query:"start_after,omitzero" format:"uuid" json:"-"`
	// Filter cards by the cardholder's user ID.
	UserID param.Opt[string] `query:"userId,omitzero" json:"-"`
	// Filter cards by one or more account IDs.
	AccountID []string `query:"accountId,omitzero" json:"-"`
	// Filter cards by kind (debit or credit).
	//
	// Any of "debit", "credit".
	Kind []string `query:"kind,omitzero" json:"-"`
	// Sort order. Can be 'asc' or 'desc'. Defaults to 'asc'
	//
	// Any of "asc", "desc".
	Order CardListParamsOrder `query:"order,omitzero" json:"-"`
	// Filter cards by one or more statuses.
	//
	// Any of "active", "frozen", "cancelled", "inactive", "expired", "suspended",
	// "singleUseConsumed".
	Status []string `query:"status,omitzero" json:"-"`
	// Filter cards by type (virtual or physical).
	//
	// Any of "virtual", "physical".
	Type []string `query:"type,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [CardListParams]'s query parameters as `url.Values`.
func (r CardListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Sort order. Can be 'asc' or 'desc'. Defaults to 'asc'
type CardListParamsOrder string

const (
	CardListParamsOrderAsc  CardListParamsOrder = "asc"
	CardListParamsOrderDesc CardListParamsOrder = "desc"
)
