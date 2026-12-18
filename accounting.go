// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package mercury

import (
	"github.com/MercuryTechnologies/mercury-go/internal/apijson"
	"github.com/MercuryTechnologies/mercury-go/option"
	"github.com/MercuryTechnologies/mercury-go/packages/respjson"
)

// AccountingService contains methods and other services that help with interacting
// with the mercury API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewAccountingService] method instead.
type AccountingService struct {
	options []option.RequestOption
	// Read the connected accounting integration, its GL codes, classes, departments,
	// vendors, and customers, the Needs Review counts, and sync errors grouped by
	// reason. Code a transaction, mark it reviewed, keep it out of sync, or sync
	// reviewed transactions to the ERP. List the categorization rules that code future
	// transactions, and create one. Turn Auto-sync on or off.
	GlCodes AccountingGlCodeService
	// Read the connected accounting integration, its GL codes, classes, departments,
	// vendors, and customers, the Needs Review counts, and sync errors grouped by
	// reason. Code a transaction, mark it reviewed, keep it out of sync, or sync
	// reviewed transactions to the ERP. List the categorization rules that code future
	// transactions, and create one. Turn Auto-sync on or off.
	Classes AccountingClassService
	// Read the connected accounting integration, its GL codes, classes, departments,
	// vendors, and customers, the Needs Review counts, and sync errors grouped by
	// reason. Code a transaction, mark it reviewed, keep it out of sync, or sync
	// reviewed transactions to the ERP. List the categorization rules that code future
	// transactions, and create one. Turn Auto-sync on or off.
	Departments AccountingDepartmentService
	// Read the connected accounting integration, its GL codes, classes, departments,
	// vendors, and customers, the Needs Review counts, and sync errors grouped by
	// reason. Code a transaction, mark it reviewed, keep it out of sync, or sync
	// reviewed transactions to the ERP. List the categorization rules that code future
	// transactions, and create one. Turn Auto-sync on or off.
	Vendors AccountingVendorService
	// Read the connected accounting integration, its GL codes, classes, departments,
	// vendors, and customers, the Needs Review counts, and sync errors grouped by
	// reason. Code a transaction, mark it reviewed, keep it out of sync, or sync
	// reviewed transactions to the ERP. List the categorization rules that code future
	// transactions, and create one. Turn Auto-sync on or off.
	Integration AccountingIntegrationService
	// Read the connected accounting integration, its GL codes, classes, departments,
	// vendors, and customers, the Needs Review counts, and sync errors grouped by
	// reason. Code a transaction, mark it reviewed, keep it out of sync, or sync
	// reviewed transactions to the ERP. List the categorization rules that code future
	// transactions, and create one. Turn Auto-sync on or off.
	NeedsReview AccountingNeedsReviewService
	// Read the connected accounting integration, its GL codes, classes, departments,
	// vendors, and customers, the Needs Review counts, and sync errors grouped by
	// reason. Code a transaction, mark it reviewed, keep it out of sync, or sync
	// reviewed transactions to the ERP. List the categorization rules that code future
	// transactions, and create one. Turn Auto-sync on or off.
	SyncErrors AccountingSyncErrorService
}

// NewAccountingService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewAccountingService(opts ...option.RequestOption) (r AccountingService) {
	r = AccountingService{}
	r.options = opts
	r.GlCodes = NewAccountingGlCodeService(opts...)
	r.Classes = NewAccountingClassService(opts...)
	r.Departments = NewAccountingDepartmentService(opts...)
	r.Vendors = NewAccountingVendorService(opts...)
	r.Integration = NewAccountingIntegrationService(opts...)
	r.NeedsReview = NewAccountingNeedsReviewService(opts...)
	r.SyncErrors = NewAccountingSyncErrorService(opts...)
	return
}

type AccountingAutoSyncCadence string

const (
	AccountingAutoSyncCadenceDaily  AccountingAutoSyncCadence = "daily"
	AccountingAutoSyncCadenceWeekly AccountingAutoSyncCadence = "weekly"
)

