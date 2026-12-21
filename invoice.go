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
	"time"

	"github.com/MercuryTechnologies/mercury-go/internal/apijson"
	"github.com/MercuryTechnologies/mercury-go/internal/apiquery"
	"github.com/MercuryTechnologies/mercury-go/internal/requestconfig"
	"github.com/MercuryTechnologies/mercury-go/option"
	"github.com/MercuryTechnologies/mercury-go/packages/pagination"
	"github.com/MercuryTechnologies/mercury-go/packages/param"
	"github.com/MercuryTechnologies/mercury-go/packages/respjson"
)

// Manage invoices
//
// InvoiceService contains methods and other services that help with interacting
// with the mercury API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewInvoiceService] method instead.
type InvoiceService struct {
	options []option.RequestOption
	// Manage invoices
	Attachments InvoiceAttachmentService
}

// NewInvoiceService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewInvoiceService(opts ...option.RequestOption) (r InvoiceService) {
	r = InvoiceService{}
	r.options = opts
	r.Attachments = NewInvoiceAttachmentService(opts...)
	return
}

// Create a new invoice for the organization
func (r *InvoiceService) New(ctx context.Context, body InvoiceNewParams, opts ...option.RequestOption) (res *Invoice, err error) {
	opts = slices.Concat(r.options, opts)
	path := "ar/invoices"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Update an existing invoice
func (r *InvoiceService) Update(ctx context.Context, invoiceID string, body InvoiceUpdateParams, opts ...option.RequestOption) (res *Invoice, err error) {
	opts = slices.Concat(r.options, opts)
	if invoiceID == "" {
		err = errors.New("missing required invoiceId parameter")
		return nil, err
	}
	path := fmt.Sprintf("ar/invoices/%s", invoiceID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Retrieve a paginated list of invoices. Supports cursor-based pagination with
// limit, order, start_after, and end_before query parameters.
func (r *InvoiceService) List(ctx context.Context, query InvoiceListParams, opts ...option.RequestOption) (res *pagination.CursorIDArInvoices[InvoiceListResponse], err error) {
	var raw *http.Response
	opts = slices.Concat(r.options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "ar/invoices"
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

// Retrieve a paginated list of invoices. Supports cursor-based pagination with
// limit, order, start_after, and end_before query parameters.
func (r *InvoiceService) ListAutoPaging(ctx context.Context, query InvoiceListParams, opts ...option.RequestOption) *pagination.CursorIDArInvoicesAutoPager[InvoiceListResponse] {
	return pagination.NewCursorIDArInvoicesAutoPager(r.List(ctx, query, opts...))
}

// Cancel an invoice. This action cannot be undone.
func (r *InvoiceService) Cancel(ctx context.Context, invoiceID string, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if invoiceID == "" {
		err = errors.New("missing required invoiceId parameter")
		return err
	}
	path := fmt.Sprintf("ar/invoices/%s/cancel", invoiceID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, nil, opts...)
	return err
}

// Downloads a PDF file for the specified invoice. The response includes a
// Content-Disposition header set to 'attachment' with the filename.
func (r *InvoiceService) Download(ctx context.Context, invoiceID string, opts ...option.RequestOption) (res *http.Response, err error) {
	opts = slices.Concat(r.options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "application/pdf")}, opts...)
	if invoiceID == "" {
		err = errors.New("missing required invoiceId parameter")
		return nil, err
	}
	path := fmt.Sprintf("ar/invoices/%s/pdf", invoiceID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Retrieve details of an invoice by its ID
func (r *InvoiceService) Get(ctx context.Context, invoiceID string, opts ...option.RequestOption) (res *Invoice, err error) {
	opts = slices.Concat(r.options, opts)
	if invoiceID == "" {
		err = errors.New("missing required invoiceId parameter")
		return nil, err
	}
	path := fmt.Sprintf("ar/invoices/%s", invoiceID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Retrieve the payments applied to an invoice, oldest first. Each payment shows
// the amount, the date it was applied, and where the money came from: a Mercury
// transaction, a card payment, or a payment received outside Mercury.
func (r *InvoiceService) GetPayments(ctx context.Context, invoiceID string, opts ...option.RequestOption) (res *InvoiceGetPaymentsResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if invoiceID == "" {
		err = errors.New("missing required invoiceId parameter")
		return nil, err
	}
	path := fmt.Sprintf("ar/invoices/%s/payments", invoiceID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// The response type for an invoice in the api.
type Invoice struct {
	// ID for the invoice.
	ID string `json:"id" api:"required" format:"uuid"`
	// Whether or not the invoice can be paid via ach debit.
	ACHDebitEnabled bool `json:"achDebitEnabled" api:"required"`
	// The total amount of the invoice line items plus taxes.
	Amount float64 `json:"amount" api:"required"`
	// Whether automated payment reminders are sent for the invoice (1 week before, 1
	// day before, 1 day after, and 1 week after the due date).
	AutoRemindersEnabled bool `json:"autoRemindersEnabled" api:"required"`
	// Emails to be CCed on invoice notifications/reminders.
	CcEmails []string `json:"ccEmails" api:"required"`
	// The timestamp when the invoice was created.
	CreatedAt string `json:"createdAt" api:"required" format:"yyyy-mm-ddThh:MM:ssZ"`
	// Whether or not the invoice can be paid via credit card. Requires stripe to be
	// setup for the Mercury account.
	CreditCardEnabled bool `json:"creditCardEnabled" api:"required"`
	// ISO 4217 currency code for the invoice (e.g. "USD", "EUR").
	CurrencyCode string `json:"currencyCode" api:"required"`
	// The customer who will receive the invoice. Use the /api/v1/ar/customers endpoint
	// to list your customers and find the corresponding id, or create a new customer
	// first.
	CustomerID string `json:"customerId" api:"required" format:"uuid"`
	// ID for a Mercury account.
	DestinationAccountID string `json:"destinationAccountId" api:"required" format:"uuid"`
	// The due date the invoice should be paid by.
	DueDate time.Time `json:"dueDate" api:"required" format:"date"`
	// The date of the invoice, set by the invoice creator and likely to be context
	// specific to the type of transaction. i.e. it could be a date a service was
	// performed, it does not need to be the date the invoice was created.
	InvoiceDate time.Time `json:"invoiceDate" api:"required" format:"date"`
	// The payer facing invoice number/identifier.
	InvoiceNumber string `json:"invoiceNumber" api:"required"`
	// The line items for the invoice.
	LineItems []LineItemData `json:"lineItems" api:"required"`
	// The invoice's public identifier, part of its paymentPageUrl and pdfUrl. Use
	// those fields instead of building URLs from the slug.
	Slug string `json:"slug" api:"required"`
	// The status of the invoice.
	//
	// Any of "Unpaid", "Paid", "Cancelled", "Processing".
	Status PaymentLinkStatus `json:"status" api:"required"`
	// The timestamp when the invoice was updated.
	UpdatedAt string `json:"updatedAt" api:"required" format:"yyyy-mm-ddThh:MM:ssZ"`
	// Whether or not the invoice payment instructions will show the real account and
	// routing number for the destination account or use virtual account numbers
	// instead.
	UseRealAccountNumber bool `json:"useRealAccountNumber" api:"required"`
	// The amount adjusted off the invoice, in USD. Currently always 0. Null when the
	// invoice's currencyCode isn't USD.
	Adjustments float64 `json:"adjustments" api:"nullable"`
	// The amount paid toward the invoice, in USD. Never more than the invoice amount.
	// Null when the invoice's currencyCode isn't USD.
	AmountPaid float64 `json:"amountPaid" api:"nullable"`
	// The time when the invoice was canceled.
	CanceledAt string `json:"canceledAt" api:"nullable" format:"yyyy-mm-ddThh:MM:ssZ"`
	// Internal note for the invoice, visible by users in the mercury organization but
	// not visible to payers.
	InternalNote string `json:"internalNote" api:"nullable"`
	// The amount still owed on the invoice, in the invoice's currency (see
	// currencyCode). Never less than 0, even if the invoice is overpaid. Currently
	// null when currencyCode isn't USD.
	OutstandingBalance float64 `json:"outstandingBalance" api:"nullable"`
	// Memo for the payer of the invoice.
	PayerMemo string `json:"payerMemo" api:"nullable"`
	// The public page where the customer views and pays the invoice. Null for
	// cancelled invoices.
	PaymentPageURL string `json:"paymentPageUrl" api:"nullable"`
	// A public link to the invoice PDF the customer sees, without the payment
	// instructions pages. Anyone with the link can download it without authentication.
	// Null for cancelled invoices.
	PdfURL string `json:"pdfUrl" api:"nullable"`
	// Purchase order number for the invoice if applicable.
	PoNumber string `json:"poNumber" api:"nullable"`
	// The end date for the service period this invoice covers, if applicable.
	// YYYY-MM-DD
	ServicePeriodEndDate time.Time `json:"servicePeriodEndDate" api:"nullable" format:"date"`
	// The start date for the service period this invoice covers, if applicable.
	// YYYY-MM-DD
	ServicePeriodStartDate time.Time `json:"servicePeriodStartDate" api:"nullable" format:"date"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                     respjson.Field
		ACHDebitEnabled        respjson.Field
		Amount                 respjson.Field
		AutoRemindersEnabled   respjson.Field
		CcEmails               respjson.Field
		CreatedAt              respjson.Field
		CreditCardEnabled      respjson.Field
		CurrencyCode           respjson.Field
		CustomerID             respjson.Field
		DestinationAccountID   respjson.Field
		DueDate                respjson.Field
		InvoiceDate            respjson.Field
		InvoiceNumber          respjson.Field
		LineItems              respjson.Field
		Slug                   respjson.Field
		Status                 respjson.Field
		UpdatedAt              respjson.Field
		UseRealAccountNumber   respjson.Field
		Adjustments            respjson.Field
		AmountPaid             respjson.Field
		CanceledAt             respjson.Field
		InternalNote           respjson.Field
		OutstandingBalance     respjson.Field
		PayerMemo              respjson.Field
		PaymentPageURL         respjson.Field
		PdfURL                 respjson.Field
		PoNumber               respjson.Field
		ServicePeriodEndDate   respjson.Field
		ServicePeriodStartDate respjson.Field
		ExtraFields            map[string]respjson.Field
		raw                    string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r Invoice) RawJSON() string { return r.JSON.raw }
func (r *Invoice) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Data for an invoice line item
type LineItemData struct {
	// the name of the line item
	Name string `json:"name" api:"required"`
	// the quantity of this item
	Quantity float64 `json:"quantity" api:"required"`
	// the price of one unit of the item before sales tax
	UnitPrice float64 `json:"unitPrice" api:"required"`
	// The ID of an invoicing product. Use the /api/v1/ar/products endpoint to list
	// your products.
	ProductID string `json:"productId" api:"nullable" format:"uuid"`
	// the sales tax applied to this item
	SalesTaxRate float64 `json:"salesTaxRate" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name         respjson.Field
		Quantity     respjson.Field
		UnitPrice    respjson.Field
		ProductID    respjson.Field
		SalesTaxRate respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r LineItemData) RawJSON() string { return r.JSON.raw }
func (r *LineItemData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this LineItemData to a LineItemDataParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// LineItemDataParam.Overrides()
func (r LineItemData) ToParam() LineItemDataParam {
	return param.Override[LineItemDataParam](json.RawMessage(r.RawJSON()))
}

// Data for an invoice line item
//
// The properties Name, Quantity, UnitPrice are required.
type LineItemDataParam struct {
	// the name of the line item
	Name string `json:"name" api:"required"`
	// the quantity of this item
	Quantity float64 `json:"quantity" api:"required"`
	// the price of one unit of the item before sales tax
	UnitPrice float64 `json:"unitPrice" api:"required"`
	// The ID of an invoicing product. Use the /api/v1/ar/products endpoint to list
	// your products.
	ProductID param.Opt[string] `json:"productId,omitzero" format:"uuid"`
	// the sales tax applied to this item
	SalesTaxRate param.Opt[float64] `json:"salesTaxRate,omitzero"`
	paramObj
}

func (r LineItemDataParam) MarshalJSON() (data []byte, err error) {
	type shadow LineItemDataParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *LineItemDataParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type PaymentLinkStatus string

const (
	PaymentLinkStatusUnpaid     PaymentLinkStatus = "Unpaid"
	PaymentLinkStatusPaid       PaymentLinkStatus = "Paid"
	PaymentLinkStatusCancelled  PaymentLinkStatus = "Cancelled"
	PaymentLinkStatusProcessing PaymentLinkStatus = "Processing"
)

// Response data for Accounts Receivable invoices API Endpoint
type InvoiceListResponse struct {
	// ID for the invoice.
	ID string `json:"id" api:"required" format:"uuid"`
	// Whether or not the invoice can be paid via ach debit.
	ACHDebitEnabled bool `json:"achDebitEnabled" api:"required"`
	// The total amount of the invoice line items plus taxes
	Amount float64 `json:"amount" api:"required"`
	// Emails to be CCed on invoice notifications/reminders.
	CcEmails []string `json:"ccEmails" api:"required"`
	// The timestamp when the invoice was created.
	CreatedAt string `json:"createdAt" api:"required" format:"yyyy-mm-ddThh:MM:ssZ"`
	// Whether or not the invoice can be paid via credit card. Requires stripe to be
	// setup for the Mercury account.
	CreditCardEnabled bool `json:"creditCardEnabled" api:"required"`
	// ISO 4217 currency code for the invoice (e.g. "USD", "EUR").
	CurrencyCode string `json:"currencyCode" api:"required"`
	// The customer who will receive the invoice. Use the /api/v1/ar/customers endpoint
	// to list your customers and find the corresponding id, or create a new customer
	// first.
	CustomerID string `json:"customerId" api:"required" format:"uuid"`
	// ID for a Mercury account.
	DestinationAccountID string `json:"destinationAccountId" api:"required" format:"uuid"`
	// The due date the invoice should be paid by.
	DueDate time.Time `json:"dueDate" api:"required" format:"date"`
	// The date of the invoice, set by the invoice creator and likely to be context
	// specific to the type of transaction. i.e. it could be a date a service was
	// performed, it does not need to be the date the invoice was created.
	InvoiceDate time.Time `json:"invoiceDate" api:"required" format:"date"`
	// The payer facing invoice number/identifier.
	InvoiceNumber string `json:"invoiceNumber" api:"required"`
	// The invoice's public identifier, part of its paymentPageUrl and pdfUrl. Use
	// those fields instead of building URLs from the slug.
	Slug string `json:"slug" api:"required"`
	// The status of the invoice.
	//
	// Any of "Unpaid", "Paid", "Cancelled", "Processing".
	Status PaymentLinkStatus `json:"status" api:"required"`
	// The timestamp when the invoice was updated.
	UpdatedAt string `json:"updatedAt" api:"required" format:"yyyy-mm-ddThh:MM:ssZ"`
	// Whether or not the invoice payment instructions will show the real account and
	// routing number for the destination account or use virtual account numbers
	// instead.
	UseRealAccountNumber bool `json:"useRealAccountNumber" api:"required"`
	// The amount adjusted off the invoice, in USD. Currently always 0. Null when the
	// invoice's currencyCode isn't USD.
	Adjustments float64 `json:"adjustments" api:"nullable"`
	// The amount paid toward the invoice, in USD. Never more than the invoice amount.
	// Null when the invoice's currencyCode isn't USD.
	AmountPaid float64 `json:"amountPaid" api:"nullable"`
	// The time when the invoice was canceled.
	CanceledAt string `json:"canceledAt" api:"nullable" format:"yyyy-mm-ddThh:MM:ssZ"`
	// Internal note for the invoice, visible by users in the mercury organization but
	// not visible to payers.
	InternalNote string `json:"internalNote" api:"nullable"`
	// The amount still owed on the invoice, in the invoice's currency (see
	// currencyCode). Never less than 0, even if the invoice is overpaid. Currently
	// null when currencyCode isn't USD.
	OutstandingBalance float64 `json:"outstandingBalance" api:"nullable"`
	// Memo for the payer of the invoice.
	PayerMemo string `json:"payerMemo" api:"nullable"`
	// The public page where the customer views and pays the invoice. Null for
	// cancelled invoices.
	PaymentPageURL string `json:"paymentPageUrl" api:"nullable"`
	// A public link to the invoice PDF the customer sees, without the payment
	// instructions pages. Anyone with the link can download it without authentication.
	// Null for cancelled invoices.
	PdfURL string `json:"pdfUrl" api:"nullable"`
	// Purchase order number for the invoice if applicable.
	PoNumber string `json:"poNumber" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                   respjson.Field
		ACHDebitEnabled      respjson.Field
		Amount               respjson.Field
		CcEmails             respjson.Field
		CreatedAt            respjson.Field
		CreditCardEnabled    respjson.Field
		CurrencyCode         respjson.Field
		CustomerID           respjson.Field
		DestinationAccountID respjson.Field
		DueDate              respjson.Field
		InvoiceDate          respjson.Field
		InvoiceNumber        respjson.Field
		Slug                 respjson.Field
		Status               respjson.Field
		UpdatedAt            respjson.Field
		UseRealAccountNumber respjson.Field
		Adjustments          respjson.Field
		AmountPaid           respjson.Field
		CanceledAt           respjson.Field
		InternalNote         respjson.Field
		OutstandingBalance   respjson.Field
		PayerMemo            respjson.Field
		PaymentPageURL       respjson.Field
		PdfURL               respjson.Field
		PoNumber             respjson.Field
		ExtraFields          map[string]respjson.Field
		raw                  string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r InvoiceListResponse) RawJSON() string { return r.JSON.raw }
func (r *InvoiceListResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The payments applied to an invoice, oldest first. Payments that were removed
// from the invoice are not included.
type InvoiceGetPaymentsResponse struct {
	// The payments applied to the invoice.
	Payments []InvoiceGetPaymentsResponsePayment `json:"payments" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Payments    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r InvoiceGetPaymentsResponse) RawJSON() string { return r.JSON.raw }
func (r *InvoiceGetPaymentsResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A payment applied to an invoice. Exactly one of @transaction@, @cardCharge@, or
// @manual@ is present, matching @type@.
type InvoiceGetPaymentsResponsePayment struct {
	// ID for the invoice payment.
	ID string `json:"id" api:"required" format:"uuid"`
	// A positive dollar amount with at least 1 cent.
	Amount float64 `json:"amount" api:"required"`
	// The date the payment was applied to the invoice. For payments marked as paid or
	// matched in Mercury, the date entered then; otherwise the date Mercury received
	// the payment.
	AppliedDate time.Time `json:"appliedDate" api:"required" format:"date"`
	// When the payment was recorded.
	CreatedAt string `json:"createdAt" api:"required" format:"yyyy-mm-ddThh:MM:ssZ"`
	// ISO 4217 currency code of the amount. Always "USD".
	CurrencyCode string `json:"currencyCode" api:"required"`
	// Where the money for the payment came from.
	//
	// Any of "transaction", "cardCharge", "manual".
	Type string `json:"type" api:"required"`
	// Details of a card payment made by your customer through the invoice.
	CardCharge InvoiceGetPaymentsResponsePaymentCardCharge `json:"cardCharge" api:"nullable"`
	// Details of a payment received outside Mercury and marked as paid.
	Manual InvoiceGetPaymentsResponsePaymentManual `json:"manual" api:"nullable"`
	// Details of a payment made by a transaction in one of your Mercury accounts.
	Transaction InvoiceGetPaymentsResponsePaymentTransaction `json:"transaction" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID           respjson.Field
		Amount       respjson.Field
		AppliedDate  respjson.Field
		CreatedAt    respjson.Field
		CurrencyCode respjson.Field
		Type         respjson.Field
		CardCharge   respjson.Field
		Manual       respjson.Field
		Transaction  respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r InvoiceGetPaymentsResponsePayment) RawJSON() string { return r.JSON.raw }
func (r *InvoiceGetPaymentsResponsePayment) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Details of a card payment made by your customer through the invoice.
type InvoiceGetPaymentsResponsePaymentCardCharge struct {
	// The brand of the card that was charged.
	//
	// Any of "amex", "cartesBancaires", "diners", "discover", "eftposAu", "elo",
	// "girocard", "jaywan", "jcb", "link", "mastercard", "troy", "unionpay", "visa",
	// "unknown".
	Brand string `json:"brand" api:"required"`
	// The last 4 digits of the card that was charged.
	Last4 string `json:"last4" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Brand       respjson.Field
		Last4       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r InvoiceGetPaymentsResponsePaymentCardCharge) RawJSON() string { return r.JSON.raw }
func (r *InvoiceGetPaymentsResponsePaymentCardCharge) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Details of a payment received outside Mercury and marked as paid.
type InvoiceGetPaymentsResponsePaymentManual struct {
	// How the payment was made.
	//
	// Any of "cash", "check", "card", "other".
	Method string `json:"method" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Method      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r InvoiceGetPaymentsResponsePaymentManual) RawJSON() string { return r.JSON.raw }
func (r *InvoiceGetPaymentsResponsePaymentManual) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Details of a payment made by a transaction in one of your Mercury accounts.
type InvoiceGetPaymentsResponsePaymentTransaction struct {
	// ID for this transaction
	ID string `json:"id" api:"required" format:"uuid"`
	// The name of the party that sent the money.
	CounterpartyName string `json:"counterpartyName" api:"required"`
	// The kind of the transaction that paid the invoice.
	//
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
	Kind TransactionKind `json:"kind" api:"required"`
	// Whether the transaction was matched to the invoice automatically or by a user.
	//
	// Any of "automatic", "manual".
	MatchedBy string `json:"matchedBy" api:"required"`
	// The status of the transaction that paid the invoice.
	//
	// Any of "pending", "sent", "cancelled", "failed", "reversed", "blocked".
	Status TransactionStatus `json:"status" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID               respjson.Field
		CounterpartyName respjson.Field
		Kind             respjson.Field
		MatchedBy        respjson.Field
		Status           respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r InvoiceGetPaymentsResponsePaymentTransaction) RawJSON() string { return r.JSON.raw }
func (r *InvoiceGetPaymentsResponsePaymentTransaction) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type InvoiceNewParams struct {
	// Whether or not the invoice can be paid via ACH debit.
	ACHDebitEnabled bool `json:"achDebitEnabled" api:"required"`
	// Emails to be CCed on invoice notifications/reminders.
	CcEmails []string `json:"ccEmails,omitzero" api:"required"`
	// Whether or not the invoice can be paid via credit card. Requires Stripe to be
	// setup for the Mercury account.
	CreditCardEnabled bool `json:"creditCardEnabled" api:"required"`
	// The customer who will receive the invoice. Use the /api/v1/ar/customers endpoint
	// to list your customers and find the corresponding id, or create a new customer
	// first.
	CustomerID string `json:"customerId" api:"required" format:"uuid"`
	// ID for a Mercury account.
	DestinationAccountID string `json:"destinationAccountId" api:"required" format:"uuid"`
	// The due date the invoice should be paid by. YYYY-MM-DD
	DueDate time.Time `json:"dueDate" api:"required" format:"date"`
	// The date of the invoice, set by the invoice creator and likely to be context
	// specific to the type of transaction. For example, it could be a date a service
	// was performed. YYYY-MM-DD
	InvoiceDate time.Time `json:"invoiceDate" api:"required" format:"date"`
	// The line items for the invoice
	LineItems []LineItemDataParam `json:"lineItems,omitzero" api:"required"`
	// Whether or not the invoice payment instructions will show the real account and
	// routing number for the destination account or use virtual account numbers
	// instead. Virtual accounts are safer and are preferred in most cases.
	UseRealAccountNumber bool `json:"useRealAccountNumber" api:"required"`
	// Whether automated payment reminders are sent to the payer (1 week before, 1 day
	// before, 1 day after, and 1 week after the due date). If omitted, defaults to the
	// organization's automatic reminders setting in its invoicing settings.
	AutoRemindersEnabled param.Opt[bool] `json:"autoRemindersEnabled,omitzero"`
	// ISO 4217 currency code for the invoice. Defaults to USD if not provided.
	CurrencyCode param.Opt[string] `json:"currencyCode,omitzero"`
	// Internal note for the invoice, visible by users in the organization but not
	// visible to payers.
	InternalNote param.Opt[string] `json:"internalNote,omitzero"`
	// The payer facing invoice number/identifier.
	InvoiceNumber param.Opt[string] `json:"invoiceNumber,omitzero"`
	// Memo for the payer of the invoice.
	PayerMemo param.Opt[string] `json:"payerMemo,omitzero"`
	// Purchase order number for the invoice, if applicable.
	PoNumber param.Opt[string] `json:"poNumber,omitzero"`
	// The end date for the service period this invoice covers, if applicable.
	// YYYY-MM-DD
	ServicePeriodEndDate param.Opt[time.Time] `json:"servicePeriodEndDate,omitzero" format:"date"`
	// The start date for the service period this invoice covers, if applicable.
	// YYYY-MM-DD
	ServicePeriodStartDate param.Opt[time.Time] `json:"servicePeriodStartDate,omitzero" format:"date"`
	// Rules for emailing the new invoice to payers. Can be "DontSend" to skip sending
	// or "SendNow" to send immediately. If omitted, defaults to sending immediately.
	//
	// Any of "DontSend", "SendNow".
	SendEmailOption InvoiceNewParamsSendEmailOption `json:"sendEmailOption,omitzero"`
	paramObj
}

func (r InvoiceNewParams) MarshalJSON() (data []byte, err error) {
	type shadow InvoiceNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *InvoiceNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Rules for emailing the new invoice to payers. Can be "DontSend" to skip sending
// or "SendNow" to send immediately. If omitted, defaults to sending immediately.
type InvoiceNewParamsSendEmailOption string

const (
	InvoiceNewParamsSendEmailOptionDontSend InvoiceNewParamsSendEmailOption = "DontSend"
	InvoiceNewParamsSendEmailOptionSendNow  InvoiceNewParamsSendEmailOption = "SendNow"
)

type InvoiceUpdateParams struct {
	// Whether or not the invoice can be paid via ACH debit.
	ACHDebitEnabled bool `json:"achDebitEnabled" api:"required"`
	// List of emails to be CCed on notifications/reminders.
	CcEmails []string `json:"ccEmails,omitzero" api:"required"`
	// Whether or not the invoice can be paid via credit card. Requires Stripe to be
	// setup for the Mercury account.
	CreditCardEnabled bool `json:"creditCardEnabled" api:"required"`
	// The date the invoice should be paid by. YYYY-MM-DD
	DueDate time.Time `json:"dueDate" api:"required" format:"date"`
	// The date of the invoice, set by the invoice creator. Does not have to be the day
	// the invoice was created. It can be business specific i.e. service/sale date.
	// YYYY-MM-DD
	InvoiceDate time.Time `json:"invoiceDate" api:"required" format:"date"`
	// The invoice number.
	InvoiceNumber string `json:"invoiceNumber" api:"required"`
	// The line items for the invoice
	LineItems []LineItemDataParam `json:"lineItems,omitzero" api:"required"`
	// Whether or not the invoice payment instructions will show the real account and
	// routing number for the destination account or use virtual account numbers
	// instead.
	UseRealAccountNumber bool `json:"useRealAccountNumber" api:"required"`
	// Whether automated payment reminders are sent to the payer (1 week before, 1 day
	// before, 1 day after, and 1 week after the due date). If omitted, the invoice
	// keeps its current setting.
	AutoRemindersEnabled param.Opt[bool] `json:"autoRemindersEnabled,omitzero"`
	// Internal note for the invoice, visible by users in the organization but not
	// visible to payers.
	InternalNote param.Opt[string] `json:"internalNote,omitzero"`
	// Memo for the payer of the invoice.
	PayerMemo param.Opt[string] `json:"payerMemo,omitzero"`
	// The purchase order number for the invoice if applicable.
	PoNumber param.Opt[string] `json:"poNumber,omitzero"`
	// The end date for the service period this invoice covers, if applicable.
	// YYYY-MM-DD
	ServicePeriodEndDate param.Opt[time.Time] `json:"servicePeriodEndDate,omitzero" format:"date"`
	// The start date for the service period this invoice covers, if applicable.
	// YYYY-MM-DD
	ServicePeriodStartDate param.Opt[time.Time] `json:"servicePeriodStartDate,omitzero" format:"date"`
	paramObj
}

func (r InvoiceUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow InvoiceUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *InvoiceUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type InvoiceListParams struct {
	// The ID of the invoice to end the page before (exclusive). When provided, results
	// will end just before this ID and work backwards. Use this for reverse pagination
	// or to retrieve previous pages. Cannot be combined with start_after.
	EndBefore param.Opt[string] `query:"end_before,omitzero" format:"uuid" json:"-"`
	// Maximum number of results to return. Allowed range: 1 to 1000. Defaults to 1000
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// The ID of the invoice to start the page after (exclusive). When provided,
	// results will begin with the invoice immediately following this ID. Use this for
	// standard forward pagination to get the next page of results. Cannot be combined
	// with end_before.
	StartAfter param.Opt[string] `query:"start_after,omitzero" format:"uuid" json:"-"`
	// Sort order. Can be 'asc' or 'desc'. Defaults to 'asc'
	//
	// Any of "asc", "desc".
	Order InvoiceListParamsOrder `query:"order,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [InvoiceListParams]'s query parameters as `url.Values`.
func (r InvoiceListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Sort order. Can be 'asc' or 'desc'. Defaults to 'asc'
type InvoiceListParamsOrder string

const (
	InvoiceListParamsOrderAsc  InvoiceListParamsOrder = "asc"
	InvoiceListParamsOrderDesc InvoiceListParamsOrder = "desc"
)
