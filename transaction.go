// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package mercury

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"

	"github.com/MercuryTechnologies/mercury-go/internal/apijson"
	"github.com/MercuryTechnologies/mercury-go/internal/apiquery"
	"github.com/MercuryTechnologies/mercury-go/internal/requestconfig"
	"github.com/MercuryTechnologies/mercury-go/option"
	"github.com/MercuryTechnologies/mercury-go/packages/pagination"
	"github.com/MercuryTechnologies/mercury-go/packages/param"
	"github.com/MercuryTechnologies/mercury-go/packages/respjson"
)

// Manage transactions
//
// TransactionService contains methods and other services that help with
// interacting with the mercury API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewTransactionService] method instead.
type TransactionService struct {
	options []option.RequestOption
	// Manage transactions
	Attachments TransactionAttachmentService
}

// NewTransactionService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewTransactionService(opts ...option.RequestOption) (r TransactionService) {
	r = TransactionService{}
	r.options = opts
	r.Attachments = NewTransactionAttachmentService(opts...)
	return
}

// Update the note and/or category of an existing transaction. Use null values to
// clear existing data.
func (r *TransactionService) Update(ctx context.Context, transactionID string, body TransactionUpdateParams, opts ...option.RequestOption) (res *Transaction, err error) {
	opts = slices.Concat(r.options, opts)
	if transactionID == "" {
		err = errors.New("missing required transactionId parameter")
		return nil, err
	}
	path := fmt.Sprintf("transaction/%s", transactionID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, body, &res, opts...)
	return res, err
}