// A class from the organization's connected accounting integration.
type AccountingClass struct {
	// ID for the class
	ID string `json:"id" api:"required" format:"uuid"`
	// Name of the class, as it appears in the accounting integration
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
func (r AccountingClass) RawJSON() string { return r.JSON.raw }
func (r *AccountingClass) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A page of the organization's active classes, ordered by name.
type AccountingClassesResponse struct {
	// Classes in the current page
	Classes []AccountingClass `json:"classes" api:"required"`
	// Cursors for fetching the next or previous page
	Page AccountingClassesResponsePage `json:"page" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Classes     respjson.Field
		Page        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AccountingClassesResponse) RawJSON() string { return r.JSON.raw }
func (r *AccountingClassesResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Cursors for fetching the next or previous page
type AccountingClassesResponsePage struct {
	// ID for the class
	NextPage string `json:"nextPage" format:"uuid"`
	// ID for the class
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
func (r AccountingClassesResponsePage) RawJSON() string { return r.JSON.raw }
func (r *AccountingClassesResponsePage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AccountingConnectionHealthStatus string

const (
	AccountingConnectionHealthStatusHealthy               AccountingConnectionHealthStatus = "healthy"
	AccountingConnectionHealthStatusAccountSyncInProgress AccountingConnectionHealthStatus = "accountSyncInProgress"
	AccountingConnectionHealthStatusNeedsMaintenance      AccountingConnectionHealthStatus = "needsMaintenance"
	AccountingConnectionHealthStatusNotReady              AccountingConnectionHealthStatus = "notReady"
	AccountingConnectionHealthStatusNotConnected          AccountingConnectionHealthStatus = "notConnected"
)

type AccountingConnectionType string

const (
	AccountingConnectionTypeBankFeedOnly        AccountingConnectionType = "bankFeedOnly"
	AccountingConnectionTypeEnrichedOnly        AccountingConnectionType = "enrichedOnly"
	AccountingConnectionTypeBankFeedAndEnriched AccountingConnectionType = "bankFeedAndEnriched"
)

// A department from the organization's connected accounting integration.
// QuickBooks calls this a location.
type AccountingDepartment struct {
	// ID for the department
	ID string `json:"id" api:"required" format:"uuid"`
	// Name of the department, as it appears in the accounting integration
	Name string `json:"name" api:"required"`
	// Link to this department in the accounting integration, when the integration sent
	// one
	PlatformURL string `json:"platformUrl" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Name        respjson.Field
		PlatformURL respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AccountingDepartment) RawJSON() string { return r.JSON.raw }
func (r *AccountingDepartment) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A page of the organization's active departments, ordered by name.
type AccountingDepartmentsResponse struct {
	// Departments in the current page
	Departments []AccountingDepartment `json:"departments" api:"required"`
	// Cursors for fetching the next or previous page
	Page AccountingDepartmentsResponsePage `json:"page" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Departments respjson.Field
		Page        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AccountingDepartmentsResponse) RawJSON() string { return r.JSON.raw }
func (r *AccountingDepartmentsResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Cursors for fetching the next or previous page
type AccountingDepartmentsResponsePage struct {
	// ID for the department
	NextPage string `json:"nextPage" format:"uuid"`
	// ID for the department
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
func (r AccountingDepartmentsResponsePage) RawJSON() string { return r.JSON.raw }
func (r *AccountingDepartmentsResponsePage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A GL code from the organization's connected accounting integration.
type AccountingGlCode struct {
	// ID for the accounting organization GL code
	ID string `json:"id" api:"required" format:"uuid"`
	// Name of the GL code, as it appears in the accounting integration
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
func (r AccountingGlCode) RawJSON() string { return r.JSON.raw }
func (r *AccountingGlCode) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A page of the organization's active GL codes, ordered by name.
type AccountingGlCodesResponse struct {
	// GL codes in the current page
	GlCodes []AccountingGlCode `json:"glCodes" api:"required"`
	// Cursors for fetching the next or previous page
	Page AccountingGlCodesResponsePage `json:"page" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		GlCodes     respjson.Field
		Page        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AccountingGlCodesResponse) RawJSON() string { return r.JSON.raw }
func (r *AccountingGlCodesResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Cursors for fetching the next or previous page
type AccountingGlCodesResponsePage struct {
	// ID for the accounting organization GL code
	NextPage string `json:"nextPage" format:"uuid"`
	// ID for the accounting organization GL code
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
func (r AccountingGlCodesResponsePage) RawJSON() string { return r.JSON.raw }
func (r *AccountingGlCodesResponsePage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Health and sync timestamps for a single underlying accounting connection.
type AccountingIntegrationConnection struct {
	// Whether this connection carries the bank feed, enriched sync, or both
	//
	// Any of "bankFeedOnly", "enrichedOnly", "bankFeedAndEnriched".
	ConnectionType AccountingConnectionType `json:"connectionType" api:"required"`
	// Current health of the connection
	//
	// Any of "healthy", "accountSyncInProgress", "needsMaintenance", "notReady",
	// "notConnected".
	HealthStatus AccountingConnectionHealthStatus `json:"healthStatus" api:"required"`
	// True when the user needs to re-authenticate the connection
	RequiresReauth bool `json:"requiresReauth" api:"required"`
	// True when the connected ERP subscription needs renewal
	RequiresSubscriptionRenewal bool `json:"requiresSubscriptionRenewal" api:"required"`
	// Timestamp of the most recent bank feed sync, when this connection has a bank
	// feed
	LastBankFeedSyncAt string `json:"lastBankFeedSyncAt" api:"nullable" format:"yyyy-mm-ddThh:MM:ssZ"`
	// Timestamp of the most recent enriched sync, when this connection has enriched
	// sync
	LastEnrichedSyncAt string `json:"lastEnrichedSyncAt" api:"nullable" format:"yyyy-mm-ddThh:MM:ssZ"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ConnectionType              respjson.Field
		HealthStatus                respjson.Field
		RequiresReauth              respjson.Field
		RequiresSubscriptionRenewal respjson.Field
		LastBankFeedSyncAt          respjson.Field
		LastEnrichedSyncAt          respjson.Field
		ExtraFields                 map[string]respjson.Field
		raw                         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AccountingIntegrationConnection) RawJSON() string { return r.JSON.raw }
func (r *AccountingIntegrationConnection) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AccountingIntegrationOnboardingStatus string

const (
	AccountingIntegrationOnboardingStatusNoConnection    AccountingIntegrationOnboardingStatus = "noConnection"
	AccountingIntegrationOnboardingStatusNotStarted      AccountingIntegrationOnboardingStatus = "notStarted"
	AccountingIntegrationOnboardingStatusOnboardingError AccountingIntegrationOnboardingStatus = "onboardingError"
	AccountingIntegrationOnboardingStatusFinished        AccountingIntegrationOnboardingStatus = "finished"
	AccountingIntegrationOnboardingStatusDisconnecting   AccountingIntegrationOnboardingStatus = "disconnecting"
)

type AccountingIntegrationPlatform string

const (
	AccountingIntegrationPlatformQuickbooks AccountingIntegrationPlatform = "quickbooks"
	AccountingIntegrationPlatformXero       AccountingIntegrationPlatform = "xero"
	AccountingIntegrationPlatformNetsuite   AccountingIntegrationPlatform = "netsuite"
)

// Accounting integration connection status, health, and auto-sync settings.
type AccountingIntegrationResponse struct {
	// Configured Auto-sync cadence (daily or weekly)
	//
	// Any of "daily", "weekly".
	AutoSyncCadence AccountingAutoSyncCadence `json:"autoSyncCadence" api:"required"`
	// True when Auto-sync is active (requires accounting automation access)
	AutoSyncEnabled bool `json:"autoSyncEnabled" api:"required"`
	// Underlying bank feed and enriched sync connections
	Connections []AccountingIntegrationConnection `json:"connections" api:"required"`
	// Whether an enriched accounting integration is connected
	IsConnected bool `json:"isConnected" api:"required"`
	// Onboarding state of the accounting integration
	//
	// Any of "noConnection", "notStarted", "onboardingError", "finished",
	// "disconnecting".
	OnboardingStatus AccountingIntegrationOnboardingStatus `json:"onboardingStatus" api:"required"`
	// True when enriched sync is paused for this organization
	SyncPaused bool `json:"syncPaused" api:"required"`
	// Connected accounting platform, or null when disconnected
	//
	// Any of "quickbooks", "xero", "netsuite".
	AccountingPlatform AccountingIntegrationPlatform `json:"accountingPlatform" api:"nullable"`
	// The ledger a categorization should go to. `books` is Mercury Books.
	// `thirdPartyErp` is a connected ERP or an uploaded chart. Null means no active
	// ledger. A Books instance can exist while this is `thirdPartyErp`.
	//
	// Any of "books", "thirdPartyErp".
	ActiveGeneralLedger AccountingIntegrationResponseActiveGeneralLedger `json:"activeGeneralLedger" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AutoSyncCadence     respjson.Field
		AutoSyncEnabled     respjson.Field
		Connections         respjson.Field
		IsConnected         respjson.Field
		OnboardingStatus    respjson.Field
		SyncPaused          respjson.Field
		AccountingPlatform  respjson.Field
		ActiveGeneralLedger respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AccountingIntegrationResponse) RawJSON() string { return r.JSON.raw }
func (r *AccountingIntegrationResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The ledger a categorization should go to. `books` is Mercury Books.
// `thirdPartyErp` is a connected ERP or an uploaded chart. Null means no active
// ledger. A Books instance can exist while this is `thirdPartyErp`.
type AccountingIntegrationResponseActiveGeneralLedger string

const (
	AccountingIntegrationResponseActiveGeneralLedgerBooks         AccountingIntegrationResponseActiveGeneralLedger = "books"
	AccountingIntegrationResponseActiveGeneralLedgerThirdPartyErp AccountingIntegrationResponseActiveGeneralLedger = "thirdPartyErp"
)

// Transaction counts per Needs Review group on the Accounting page. The four
// review groups share a 1,000-row cap on mapped accounts; unmapped-account rows
// are counted separately (also capped at 1,000) and are not part of 'atCap'.
//
// @start@ and @end@ filter on posted time (created time until a transaction
// posts), like the Accounting page. @GET /api/v1/transactions@ filters @start@ and
// @end@ on created time, so with dates a @reviewGroup@ list can differ from these
// counts.
type AccountingNeedsReviewResponse struct {
	// True when the four review groups hit the 1,000-row cap
	AtCap bool `json:"atCap" api:"required"`
	// Missing a GL code or a required vendor or customer
	MissingCoding int64 `json:"missingCoding" api:"required"`
	// Fully coded, but a spend policy still requires a receipt or note
	MissingReceiptOrNote int64 `json:"missingReceiptOrNote" api:"required"`
	// Blocker-free, but coded by a user rule or AI or not eligible to mark ready
	NeedsReview int64 `json:"needsReview" api:"required"`
	// Coded by the similarity checker or set manually (no evaluation log) and
	// blocker-free
	ReadyToApprove int64 `json:"readyToApprove" api:"required"`
	// Needs Review rows on a Mercury account with no GL account mapping
	UnmappedAccountTransactions int64 `json:"unmappedAccountTransactions" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AtCap                       respjson.Field
		MissingCoding               respjson.Field
		MissingReceiptOrNote        respjson.Field
		NeedsReview                 respjson.Field
		ReadyToApprove              respjson.Field
		UnmappedAccountTransactions respjson.Field
		ExtraFields                 map[string]respjson.Field
		raw                         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AccountingNeedsReviewResponse) RawJSON() string { return r.JSON.raw }
func (r *AccountingNeedsReviewResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AccountingSyncErrorCategory string

const (
	AccountingSyncErrorCategoryPlatform AccountingSyncErrorCategory = "platform"
	AccountingSyncErrorCategoryRutter   AccountingSyncErrorCategory = "rutter"
	AccountingSyncErrorCategoryMercury  AccountingSyncErrorCategory = "mercury"
	AccountingSyncErrorCategoryUnknown  AccountingSyncErrorCategory = "unknown"
)

// One reason a sync failed, and how many transactions share it.
type AccountingSyncErrorGroup struct {
	// How many of the grouped transactions share this message and category
	Count int64 `json:"count" api:"required"`
	// The message shown on the transaction
	Message string `json:"message" api:"required"`
	// Where the failure came from. Null when the failure has no recorded category
	//
	// Any of "platform", "rutter", "mercury", "unknown".
	Category AccountingSyncErrorCategory `json:"category" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Count       respjson.Field
		Message     respjson.Field
		Category    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AccountingSyncErrorGroup) RawJSON() string { return r.JSON.raw }
func (r *AccountingSyncErrorGroup) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Sync failures grouped by the message a transaction already returns. Counts cover
// the newest 1,000 errored transactions.
type AccountingSyncErrorsResponse struct {
	// True when the newest 1,000 errored transactions were grouped
	AtCap bool `json:"atCap" api:"required"`
	// Largest count first. Ties break on the message, then the category
	Groups []AccountingSyncErrorGroup `json:"groups" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AtCap       respjson.Field
		Groups      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AccountingSyncErrorsResponse) RawJSON() string { return r.JSON.raw }
func (r *AccountingSyncErrorsResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A vendor from the organization's connected accounting integration. This is the
// ERP vendor, not a Mercury recipient.
type AccountingVendor struct {
	// ID for the vendor
	ID string `json:"id" api:"required" format:"uuid"`
	// Name of the vendor, as it appears in the accounting integration
	Name string `json:"name" api:"required"`
	// Link to this vendor in the accounting integration, when the integration sent one
	PlatformURL string `json:"platformUrl" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Name        respjson.Field
		PlatformURL respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AccountingVendor) RawJSON() string { return r.JSON.raw }
func (r *AccountingVendor) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A page of the organization's active vendors, ordered by name.
type AccountingVendorsResponse struct {
	// Cursors for fetching the next or previous page
	Page AccountingVendorsResponsePage `json:"page" api:"required"`
	// Vendors in the current page
	Vendors []AccountingVendor `json:"vendors" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Page        respjson.Field
		Vendors     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AccountingVendorsResponse) RawJSON() string { return r.JSON.raw }
func (r *AccountingVendorsResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Cursors for fetching the next or previous page
type AccountingVendorsResponsePage struct {
	// ID for the vendor
	NextPage string `json:"nextPage" format:"uuid"`
	// ID for the vendor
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
func (r AccountingVendorsResponsePage) RawJSON() string { return r.JSON.raw }
func (r *AccountingVendorsResponsePage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
