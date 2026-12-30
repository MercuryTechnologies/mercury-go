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

// Manage transactions
//
// AttachmentService contains methods and other services that help with interacting
// with the mercury API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewAttachmentService] method instead.
type AttachmentService struct {
	options []option.RequestOption
}

// NewAttachmentService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewAttachmentService(opts ...option.RequestOption) (r AttachmentService) {
	r = AttachmentService{}
	r.options = opts
	return
}

// Request a presigned URL to upload a file, such as a receipt, to attach to a
// transaction or a reimbursement. Upload the file with an HTTP PUT request to
// uploadUrl within five minutes, then attach it to a transaction with
// attachUploadToTransaction or pass attachmentId in attachmentIds when calling
// createReimbursement. Mercury does not match the file to a transaction on its
// own. For 24 hours, a replay by the same member with the same Idempotency-Key and
// file name, ignoring any directories, returns the same attachment with a fresh
// upload URL, until the attachment is attached to a transaction or deleted. The
// token needs the `transactions:update` scope or Read and Write access.
func (r *AttachmentService) NewUploadURL(ctx context.Context, params AttachmentNewUploadURLParams, opts ...option.RequestOption) (res *AttachmentUploadURL, err error) {
	if !param.IsOmitted(params.IdempotencyKey) {
		opts = append(opts, option.WithHeader("Idempotency-Key", fmt.Sprintf("%v", params.IdempotencyKey)))
	}
	opts = slices.Concat(r.options, opts)
	path := "attachments"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// The new attachment and the presigned URL to upload its file to. Upload the file
// with an HTTP @PUT@ request to @uploadUrl@, then attach it to a transaction or
// pass @attachmentId@ when creating a reimbursement. Mercury does not try to match
// the file to a transaction.
type AttachmentUploadURL struct {
	// ID for the attachment.
	AttachmentID string `json:"attachmentId" api:"required" format:"uuid"`
	// The presigned URL to upload the file to.
	UploadURL string `json:"uploadUrl" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AttachmentID respjson.Field
		UploadURL    respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AttachmentUploadURL) RawJSON() string { return r.JSON.raw }
func (r *AttachmentUploadURL) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AttachmentNewUploadURLParams struct {
	// The file's name, including its extension.
	FileName       string `json:"fileName" api:"required"`
	IdempotencyKey string `header:"Idempotency-Key" api:"required" json:"-"`
	paramObj
}

func (r AttachmentNewUploadURLParams) MarshalJSON() (data []byte, err error) {
	type shadow AttachmentNewUploadURLParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AttachmentNewUploadURLParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