// Retrieve a paginated list of all transactions across all accounts: the bank
// transactions (such as ACH transfers, wires, and check deposits) and card
// transactions on the organization's checking, savings, and credit card accounts.
// Each transaction includes its amount, status, created date (createdAt), posted
// date (postedAt), and counterparty name (counterpartyName). This endpoint does
// not need Books. For treasury account transactions, use getTreasuryTransactions.
// Supports advanced filtering by date ranges, status, accountingStatus,
// reviewGroup, categories, uncategorized, and cursor-based pagination. Pass
// uncategorized=true to list transactions with no custom category (categoryId).
// That filter is not mercuryCategory and not a missing GL code. uncategorized=true
// can't be combined with categoryId. start and end filter created time. GET
// /accounting/needs-review filters those dates on posted time, so with dates a
// reviewGroup list can differ from those counts.
func (r *TransactionService) List(ctx context.Context, query TransactionListParams, opts ...option.RequestOption) (res *pagination.CursorIDTransactions[Transaction], err error) {
	var raw *http.Response
	opts = slices.Concat(r.options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "transactions"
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

// Retrieve a paginated list of all transactions across all accounts: the bank
// transactions (such as ACH transfers, wires, and check deposits) and card
// transactions on the organization's checking, savings, and credit card accounts.
// Each transaction includes its amount, status, created date (createdAt), posted
// date (postedAt), and counterparty name (counterpartyName). This endpoint does
// not need Books. For treasury account transactions, use getTreasuryTransactions.
// Supports advanced filtering by date ranges, status, accountingStatus,
// reviewGroup, categories, uncategorized, and cursor-based pagination. Pass
// uncategorized=true to list transactions with no custom category (categoryId).
// That filter is not mercuryCategory and not a missing GL code. uncategorized=true
// can't be combined with categoryId. start and end filter created time. GET
// /accounting/needs-review filters those dates on posted time, so with dates a
// reviewGroup list can differ from those counts.
func (r *TransactionService) ListAutoPaging(ctx context.Context, query TransactionListParams, opts ...option.RequestOption) *pagination.CursorIDTransactionsAutoPager[Transaction] {
	return pagination.NewCursorIDTransactionsAutoPager(r.List(ctx, query, opts...))
}

// Retrieve a single transaction by its ID. Returns full transaction details
// including attachments, check images, accounting status, what blocks marking it
// ready, how its GL code was applied, and related metadata.
func (r *TransactionService) Get(ctx context.Context, transactionID string, opts ...option.RequestOption) (res *Transaction, err error) {
	opts = slices.Concat(r.options, opts)
	if transactionID == "" {
		err = errors.New("missing required transactionId parameter")
		return nil, err
	}
	path := fmt.Sprintf("transaction/%s", transactionID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

type CurrencyExchangeInfo struct {
	ConvertedFromAmount   float64 `json:"convertedFromAmount" api:"required"`
	ConvertedFromCurrency string  `json:"convertedFromCurrency" api:"required"`
	ConvertedToAmount     float64 `json:"convertedToAmount" api:"required"`
	ConvertedToCurrency   string  `json:"convertedToCurrency" api:"required"`
	// Exchange rate goes from "from currency" to "to currency" (ie from currency \*
	// exchange rate = to currency)
	ExchangeRate  float64 `json:"exchangeRate" api:"required"`
	FeeAmount     float64 `json:"feeAmount" api:"required"`
	FeePercentage float64 `json:"feePercentage" api:"required"`
	// ID for this transaction
	FeeTransactionID string `json:"feeTransactionId" api:"nullable" format:"uuid"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ConvertedFromAmount   respjson.Field
		ConvertedFromCurrency respjson.Field
		ConvertedToAmount     respjson.Field
		ConvertedToCurrency   respjson.Field
		ExchangeRate          respjson.Field
		FeeAmount             respjson.Field
		FeePercentage         respjson.Field
		FeeTransactionID      respjson.Field
		ExtraFields           map[string]respjson.Field
		raw                   string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CurrencyExchangeInfo) RawJSON() string { return r.JSON.raw }
func (r *CurrencyExchangeInfo) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A GL code allocation on a transaction — a GL code name paired with the amount
// allocated to it. When a transaction is fully categorized, the amounts across all
// allocations sum to the transaction total.
type GlAllocation struct {
	// The amount allocated to this GL code
	Amount float64 `json:"amount" api:"required"`
	// The name of the GL code from the connected accounting integration
	GlCodeName string `json:"glCodeName" api:"required"`
	// ID for the class
	ClassID string `json:"classId" api:"nullable" format:"uuid"`
	// The name of the class from the connected accounting integration, if assigned
	ClassName string `json:"className" api:"nullable"`
	// ID for the department
	DepartmentID string `json:"departmentId" api:"nullable" format:"uuid"`
	// The name of the department from the connected accounting integration, if
	// assigned
	DepartmentName string `json:"departmentName" api:"nullable"`
	// Optional user-provided description for this allocation
	Description string `json:"description" api:"nullable"`
	// ID for the accounting organization GL code
	GlCodeID string `json:"glCodeId" api:"nullable" format:"uuid"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount         respjson.Field
		GlCodeName     respjson.Field
		ClassID        respjson.Field
		ClassName      respjson.Field
		DepartmentID   respjson.Field
		DepartmentName respjson.Field
		Description    respjson.Field
		GlCodeID       respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r GlAllocation) RawJSON() string { return r.JSON.raw }
func (r *GlAllocation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Merchant information for card transactions
type MerchantData struct {
	// Merchant ID for card transactions
	ID string `json:"id" api:"nullable"`
	// The transaction amount in the smallest unit of the merchant's currency (e.g.,
	// cents for USD/EUR, yen for JPY, fils for BHD). For debits this is negative, for
	// credits positive. Use 'merchantCurrency' to determine the appropriate decimal
	// scaling: most currencies use 2 decimal places (divide by 100), but JPY uses 0
	// (no division needed) and BHD/KWD/OMR use 3 (divide by 1000). This is useful for
	// international transactions where the merchant charges in a currency different
	// from the account currency. Nothing if not available.
	Amount int64 `json:"amount" api:"nullable"`
	// Mercury category for the merchant (e.g., "Restaurants", "Software")
	//
	// Any of "Other", "Advertising", "Airlines", "AlcoholAndBars",
	// "BooksAndNewspaper", "CarRental", "Charity", "Clothing", "Conferences",
	// "Education", "Electronics", "Entertainment", "FacilitiesExpenses", "Fees",
	// "FoodDelivery", "FuelAndGas", "Gambling", "GovernmentServices", "Grocery",
	// "GroundTransportation", "Insurance", "InternetAndTelephone", "Legal", "Lodging",
	// "Medical", "Memberships", "OfficeSupplies", "OtherTravel", "Parking",
	// "Political", "ProfessionalServices", "Restaurants", "Retail",
	// "RideshareAndTaxis", "Shipping", "Software", "Taxes", "Utilities",
	// "VehicleExpenses".
	Category MercuryCategory `json:"category" api:"nullable"`
	// 4-digit merchant category code (MCC) for card transactions
	CategoryCode string `json:"categoryCode" api:"nullable"`
	// ISO 4217 currency code of the merchant's currency (e.g., "EUR", "GBP", "JPY").
	// Nothing if not available.
	Currency string `json:"currency" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID           respjson.Field
		Amount       respjson.Field
		Category     respjson.Field
		CategoryCode respjson.Field
		Currency     respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MerchantData) RawJSON() string { return r.JSON.raw }
func (r *MerchantData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A Public API version of RelatedTransactionData.
type RelatedTransactionData struct {
	// ID for this transaction
	ID string `json:"id" api:"required" format:"uuid"`
	// ID for a Mercury account.
	AccountID string  `json:"accountId" api:"required" format:"uuid"`
	Amount    float64 `json:"amount" api:"required"`
	// Any of "ProvisionalCreditReversalToMerchantRefund",
	// "MerchantRefundToProvisionalCreditReversal", "MerchantRefundToFraudulentCharge",
	// "FraudulentChargeToMerchantRefund", "PaymentRefundToFailedPayment",
	// "FailedPaymentToPaymentRefund", "GiftCompensationToOriginalTransaction",
	// "FeePaymentToOriginalTransaction", "OriginalTransactionToFeePayment",
	// "FeePaymentToFeeRebate", "FeeRebateToFeePayment", "FeePaymentToFeeReversal",
	// "FeeReversalToFeePayment", "FeeRebateToFeeRebateReversal",
	// "FeeRebateReversalToFeeRebate", "TreasurySplitLiquidation",
	// "ProvisionalCreditToOriginalCharge", "OriginalChargeToProvisionalCredit",
	// "FeeAtmReimbursementToAtmTransaction", "AtmTransactionToFeeAtmReimbursement",
	// "AtmTransactionToAtmReimbursementReversal",
	// "AtmReimbursementReversalToAtmTransaction", "ReturnToOriginalTransaction",
	// "OriginalTransactionToReturn", "ProvisionalCreditToReversal",
	// "ReversalToProvisionalCredit", "MerchantRefundToOriginalCharge",
	// "OriginalChargeToMerchantRefund", "MercuryCreditToOriginalTransaction",
	// "OriginalTransactionToMercuryCredit".
	RelationKind RelatedTransactionDataRelationKind `json:"relationKind" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID           respjson.Field
		AccountID    respjson.Field
		Amount       respjson.Field
		RelationKind respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RelatedTransactionData) RawJSON() string { return r.JSON.raw }
func (r *RelatedTransactionData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RelatedTransactionDataRelationKind string

const (
	RelatedTransactionDataRelationKindProvisionalCreditReversalToMerchantRefund RelatedTransactionDataRelationKind = "ProvisionalCreditReversalToMerchantRefund"
	RelatedTransactionDataRelationKindMerchantRefundToProvisionalCreditReversal RelatedTransactionDataRelationKind = "MerchantRefundToProvisionalCreditReversal"
	RelatedTransactionDataRelationKindMerchantRefundToFraudulentCharge          RelatedTransactionDataRelationKind = "MerchantRefundToFraudulentCharge"
	RelatedTransactionDataRelationKindFraudulentChargeToMerchantRefund          RelatedTransactionDataRelationKind = "FraudulentChargeToMerchantRefund"
	RelatedTransactionDataRelationKindPaymentRefundToFailedPayment              RelatedTransactionDataRelationKind = "PaymentRefundToFailedPayment"
	RelatedTransactionDataRelationKindFailedPaymentToPaymentRefund              RelatedTransactionDataRelationKind = "FailedPaymentToPaymentRefund"
	RelatedTransactionDataRelationKindGiftCompensationToOriginalTransaction     RelatedTransactionDataRelationKind = "GiftCompensationToOriginalTransaction"
	RelatedTransactionDataRelationKindFeePaymentToOriginalTransaction           RelatedTransactionDataRelationKind = "FeePaymentToOriginalTransaction"
	RelatedTransactionDataRelationKindOriginalTransactionToFeePayment           RelatedTransactionDataRelationKind = "OriginalTransactionToFeePayment"
	RelatedTransactionDataRelationKindFeePaymentToFeeRebate                     RelatedTransactionDataRelationKind = "FeePaymentToFeeRebate"
	RelatedTransactionDataRelationKindFeeRebateToFeePayment                     RelatedTransactionDataRelationKind = "FeeRebateToFeePayment"
	RelatedTransactionDataRelationKindFeePaymentToFeeReversal                   RelatedTransactionDataRelationKind = "FeePaymentToFeeReversal"
	RelatedTransactionDataRelationKindFeeReversalToFeePayment                   RelatedTransactionDataRelationKind = "FeeReversalToFeePayment"
	RelatedTransactionDataRelationKindFeeRebateToFeeRebateReversal              RelatedTransactionDataRelationKind = "FeeRebateToFeeRebateReversal"
	RelatedTransactionDataRelationKindFeeRebateReversalToFeeRebate              RelatedTransactionDataRelationKind = "FeeRebateReversalToFeeRebate"
	RelatedTransactionDataRelationKindTreasurySplitLiquidation                  RelatedTransactionDataRelationKind = "TreasurySplitLiquidation"
	RelatedTransactionDataRelationKindProvisionalCreditToOriginalCharge         RelatedTransactionDataRelationKind = "ProvisionalCreditToOriginalCharge"
	RelatedTransactionDataRelationKindOriginalChargeToProvisionalCredit         RelatedTransactionDataRelationKind = "OriginalChargeToProvisionalCredit"
	RelatedTransactionDataRelationKindFeeAtmReimbursementToAtmTransaction       RelatedTransactionDataRelationKind = "FeeAtmReimbursementToAtmTransaction"
	RelatedTransactionDataRelationKindAtmTransactionToFeeAtmReimbursement       RelatedTransactionDataRelationKind = "AtmTransactionToFeeAtmReimbursement"
	RelatedTransactionDataRelationKindAtmTransactionToAtmReimbursementReversal  RelatedTransactionDataRelationKind = "AtmTransactionToAtmReimbursementReversal"
	RelatedTransactionDataRelationKindAtmReimbursementReversalToAtmTransaction  RelatedTransactionDataRelationKind = "AtmReimbursementReversalToAtmTransaction"
	RelatedTransactionDataRelationKindReturnToOriginalTransaction               RelatedTransactionDataRelationKind = "ReturnToOriginalTransaction"
	RelatedTransactionDataRelationKindOriginalTransactionToReturn               RelatedTransactionDataRelationKind = "OriginalTransactionToReturn"
	RelatedTransactionDataRelationKindProvisionalCreditToReversal               RelatedTransactionDataRelationKind = "ProvisionalCreditToReversal"
	RelatedTransactionDataRelationKindReversalToProvisionalCredit               RelatedTransactionDataRelationKind = "ReversalToProvisionalCredit"
	RelatedTransactionDataRelationKindMerchantRefundToOriginalCharge            RelatedTransactionDataRelationKind = "MerchantRefundToOriginalCharge"
	RelatedTransactionDataRelationKindOriginalChargeToMerchantRefund            RelatedTransactionDataRelationKind = "OriginalChargeToMerchantRefund"
	RelatedTransactionDataRelationKindMercuryCreditToOriginalTransaction        RelatedTransactionDataRelationKind = "MercuryCreditToOriginalTransaction"
	RelatedTransactionDataRelationKindOriginalTransactionToMercuryCredit        RelatedTransactionDataRelationKind = "OriginalTransactionToMercuryCredit"
)

type Transaction struct {
	// ID for this transaction
	ID string `json:"id" api:"required" format:"uuid"`
	// ID for a Mercury account.
	AccountID                  string                  `json:"accountId" api:"required" format:"uuid"`
	Amount                     float64                 `json:"amount" api:"required"`
	Attachments                []TransactionAttachment `json:"attachments" api:"required"`
	CompliantWithReceiptPolicy bool                    `json:"compliantWithReceiptPolicy" api:"required"`
	// ID for a Mercury account.
	CounterpartyID        string `json:"counterpartyId" api:"required" format:"uuid"`
	CounterpartyName      string `json:"counterpartyName" api:"required"`
	CreatedAt             string `json:"createdAt" api:"required" format:"yyyy-mm-ddThh:MM:ssZ"`
	DashboardLink         string `json:"dashboardLink" api:"required"`
	EstimatedDeliveryDate string `json:"estimatedDeliveryDate" api:"required" format:"yyyy-mm-ddThh:MM:ssZ"`
	// GL code allocations assigned to this transaction via a connected accounting
	// software integration (e.g. QuickBooks, Xero, NetSuite). Each allocation has a GL
	// code name and the amount allocated to it; amounts sum to the transaction total
	// when the transaction is fully categorized. Empty if no GL codes have been
	// assigned. Distinct from Mercury custom categories (see transactionCategoryData).
	GlAllocations       []GlAllocation `json:"glAllocations" api:"required"`
	HasGeneratedReceipt bool           `json:"hasGeneratedReceipt" api:"required"`
	// Any of "externalTransfer", "internalTransfer", "outgoingPayment",
	// "creditCardCredit", "creditCardTransaction", "debitCardCredit",
	// "debitCardTransaction", "cardInternationalTransactionFee",
	// "cardInternationalTransactionFeeRebate",
	// "cardInternationalTransactionFeeReversal",
	// "cardInternationalTransactionFeeRebateReversal", "incomingDomesticWire",
	// "checkDeposit", "incomingInternationalWire", "treasuryTransfer",
	// "currencyCloudReturn", "wireFee", "personalBankingSubscriptionFee",
	// "billingEngineSubscriptionFee", "expenseReimbursement", "exogenousWireDrawdown",
	// "interestPayment", "other".
	Kind                TransactionKind          `json:"kind" api:"required"`
	RelatedTransactions []RelatedTransactionData `json:"relatedTransactions" api:"required"`
	// Any of "pending", "sent", "cancelled", "failed", "reversed", "blocked".
	Status TransactionStatus `json:"status" api:"required"`
	// A transaction's accounting review and sync status, for the accounting
	// integration connected to the organization (e.g. QuickBooks, Xero, NetSuite).
	AccountingStatus TransactionAccountingStatus `json:"accountingStatus" api:"nullable"`
	BankDescription  string                      `json:"bankDescription" api:"nullable"`
	// Id of the card behind this transaction, present on card payments and refunds
	// (debit or credit); null otherwise, including for card-related fee transactions.
	// Fetch the card's details (kind, cardholder, last four, etc.) via the Cards API
	// (`GET /cards/{cardId}`). Supersedes the kind-specific
	// `details.creditCardInfo.id` / `details.debitCardInfo.id`.
	CardID string `json:"cardId" api:"nullable" format:"uuid"`
	// Represents an expense category for transaction classification.
	CategoryData CategoryData `json:"categoryData" api:"nullable"`
	// Present for check deposits and mailed checks; Nothing otherwise.
	CheckNumber          string `json:"checkNumber" api:"nullable"`
	CounterpartyNickname string `json:"counterpartyNickname" api:"nullable"`
	// ID for the credit statement period
	CreditAccountPeriodID string                `json:"creditAccountPeriodId" api:"nullable" format:"uuid"`
	CurrencyExchangeInfo  CurrencyExchangeInfo  `json:"currencyExchangeInfo" api:"nullable"`
	Details               TransactionMethodData `json:"details" api:"nullable"`
	ExternalMemo          string                `json:"externalMemo" api:"nullable"`
	FailedAt              string                `json:"failedAt" api:"nullable" format:"yyyy-mm-ddThh:MM:ssZ"`
	// ID for this transaction
	FeeID string `json:"feeId" api:"nullable" format:"uuid"`
	// Deprecated: use transactionGlAllocations instead. This field does not reflect GL
	// codes assigned via Mercury auto-categorization rules. Preserved for backwards
	// compatibility.
	GeneralLedgerCodeName string `json:"generalLedgerCodeName" api:"nullable"`
	// likely or suggested. Only present when glCodeSource is mercurySuggestion. If you
	// say how sure Mercury was, use this word, never a number, percentage, or score.
	// Null for manual codes and user rules, and unless the caller can read accounting
	// fields.
	//
	// Any of "likely", "suggested".
	GlCodeConfidence TransactionGlCodeConfidence `json:"glCodeConfidence" api:"nullable"`
	// The id recorded for the user rule that applied the GL code. Only present when
	// glCodeSource is userRule. Name a rule only when this id matches that rule's id.
	// The rule may since have been changed or deleted, so an id can match no current
	// rule. Null unless the caller can read accounting fields.
	GlCodeRuleID string `json:"glCodeRuleId" api:"nullable" format:"uuid"`
	// ID for this transaction
	GlCodeSimilarTransactionID string `json:"glCodeSimilarTransactionId" api:"nullable" format:"uuid"`
	// How the GL code was applied. Null when the transaction has no GL code, and
	// unless the caller can read accounting fields. When it is mercurySuggestion and
	// glCodeSimilarTransactionId is null, describe the code as "Suggested by Mercury"
	// and do not give a reason for it.
	//
	// Any of "manual", "userRule", "mercurySuggestion".
	GlCodeSource TransactionGlCodeSource `json:"glCodeSource" api:"nullable"`
	// Merchant information for card transactions
	Merchant MerchantData `json:"merchant" api:"nullable"`
	// Any of "Other", "Advertising", "Airlines", "AlcoholAndBars",
	// "BooksAndNewspaper", "CarRental", "Charity", "Clothing", "Conferences",
	// "Education", "Electronics", "Entertainment", "FacilitiesExpenses", "Fees",
	// "FoodDelivery", "FuelAndGas", "Gambling", "GovernmentServices", "Grocery",
	// "GroundTransportation", "Insurance", "InternetAndTelephone", "Legal", "Lodging",
	// "Medical", "Memberships", "OfficeSupplies", "OtherTravel", "Parking",
	// "Political", "ProfessionalServices", "Restaurants", "Retail",
	// "RideshareAndTaxis", "Shipping", "Software", "Taxes", "Utilities",
	// "VehicleExpenses".
	MercuryCategory  MercuryCategory `json:"mercuryCategory" api:"nullable"`
	Note             string          `json:"note" api:"nullable"`
	PostedAt         string          `json:"postedAt" api:"nullable" format:"yyyy-mm-ddThh:MM:ssZ"`
	ReasonForFailure string          `json:"reasonForFailure" api:"nullable"`
	RequestID        string          `json:"requestId" api:"nullable"`
	// Present for transactions that have tracking numbers (e.g., RTP, ACH, wires);
	// Nothing otherwise.
	TrackingNumber string `json:"trackingNumber" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                         respjson.Field
		AccountID                  respjson.Field
		Amount                     respjson.Field
		Attachments                respjson.Field
		CompliantWithReceiptPolicy respjson.Field
		CounterpartyID             respjson.Field
		CounterpartyName           respjson.Field
		CreatedAt                  respjson.Field
		DashboardLink              respjson.Field
		EstimatedDeliveryDate      respjson.Field
		GlAllocations              respjson.Field
		HasGeneratedReceipt        respjson.Field
		Kind                       respjson.Field
		RelatedTransactions        respjson.Field
		Status                     respjson.Field
		AccountingStatus           respjson.Field
		BankDescription            respjson.Field
		CardID                     respjson.Field
		CategoryData               respjson.Field
		CheckNumber                respjson.Field
		CounterpartyNickname       respjson.Field
		CreditAccountPeriodID      respjson.Field
		CurrencyExchangeInfo       respjson.Field
		Details                    respjson.Field
		ExternalMemo               respjson.Field
		FailedAt                   respjson.Field
		FeeID                      respjson.Field
		GeneralLedgerCodeName      respjson.Field
		GlCodeConfidence           respjson.Field
		GlCodeRuleID               respjson.Field
		GlCodeSimilarTransactionID respjson.Field
		GlCodeSource               respjson.Field
		Merchant                   respjson.Field
		MercuryCategory            respjson.Field
		Note                       respjson.Field
		PostedAt                   respjson.Field
		ReasonForFailure           respjson.Field
		RequestID                  respjson.Field
		TrackingNumber             respjson.Field
		ExtraFields                map[string]respjson.Field
		raw                        string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r Transaction) RawJSON() string { return r.JSON.raw }
func (r *Transaction) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A transaction's accounting review and sync status, for the accounting
// integration connected to the organization (e.g. QuickBooks, Xero, NetSuite).
type TransactionAccountingStatus struct {
	// Current review and sync status of the transaction. pending: not reviewed or
	// synced yet, including transactions with no accounting activity that can still
	// sync. reviewed: marked as reviewed and ready to sync. syncing: a sync has
	// started but not finished. synced: synced successfully. errored: the sync failed.
	// excluded: excluded from accounting sync. unsyncable: not reviewed or synced, and
	// Mercury can never sync it, such as a credit card payoff (which the integration
	// matches through its bank feed). When more than one applies, the first of
	// excluded, errored, synced, syncing and reviewed wins.
	//
	// Any of "pending", "reviewed", "syncing", "synced", "errored", "excluded",
	// "unsyncable".
	Status string `json:"status" api:"required"`
	// Where the sync failure came from. platform means the accounting platform
	// rejected it, rutter means the sync provider reported it, mercury means an
	// internal error, and unknown means it was not classified. Null unless the status
	// is errored and the caller can read accounting fields.
	//
	// Any of "platform", "rutter", "mercury", "unknown".
	ErrorCategory AccountingSyncErrorCategory `json:"errorCategory" api:"nullable"`
	// When the sync of the transaction to the accounting integration failed. Null if
	// it has not failed.
	ErroredAt string `json:"erroredAt" api:"nullable" format:"yyyy-mm-ddThh:MM:ssZ"`
	// Why the sync failed. A platform error starts with the platform's own message,
	// the same words the Accounting page shows. When that message names an account id
	// and the id matches a GL account in this organization, a following sentence names
	// the account. "the bank account mapped to" means the Mercury account mapping.
	// Send the customer to account mapping settings. Changing the GL code on the
	// transaction does not fix that. "a GL code" means the GL code. The customer fixes
	// that on the transaction. When that message names a Names element id and the id
	// matches a vendor or customer synced for this organization, a following sentence
	// names that record. "a vendor" or "a customer" means it is missing from
	// QuickBooks or the connection needs reconnecting. Check that vendor or customer
	// on the transaction. Any other failure uses a generic unexpected-error sentence,
	// and the stored provider message stays off. Null unless the status is errored and
	// the caller can read accounting fields.
	ErrorMessage string `json:"errorMessage" api:"nullable"`
	// When the transaction was excluded from accounting sync. Null if it is not
	// excluded.
	ExcludedAt string `json:"excludedAt" api:"nullable" format:"yyyy-mm-ddThh:MM:ssZ"`
	// What the Accounting page says is missing before the transaction can be marked
	// ready. Null unless the caller can read accounting fields. An empty list does not
	// mean the transaction can be marked ready. The check only runs for a row that can
	// still be coded.
	//
	// Any of "missingGlCode", "inactiveGlCode", "missingCounterparty".
	MarkReadyBlockers []string `json:"markReadyBlockers" api:"nullable"`
	// True when a missing GL account mapping on the Mercury account stops this
	// transaction from being coded. False for rows that are already synced, excluded,
	// or not categorizable, even on an unmapped account. Null unless the caller can
	// read accounting fields.
	MissingGlAccountMapping bool `json:"missingGlAccountMapping" api:"nullable"`
	// Link to this transaction in the accounting integration, when it has synced and
	// the integration sent one. Null unless the caller can read accounting fields.
	PlatformURL string `json:"platformUrl" api:"nullable"`
	// When the transaction was last marked as reviewed. Null if it has not been
	// reviewed.
	ReviewedAt string `json:"reviewedAt" api:"nullable" format:"yyyy-mm-ddThh:MM:ssZ"`
	// When the transaction finished syncing to the accounting integration
	// successfully. Null if it has not finished syncing.
	SyncedAt string `json:"syncedAt" api:"nullable" format:"yyyy-mm-ddThh:MM:ssZ"`
	// When a sync of the transaction to the accounting integration was started. This
	// is the start of the sync, not its completion (see syncedAt). Null if no sync has
	// been started.
	SyncStartedAt string `json:"syncStartedAt" api:"nullable" format:"yyyy-mm-ddThh:MM:ssZ"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status                  respjson.Field
		ErrorCategory           respjson.Field
		ErroredAt               respjson.Field
		ErrorMessage            respjson.Field
		ExcludedAt              respjson.Field
		MarkReadyBlockers       respjson.Field
		MissingGlAccountMapping respjson.Field
		PlatformURL             respjson.Field
		ReviewedAt              respjson.Field
		SyncedAt                respjson.Field
		SyncStartedAt           respjson.Field
		ExtraFields             map[string]respjson.Field
		raw                     string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TransactionAccountingStatus) RawJSON() string { return r.JSON.raw }
func (r *TransactionAccountingStatus) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// likely or suggested. Only present when glCodeSource is mercurySuggestion. If you
// say how sure Mercury was, use this word, never a number, percentage, or score.
// Null for manual codes and user rules, and unless the caller can read accounting
// fields.
type TransactionGlCodeConfidence string

const (
	TransactionGlCodeConfidenceLikely    TransactionGlCodeConfidence = "likely"
	TransactionGlCodeConfidenceSuggested TransactionGlCodeConfidence = "suggested"
)

// How the GL code was applied. Null when the transaction has no GL code, and
// unless the caller can read accounting fields. When it is mercurySuggestion and
// glCodeSimilarTransactionId is null, describe the code as "Suggested by Mercury"
// and do not give a reason for it.
type TransactionGlCodeSource string

const (
	TransactionGlCodeSourceManual            TransactionGlCodeSource = "manual"
	TransactionGlCodeSourceUserRule          TransactionGlCodeSource = "userRule"
	TransactionGlCodeSourceMercurySuggestion TransactionGlCodeSource = "mercurySuggestion"
)

type TransactionMethodData struct {
	Address                      AddressData                         `json:"address" api:"nullable"`
	CreditCardInfo               TransactionMethodDataCreditCardInfo `json:"creditCardInfo" api:"nullable"`
	DebitCardInfo                TransactionMethodDataDebitCardInfo  `json:"debitCardInfo" api:"nullable"`
	DomesticWireRoutingInfo      DomesticWireRoutingInfo             `json:"domesticWireRoutingInfo" api:"nullable"`
	ElectronicRoutingInfo        ElectronicRoutingInfo               `json:"electronicRoutingInfo" api:"nullable"`
	InternationalWireRoutingInfo InternationalWireRoutingInfo        `json:"internationalWireRoutingInfo" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Address                      respjson.Field
		CreditCardInfo               respjson.Field
		DebitCardInfo                respjson.Field
		DomesticWireRoutingInfo      respjson.Field
		ElectronicRoutingInfo        respjson.Field
		InternationalWireRoutingInfo respjson.Field
		ExtraFields                  map[string]respjson.Field
		raw                          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TransactionMethodData) RawJSON() string { return r.JSON.raw }
func (r *TransactionMethodData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TransactionMethodDataCreditCardInfo struct {
	// Superseded by the flat `transaction.cardId`, which identifies the card on any
	// card payment or refund without branching on debit vs credit. Retained for
	// backwards compatibility; a formal (OpenAPI-level) deprecation will follow in a
	// separate change.
	ID            string `json:"id" api:"required" format:"uuid"`
	PaymentMethod string `json:"paymentMethod" api:"required"`
	Email         string `json:"email" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID            respjson.Field
		PaymentMethod respjson.Field
		Email         respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TransactionMethodDataCreditCardInfo) RawJSON() string { return r.JSON.raw }
func (r *TransactionMethodDataCreditCardInfo) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TransactionMethodDataDebitCardInfo struct {
	// Superseded by the flat `transaction.cardId`, which identifies the card on any
	// card payment or refund without branching on debit vs credit. Retained for
	// backwards compatibility; a formal (OpenAPI-level) deprecation will follow in a
	// separate change.
	ID string `json:"id" api:"required" format:"uuid"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TransactionMethodDataDebitCardInfo) RawJSON() string { return r.JSON.raw }
func (r *TransactionMethodDataDebitCardInfo) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TransactionUpdateParams struct {
	// Category update action. Omit field to keep current category, send null to clear
	// category, send an ID to set category.
	CategoryID param.Opt[string] `json:"categoryId,omitzero" format:"uuid"`
	// Note update action. Omit field to keep current note, send null or empty string
	// to clear note, send text to set note.
	Note param.Opt[string] `json:"note,omitzero"`
	paramObj
}

func (r TransactionUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow TransactionUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TransactionUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TransactionListParams struct {
	// UUID of a custom category. Can be returned from /categories endpoint.
	CategoryID param.Opt[string] `query:"categoryId,omitzero" json:"-"`
	// Latest createdAt date to filter for. If it’s not provided, it defaults to
	// current day. Format: YYYY-MM-DD or an ISO 8601 timestamp with Z or a numeric
	// timezone offset such as -05:00 (URL-encode + as %2B in query strings). Please
	// note that your Mercury transactions on your Dashboard might have their postedAt
	// date displayed, as opposed to createdAt
	End param.Opt[string] `query:"end,omitzero" json:"-"`
	// The ID of the transaction to end the page before (exclusive). When provided,
	// results will end just before this ID and work backwards. Use this for reverse
	// pagination or to retrieve previous pages. Cannot be combined with start_after.
	EndBefore param.Opt[string] `query:"end_before,omitzero" format:"uuid" json:"-"`
	// Maximum number of results to return. Allowed range: 1 to 1000. Defaults to 1000
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// Latest postedAt date to filter for. Format: YYYY-MM-DD or an ISO 8601 timestamp
	// with Z or a numeric timezone offset such as -05:00 (URL-encode + as %2B in query
	// strings).
	PostedEnd param.Opt[string] `query:"postedEnd,omitzero" json:"-"`
	// Earliest postedAt date to filter for. Format: YYYY-MM-DD or an ISO 8601
	// timestamp with Z or a numeric timezone offset such as -05:00 (URL-encode + as
	// %2B in query strings).
	PostedStart param.Opt[string] `query:"postedStart,omitzero" json:"-"`
	// Search term to look for in transaction descriptions, notes, recipient memos, and
	// counterparty names.
	Search param.Opt[string] `query:"search,omitzero" json:"-"`
	// Earliest createdAt date to filter for. If not provided, it defaults to the date
	// of your first transaction. Format: YYYY-MM-DD or an ISO 8601 timestamp with Z or
	// a numeric timezone offset such as -05:00 (URL-encode + as %2B in query strings).
	// Please note that your Mercury transactions on your Dashboard might have their
	// postedAt date displayed, as opposed to createdAt
	Start param.Opt[string] `query:"start,omitzero" json:"-"`
	// The ID of the transaction to start the page after (exclusive). When provided,
	// results will begin with the transaction immediately following this ID. Use this
	// for standard forward pagination to get the next page of results. Cannot be
	// combined with end_before.
	StartAfter param.Opt[string] `query:"start_after,omitzero" format:"uuid" json:"-"`
	// The ID of the resource to start the page at (inclusive). When provided, results
	// will begin with and include the resource with this ID. Use this to retrieve a
	// specific page when you know the exact starting point. Cannot be combined with
	// start_after or end_before.
	StartAt param.Opt[string] `query:"start_at,omitzero" json:"-"`
	// true keeps transactions with no custom category (categoryId). false keeps
	// transactions that have one. Omit it to apply no filter. uncategorized=true can't
	// be combined with categoryId. With uncategorized=false, categoryId still applies.
	// This is the custom category, not mercuryCategory and not a GL code.
	Uncategorized param.Opt[bool] `query:"uncategorized,omitzero" json:"-"`
	AccountID     []string        `query:"accountId,omitzero" format:"uuid" json:"-"`
	// Any of "pending", "reviewed", "syncing", "synced", "errored", "excluded",
	// "unsyncable".
	AccountingStatus []string `query:"accountingStatus,omitzero" json:"-"`
	CardID           []string `query:"cardId,omitzero" json:"-"`
	// Name of mercuryCategory you want to filter on. Merchant Type in the UI.
	//
	// Any of "Other", "Advertising", "Airlines", "AlcoholAndBars",
	// "BooksAndNewspaper", "CarRental", "Charity", "Clothing", "Conferences",
	// "Education", "Electronics", "Entertainment", "FacilitiesExpenses", "Fees",
	// "FoodDelivery", "FuelAndGas", "Gambling", "GovernmentServices", "Grocery",
	// "GroundTransportation", "Insurance", "InternetAndTelephone", "Legal", "Lodging",
	// "Medical", "Memberships", "OfficeSupplies", "OtherTravel", "Parking",
	// "Political", "ProfessionalServices", "Restaurants", "Retail",
	// "RideshareAndTaxis", "Shipping", "Software", "Taxes", "Utilities",
	// "VehicleExpenses".
	MercuryCategory TransactionListParamsMercuryCategory `query:"mercuryCategory,omitzero" json:"-"`
	// Sort order. Can be 'asc' or 'desc'. Defaults to 'asc'
	//
	// Any of "asc", "desc".
	Order TransactionListParamsOrder `query:"order,omitzero" json:"-"`
	// Needs Review group to list. One of readyToApprove, needsReview, missingCoding,
	// or missingReceiptOrNote, the same names GET /accounting/needs-review counts.
	// Combine it only with accountingStatus=pending. start and end on this list filter
	// created time. The needs-review counts filter start and end on posted time, which
	// is created time until a transaction posts, so with dates the list and the counts
	// can differ.
	//
	// Any of "readyToApprove", "needsReview", "missingCoding", "missingReceiptOrNote".
	ReviewGroup TransactionListParamsReviewGroup `query:"reviewGroup,omitzero" json:"-"`
	// Any of "pending", "sent", "cancelled", "failed", "reversed", "blocked".
	Status []string `query:"status,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [TransactionListParams]'s query parameters as `url.Values`.
func (r TransactionListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Name of mercuryCategory you want to filter on. Merchant Type in the UI.
type TransactionListParamsMercuryCategory string

const (
	TransactionListParamsMercuryCategoryOther                TransactionListParamsMercuryCategory = "Other"
	TransactionListParamsMercuryCategoryAdvertising          TransactionListParamsMercuryCategory = "Advertising"
	TransactionListParamsMercuryCategoryAirlines             TransactionListParamsMercuryCategory = "Airlines"
	TransactionListParamsMercuryCategoryAlcoholAndBars       TransactionListParamsMercuryCategory = "AlcoholAndBars"
	TransactionListParamsMercuryCategoryBooksAndNewspaper    TransactionListParamsMercuryCategory = "BooksAndNewspaper"
	TransactionListParamsMercuryCategoryCarRental            TransactionListParamsMercuryCategory = "CarRental"
	TransactionListParamsMercuryCategoryCharity              TransactionListParamsMercuryCategory = "Charity"
	TransactionListParamsMercuryCategoryClothing             TransactionListParamsMercuryCategory = "Clothing"
	TransactionListParamsMercuryCategoryConferences          TransactionListParamsMercuryCategory = "Conferences"
	TransactionListParamsMercuryCategoryEducation            TransactionListParamsMercuryCategory = "Education"
	TransactionListParamsMercuryCategoryElectronics          TransactionListParamsMercuryCategory = "Electronics"
	TransactionListParamsMercuryCategoryEntertainment        TransactionListParamsMercuryCategory = "Entertainment"
	TransactionListParamsMercuryCategoryFacilitiesExpenses   TransactionListParamsMercuryCategory = "FacilitiesExpenses"
	TransactionListParamsMercuryCategoryFees                 TransactionListParamsMercuryCategory = "Fees"
	TransactionListParamsMercuryCategoryFoodDelivery         TransactionListParamsMercuryCategory = "FoodDelivery"
	TransactionListParamsMercuryCategoryFuelAndGas           TransactionListParamsMercuryCategory = "FuelAndGas"
	TransactionListParamsMercuryCategoryGambling             TransactionListParamsMercuryCategory = "Gambling"
	TransactionListParamsMercuryCategoryGovernmentServices   TransactionListParamsMercuryCategory = "GovernmentServices"
	TransactionListParamsMercuryCategoryGrocery              TransactionListParamsMercuryCategory = "Grocery"
	TransactionListParamsMercuryCategoryGroundTransportation TransactionListParamsMercuryCategory = "GroundTransportation"
	TransactionListParamsMercuryCategoryInsurance            TransactionListParamsMercuryCategory = "Insurance"
	TransactionListParamsMercuryCategoryInternetAndTelephone TransactionListParamsMercuryCategory = "InternetAndTelephone"
	TransactionListParamsMercuryCategoryLegal                TransactionListParamsMercuryCategory = "Legal"
	TransactionListParamsMercuryCategoryLodging              TransactionListParamsMercuryCategory = "Lodging"
	TransactionListParamsMercuryCategoryMedical              TransactionListParamsMercuryCategory = "Medical"
	TransactionListParamsMercuryCategoryMemberships          TransactionListParamsMercuryCategory = "Memberships"
	TransactionListParamsMercuryCategoryOfficeSupplies       TransactionListParamsMercuryCategory = "OfficeSupplies"
	TransactionListParamsMercuryCategoryOtherTravel          TransactionListParamsMercuryCategory = "OtherTravel"
	TransactionListParamsMercuryCategoryParking              TransactionListParamsMercuryCategory = "Parking"
	TransactionListParamsMercuryCategoryPolitical            TransactionListParamsMercuryCategory = "Political"
	TransactionListParamsMercuryCategoryProfessionalServices TransactionListParamsMercuryCategory = "ProfessionalServices"
	TransactionListParamsMercuryCategoryRestaurants          TransactionListParamsMercuryCategory = "Restaurants"
	TransactionListParamsMercuryCategoryRetail               TransactionListParamsMercuryCategory = "Retail"
	TransactionListParamsMercuryCategoryRideshareAndTaxis    TransactionListParamsMercuryCategory = "RideshareAndTaxis"
	TransactionListParamsMercuryCategoryShipping             TransactionListParamsMercuryCategory = "Shipping"
	TransactionListParamsMercuryCategorySoftware             TransactionListParamsMercuryCategory = "Software"
	TransactionListParamsMercuryCategoryTaxes                TransactionListParamsMercuryCategory = "Taxes"
	TransactionListParamsMercuryCategoryUtilities            TransactionListParamsMercuryCategory = "Utilities"
	TransactionListParamsMercuryCategoryVehicleExpenses      TransactionListParamsMercuryCategory = "VehicleExpenses"
)

// Sort order. Can be 'asc' or 'desc'. Defaults to 'asc'
type TransactionListParamsOrder string

const (
	TransactionListParamsOrderAsc  TransactionListParamsOrder = "asc"
	TransactionListParamsOrderDesc TransactionListParamsOrder = "desc"
)

// Needs Review group to list. One of readyToApprove, needsReview, missingCoding,
// or missingReceiptOrNote, the same names GET /accounting/needs-review counts.
// Combine it only with accountingStatus=pending. start and end on this list filter
// created time. The needs-review counts filter start and end on posted time, which
// is created time until a transaction posts, so with dates the list and the counts
// can differ.
type TransactionListParamsReviewGroup string

const (
	TransactionListParamsReviewGroupReadyToApprove       TransactionListParamsReviewGroup = "readyToApprove"
	TransactionListParamsReviewGroupNeedsReview          TransactionListParamsReviewGroup = "needsReview"
	TransactionListParamsReviewGroupMissingCoding        TransactionListParamsReviewGroup = "missingCoding"
	TransactionListParamsReviewGroupMissingReceiptOrNote TransactionListParamsReviewGroup = "missingReceiptOrNote"
)
