// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package pagination

import (
	"net/http"
	"reflect"

	"github.com/MercuryTechnologies/mercury-go/internal/apijson"
	"github.com/MercuryTechnologies/mercury-go/internal/requestconfig"
	"github.com/MercuryTechnologies/mercury-go/option"
	"github.com/MercuryTechnologies/mercury-go/packages/param"
	"github.com/MercuryTechnologies/mercury-go/packages/respjson"
)

// aliased to make [param.APIUnion] private when embedding
type paramUnion = param.APIUnion

// aliased to make [param.APIObject] private when embedding
type paramObj = param.APIObject

type CursorIDTransactions[T any] struct {
	Transactions []T `json:"transactions"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Transactions respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
	cfg *requestconfig.RequestConfig
	res *http.Response
}

// Returns the unmodified JSON received from the API
func (r CursorIDTransactions[T]) RawJSON() string { return r.JSON.raw }
func (r *CursorIDTransactions[T]) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// GetNextPage returns the next page as defined by this pagination style. When
// there is no next page, this function will return a 'nil' for the page value, but
// will not return an error
func (r *CursorIDTransactions[T]) GetNextPage() (res *CursorIDTransactions[T], err error) {
	if len(r.Transactions) == 0 {
		return nil, nil
	}
	items := r.Transactions
	if items == nil || len(items) == 0 {
		return nil, nil
	}
	cfg := r.cfg.Clone(r.cfg.Context)
	value := reflect.ValueOf(items[len(items)-1])
	field := value.FieldByName("ID")
	err = cfg.Apply(option.WithQuery("start_after", field.Interface().(string)))
	if err != nil {
		return nil, err
	}
	var raw *http.Response
	cfg.ResponseInto = &raw
	cfg.ResponseBodyInto = &res
	err = cfg.Execute()
	if err != nil {
		return nil, err
	}
	res.SetPageConfig(cfg, raw)
	return res, nil
}

func (r *CursorIDTransactions[T]) SetPageConfig(cfg *requestconfig.RequestConfig, res *http.Response) {
	if r == nil {
		r = &CursorIDTransactions[T]{}
	}
	r.cfg = cfg
	r.res = res
}

type CursorIDTransactionsAutoPager[T any] struct {
	page *CursorIDTransactions[T]
	cur  T
	idx  int
	run  int
	err  error
	paramObj
}

func NewCursorIDTransactionsAutoPager[T any](page *CursorIDTransactions[T], err error) *CursorIDTransactionsAutoPager[T] {
	return &CursorIDTransactionsAutoPager[T]{
		page: page,
		err:  err,
	}
}

func (r *CursorIDTransactionsAutoPager[T]) Next() bool {
	if r.page == nil || len(r.page.Transactions) == 0 {
		return false
	}
	if r.idx >= len(r.page.Transactions) {
		r.idx = 0
		r.page, r.err = r.page.GetNextPage()
		if r.err != nil || r.page == nil || len(r.page.Transactions) == 0 {
			return false
		}
	}
	r.cur = r.page.Transactions[r.idx]
	r.run += 1
	r.idx += 1
	return true
}

func (r *CursorIDTransactionsAutoPager[T]) Current() T {
	return r.cur
}

func (r *CursorIDTransactionsAutoPager[T]) Err() error {
	return r.err
}

func (r *CursorIDTransactionsAutoPager[T]) Index() int {
	return r.run
}

type CursorIDAccounts[T any] struct {
	Accounts []T `json:"accounts"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Accounts    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	cfg *requestconfig.RequestConfig
	res *http.Response
}

// Returns the unmodified JSON received from the API
func (r CursorIDAccounts[T]) RawJSON() string { return r.JSON.raw }
func (r *CursorIDAccounts[T]) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// GetNextPage returns the next page as defined by this pagination style. When
// there is no next page, this function will return a 'nil' for the page value, but
// will not return an error
func (r *CursorIDAccounts[T]) GetNextPage() (res *CursorIDAccounts[T], err error) {
	if len(r.Accounts) == 0 {
		return nil, nil
	}
	items := r.Accounts
	if items == nil || len(items) == 0 {
		return nil, nil
	}
	cfg := r.cfg.Clone(r.cfg.Context)
	value := reflect.ValueOf(items[len(items)-1])
	field := value.FieldByName("ID")
	err = cfg.Apply(option.WithQuery("start_after", field.Interface().(string)))
	if err != nil {
		return nil, err
	}
	var raw *http.Response
	cfg.ResponseInto = &raw
	cfg.ResponseBodyInto = &res
	err = cfg.Execute()
	if err != nil {
		return nil, err
	}
	res.SetPageConfig(cfg, raw)
	return res, nil
}

func (r *CursorIDAccounts[T]) SetPageConfig(cfg *requestconfig.RequestConfig, res *http.Response) {
	if r == nil {
		r = &CursorIDAccounts[T]{}
	}
	r.cfg = cfg
	r.res = res
}

type CursorIDAccountsAutoPager[T any] struct {
	page *CursorIDAccounts[T]
	cur  T
	idx  int
	run  int
	err  error
	paramObj
}

func NewCursorIDAccountsAutoPager[T any](page *CursorIDAccounts[T], err error) *CursorIDAccountsAutoPager[T] {
	return &CursorIDAccountsAutoPager[T]{
		page: page,
		err:  err,
	}
}

func (r *CursorIDAccountsAutoPager[T]) Next() bool {
	if r.page == nil || len(r.page.Accounts) == 0 {
		return false
	}
	if r.idx >= len(r.page.Accounts) {
		r.idx = 0
		r.page, r.err = r.page.GetNextPage()
		if r.err != nil || r.page == nil || len(r.page.Accounts) == 0 {
			return false
		}
	}
	r.cur = r.page.Accounts[r.idx]
	r.run += 1
	r.idx += 1
	return true
}

func (r *CursorIDAccountsAutoPager[T]) Current() T {
	return r.cur
}

func (r *CursorIDAccountsAutoPager[T]) Err() error {
	return r.err
}

func (r *CursorIDAccountsAutoPager[T]) Index() int {
	return r.run
}

type CursorTreasuryTransactions[T any] struct {
	Cursor       string `json:"cursor" api:"nullable"`
	Transactions []T    `json:"transactions"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Cursor       respjson.Field
		Transactions respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
	cfg *requestconfig.RequestConfig
	res *http.Response
}

// Returns the unmodified JSON received from the API
func (r CursorTreasuryTransactions[T]) RawJSON() string { return r.JSON.raw }
func (r *CursorTreasuryTransactions[T]) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// GetNextPage returns the next page as defined by this pagination style. When
// there is no next page, this function will return a 'nil' for the page value, but
// will not return an error
func (r *CursorTreasuryTransactions[T]) GetNextPage() (res *CursorTreasuryTransactions[T], err error) {
	if len(r.Transactions) == 0 {
		return nil, nil
	}
	next := r.Cursor
	if len(next) == 0 {
		return nil, nil
	}
	cfg := r.cfg.Clone(r.cfg.Context)
	err = cfg.Apply(option.WithQuery("cursor", next))
	if err != nil {
		return nil, err
	}
	var raw *http.Response
	cfg.ResponseInto = &raw
	cfg.ResponseBodyInto = &res
	err = cfg.Execute()
	if err != nil {
		return nil, err
	}
	res.SetPageConfig(cfg, raw)
	return res, nil
}

func (r *CursorTreasuryTransactions[T]) SetPageConfig(cfg *requestconfig.RequestConfig, res *http.Response) {
	if r == nil {
		r = &CursorTreasuryTransactions[T]{}
	}
	r.cfg = cfg
	r.res = res
}

type CursorTreasuryTransactionsAutoPager[T any] struct {
	page *CursorTreasuryTransactions[T]
	cur  T
	idx  int
	run  int
	err  error
	paramObj
}

func NewCursorTreasuryTransactionsAutoPager[T any](page *CursorTreasuryTransactions[T], err error) *CursorTreasuryTransactionsAutoPager[T] {
	return &CursorTreasuryTransactionsAutoPager[T]{
		page: page,
		err:  err,
	}
}

func (r *CursorTreasuryTransactionsAutoPager[T]) Next() bool {
	if r.page == nil || len(r.page.Transactions) == 0 {
		return false
	}
	if r.idx >= len(r.page.Transactions) {
		r.idx = 0
		r.page, r.err = r.page.GetNextPage()
		if r.err != nil || r.page == nil || len(r.page.Transactions) == 0 {
			return false
		}
	}
	r.cur = r.page.Transactions[r.idx]
	r.run += 1
	r.idx += 1
	return true
}

func (r *CursorTreasuryTransactionsAutoPager[T]) Current() T {
	return r.cur
}

func (r *CursorTreasuryTransactionsAutoPager[T]) Err() error {
	return r.err
}

func (r *CursorTreasuryTransactionsAutoPager[T]) Index() int {
	return r.run
}

type CursorIDEvents[T any] struct {
	Events []T `json:"events"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Events      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	cfg *requestconfig.RequestConfig
	res *http.Response
}

// Returns the unmodified JSON received from the API
func (r CursorIDEvents[T]) RawJSON() string { return r.JSON.raw }
func (r *CursorIDEvents[T]) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// GetNextPage returns the next page as defined by this pagination style. When
// there is no next page, this function will return a 'nil' for the page value, but
// will not return an error
func (r *CursorIDEvents[T]) GetNextPage() (res *CursorIDEvents[T], err error) {
	if len(r.Events) == 0 {
		return nil, nil
	}
	items := r.Events
	if items == nil || len(items) == 0 {
		return nil, nil
	}
	cfg := r.cfg.Clone(r.cfg.Context)
	value := reflect.ValueOf(items[len(items)-1])
	field := value.FieldByName("ID")
	err = cfg.Apply(option.WithQuery("start_after", field.Interface().(string)))
	if err != nil {
		return nil, err
	}
	var raw *http.Response
	cfg.ResponseInto = &raw
	cfg.ResponseBodyInto = &res
	err = cfg.Execute()
	if err != nil {
		return nil, err
	}
	res.SetPageConfig(cfg, raw)
	return res, nil
}

func (r *CursorIDEvents[T]) SetPageConfig(cfg *requestconfig.RequestConfig, res *http.Response) {
	if r == nil {
		r = &CursorIDEvents[T]{}
	}
	r.cfg = cfg
	r.res = res
}

type CursorIDEventsAutoPager[T any] struct {
	page *CursorIDEvents[T]
	cur  T
	idx  int
	run  int
	err  error
	paramObj
}

func NewCursorIDEventsAutoPager[T any](page *CursorIDEvents[T], err error) *CursorIDEventsAutoPager[T] {
	return &CursorIDEventsAutoPager[T]{
		page: page,
		err:  err,
	}
}

func (r *CursorIDEventsAutoPager[T]) Next() bool {
	if r.page == nil || len(r.page.Events) == 0 {
		return false
	}
	if r.idx >= len(r.page.Events) {
		r.idx = 0
		r.page, r.err = r.page.GetNextPage()
		if r.err != nil || r.page == nil || len(r.page.Events) == 0 {
			return false
		}
	}
	r.cur = r.page.Events[r.idx]
	r.run += 1
	r.idx += 1
	return true
}

func (r *CursorIDEventsAutoPager[T]) Current() T {
	return r.cur
}

func (r *CursorIDEventsAutoPager[T]) Err() error {
	return r.err
}

func (r *CursorIDEventsAutoPager[T]) Index() int {
	return r.run
}

type CursorIDRequestSendMoney[T any] struct {
	Requests []T `json:"requests"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Requests    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	cfg *requestconfig.RequestConfig
	res *http.Response
}

// Returns the unmodified JSON received from the API
func (r CursorIDRequestSendMoney[T]) RawJSON() string { return r.JSON.raw }
func (r *CursorIDRequestSendMoney[T]) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// GetNextPage returns the next page as defined by this pagination style. When
// there is no next page, this function will return a 'nil' for the page value, but
// will not return an error
func (r *CursorIDRequestSendMoney[T]) GetNextPage() (res *CursorIDRequestSendMoney[T], err error) {
	if len(r.Requests) == 0 {
		return nil, nil
	}
	items := r.Requests
	if items == nil || len(items) == 0 {
		return nil, nil
	}
	cfg := r.cfg.Clone(r.cfg.Context)
	value := reflect.ValueOf(items[len(items)-1])
	field := value.FieldByName("RequestID")
	err = cfg.Apply(option.WithQuery("start_after", field.Interface().(string)))
	if err != nil {
		return nil, err
	}
	var raw *http.Response
	cfg.ResponseInto = &raw
	cfg.ResponseBodyInto = &res
	err = cfg.Execute()
	if err != nil {
		return nil, err
	}
	res.SetPageConfig(cfg, raw)
	return res, nil
}

func (r *CursorIDRequestSendMoney[T]) SetPageConfig(cfg *requestconfig.RequestConfig, res *http.Response) {
	if r == nil {
		r = &CursorIDRequestSendMoney[T]{}
	}
	r.cfg = cfg
	r.res = res
}

type CursorIDRequestSendMoneyAutoPager[T any] struct {
	page *CursorIDRequestSendMoney[T]
	cur  T
	idx  int
	run  int
	err  error
	paramObj
}

func NewCursorIDRequestSendMoneyAutoPager[T any](page *CursorIDRequestSendMoney[T], err error) *CursorIDRequestSendMoneyAutoPager[T] {
	return &CursorIDRequestSendMoneyAutoPager[T]{
		page: page,
		err:  err,
	}
}

func (r *CursorIDRequestSendMoneyAutoPager[T]) Next() bool {
	if r.page == nil || len(r.page.Requests) == 0 {
		return false
	}
	if r.idx >= len(r.page.Requests) {
		r.idx = 0
		r.page, r.err = r.page.GetNextPage()
		if r.err != nil || r.page == nil || len(r.page.Requests) == 0 {
			return false
		}
	}
	r.cur = r.page.Requests[r.idx]
	r.run += 1
	r.idx += 1
	return true
}

func (r *CursorIDRequestSendMoneyAutoPager[T]) Current() T {
	return r.cur
}

func (r *CursorIDRequestSendMoneyAutoPager[T]) Err() error {
	return r.err
}

func (r *CursorIDRequestSendMoneyAutoPager[T]) Index() int {
	return r.run
}

type CursorIDCategories[T any] struct {
	Categories []T `json:"categories"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Categories  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	cfg *requestconfig.RequestConfig
	res *http.Response
}

// Returns the unmodified JSON received from the API
func (r CursorIDCategories[T]) RawJSON() string { return r.JSON.raw }
func (r *CursorIDCategories[T]) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// GetNextPage returns the next page as defined by this pagination style. When
// there is no next page, this function will return a 'nil' for the page value, but
// will not return an error
func (r *CursorIDCategories[T]) GetNextPage() (res *CursorIDCategories[T], err error) {
	if len(r.Categories) == 0 {
		return nil, nil
	}
	items := r.Categories
	if items == nil || len(items) == 0 {
		return nil, nil
	}
	cfg := r.cfg.Clone(r.cfg.Context)
	value := reflect.ValueOf(items[len(items)-1])
	field := value.FieldByName("ID")
	err = cfg.Apply(option.WithQuery("start_after", field.Interface().(string)))
	if err != nil {
		return nil, err
	}
	var raw *http.Response
	cfg.ResponseInto = &raw
	cfg.ResponseBodyInto = &res
	err = cfg.Execute()
	if err != nil {
		return nil, err
	}
	res.SetPageConfig(cfg, raw)
	return res, nil
}

func (r *CursorIDCategories[T]) SetPageConfig(cfg *requestconfig.RequestConfig, res *http.Response) {
	if r == nil {
		r = &CursorIDCategories[T]{}
	}
	r.cfg = cfg
	r.res = res
}

type CursorIDCategoriesAutoPager[T any] struct {
	page *CursorIDCategories[T]
	cur  T
	idx  int
	run  int
	err  error
	paramObj
}

func NewCursorIDCategoriesAutoPager[T any](page *CursorIDCategories[T], err error) *CursorIDCategoriesAutoPager[T] {
	return &CursorIDCategoriesAutoPager[T]{
		page: page,
		err:  err,
	}
}

func (r *CursorIDCategoriesAutoPager[T]) Next() bool {
	if r.page == nil || len(r.page.Categories) == 0 {
		return false
	}
	if r.idx >= len(r.page.Categories) {
		r.idx = 0
		r.page, r.err = r.page.GetNextPage()
		if r.err != nil || r.page == nil || len(r.page.Categories) == 0 {
			return false
		}
	}
	r.cur = r.page.Categories[r.idx]
	r.run += 1
	r.idx += 1
	return true
}

func (r *CursorIDCategoriesAutoPager[T]) Current() T {
	return r.cur
}

func (r *CursorIDCategoriesAutoPager[T]) Err() error {
	return r.err
}

func (r *CursorIDCategoriesAutoPager[T]) Index() int {
	return r.run
}

type CursorIDGlCodes[T any] struct {
	GlCodes []T `json:"glCodes"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		GlCodes     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	cfg *requestconfig.RequestConfig
	res *http.Response
}

// Returns the unmodified JSON received from the API
func (r CursorIDGlCodes[T]) RawJSON() string { return r.JSON.raw }
func (r *CursorIDGlCodes[T]) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// GetNextPage returns the next page as defined by this pagination style. When
// there is no next page, this function will return a 'nil' for the page value, but
// will not return an error
func (r *CursorIDGlCodes[T]) GetNextPage() (res *CursorIDGlCodes[T], err error) {
	if len(r.GlCodes) == 0 {
		return nil, nil
	}
	items := r.GlCodes
	if items == nil || len(items) == 0 {
		return nil, nil
	}
	cfg := r.cfg.Clone(r.cfg.Context)
	value := reflect.ValueOf(items[len(items)-1])
	field := value.FieldByName("ID")
	err = cfg.Apply(option.WithQuery("start_after", field.Interface().(string)))
	if err != nil {
		return nil, err
	}
	var raw *http.Response
	cfg.ResponseInto = &raw
	cfg.ResponseBodyInto = &res
	err = cfg.Execute()
	if err != nil {
		return nil, err
	}
	res.SetPageConfig(cfg, raw)
	return res, nil
}

func (r *CursorIDGlCodes[T]) SetPageConfig(cfg *requestconfig.RequestConfig, res *http.Response) {
	if r == nil {
		r = &CursorIDGlCodes[T]{}
	}
	r.cfg = cfg
	r.res = res
}

type CursorIDGlCodesAutoPager[T any] struct {
	page *CursorIDGlCodes[T]
	cur  T
	idx  int
	run  int
	err  error
	paramObj
}

func NewCursorIDGlCodesAutoPager[T any](page *CursorIDGlCodes[T], err error) *CursorIDGlCodesAutoPager[T] {
	return &CursorIDGlCodesAutoPager[T]{
		page: page,
		err:  err,
	}
}

func (r *CursorIDGlCodesAutoPager[T]) Next() bool {
	if r.page == nil || len(r.page.GlCodes) == 0 {
		return false
	}
	if r.idx >= len(r.page.GlCodes) {
		r.idx = 0
		r.page, r.err = r.page.GetNextPage()
		if r.err != nil || r.page == nil || len(r.page.GlCodes) == 0 {
			return false
		}
	}
	r.cur = r.page.GlCodes[r.idx]
	r.run += 1
	r.idx += 1
	return true
}

func (r *CursorIDGlCodesAutoPager[T]) Current() T {
	return r.cur
}

func (r *CursorIDGlCodesAutoPager[T]) Err() error {
	return r.err
}

func (r *CursorIDGlCodesAutoPager[T]) Index() int {
	return r.run
}

type CursorIDClasses[T any] struct {
	Classes []T `json:"classes"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Classes     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	cfg *requestconfig.RequestConfig
	res *http.Response
}

// Returns the unmodified JSON received from the API
func (r CursorIDClasses[T]) RawJSON() string { return r.JSON.raw }
func (r *CursorIDClasses[T]) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// GetNextPage returns the next page as defined by this pagination style. When
// there is no next page, this function will return a 'nil' for the page value, but
// will not return an error
func (r *CursorIDClasses[T]) GetNextPage() (res *CursorIDClasses[T], err error) {
	if len(r.Classes) == 0 {
		return nil, nil
	}
	items := r.Classes
	if items == nil || len(items) == 0 {
		return nil, nil
	}
	cfg := r.cfg.Clone(r.cfg.Context)
	value := reflect.ValueOf(items[len(items)-1])
	field := value.FieldByName("ID")
	err = cfg.Apply(option.WithQuery("start_after", field.Interface().(string)))
	if err != nil {
		return nil, err
	}
	var raw *http.Response
	cfg.ResponseInto = &raw
	cfg.ResponseBodyInto = &res
	err = cfg.Execute()
	if err != nil {
		return nil, err
	}
	res.SetPageConfig(cfg, raw)
	return res, nil
}

func (r *CursorIDClasses[T]) SetPageConfig(cfg *requestconfig.RequestConfig, res *http.Response) {
	if r == nil {
		r = &CursorIDClasses[T]{}
	}
	r.cfg = cfg
	r.res = res
}

type CursorIDClassesAutoPager[T any] struct {
	page *CursorIDClasses[T]
	cur  T
	idx  int
	run  int
	err  error
	paramObj
}

func NewCursorIDClassesAutoPager[T any](page *CursorIDClasses[T], err error) *CursorIDClassesAutoPager[T] {
	return &CursorIDClassesAutoPager[T]{
		page: page,
		err:  err,
	}
}

func (r *CursorIDClassesAutoPager[T]) Next() bool {
	if r.page == nil || len(r.page.Classes) == 0 {
		return false
	}
	if r.idx >= len(r.page.Classes) {
		r.idx = 0
		r.page, r.err = r.page.GetNextPage()
		if r.err != nil || r.page == nil || len(r.page.Classes) == 0 {
			return false
		}
	}
	r.cur = r.page.Classes[r.idx]
	r.run += 1
	r.idx += 1
	return true
}

func (r *CursorIDClassesAutoPager[T]) Current() T {
	return r.cur
}

func (r *CursorIDClassesAutoPager[T]) Err() error {
	return r.err
}

func (r *CursorIDClassesAutoPager[T]) Index() int {
	return r.run
}

type CursorIDDepartments[T any] struct {
	Departments []T `json:"departments"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Departments respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	cfg *requestconfig.RequestConfig
	res *http.Response
}

// Returns the unmodified JSON received from the API
func (r CursorIDDepartments[T]) RawJSON() string { return r.JSON.raw }
func (r *CursorIDDepartments[T]) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// GetNextPage returns the next page as defined by this pagination style. When
// there is no next page, this function will return a 'nil' for the page value, but
// will not return an error
func (r *CursorIDDepartments[T]) GetNextPage() (res *CursorIDDepartments[T], err error) {
	if len(r.Departments) == 0 {
		return nil, nil
	}
	items := r.Departments
	if items == nil || len(items) == 0 {
		return nil, nil
	}
	cfg := r.cfg.Clone(r.cfg.Context)
	value := reflect.ValueOf(items[len(items)-1])
	field := value.FieldByName("ID")
	err = cfg.Apply(option.WithQuery("start_after", field.Interface().(string)))
	if err != nil {
		return nil, err
	}
	var raw *http.Response
	cfg.ResponseInto = &raw
	cfg.ResponseBodyInto = &res
	err = cfg.Execute()
	if err != nil {
		return nil, err
	}
	res.SetPageConfig(cfg, raw)
	return res, nil
}

func (r *CursorIDDepartments[T]) SetPageConfig(cfg *requestconfig.RequestConfig, res *http.Response) {
	if r == nil {
		r = &CursorIDDepartments[T]{}
	}
	r.cfg = cfg
	r.res = res
}

type CursorIDDepartmentsAutoPager[T any] struct {
	page *CursorIDDepartments[T]
	cur  T
	idx  int
	run  int
	err  error
	paramObj
}

func NewCursorIDDepartmentsAutoPager[T any](page *CursorIDDepartments[T], err error) *CursorIDDepartmentsAutoPager[T] {
	return &CursorIDDepartmentsAutoPager[T]{
		page: page,
		err:  err,
	}
}

func (r *CursorIDDepartmentsAutoPager[T]) Next() bool {
	if r.page == nil || len(r.page.Departments) == 0 {
		return false
	}
	if r.idx >= len(r.page.Departments) {
		r.idx = 0
		r.page, r.err = r.page.GetNextPage()
		if r.err != nil || r.page == nil || len(r.page.Departments) == 0 {
			return false
		}
	}
	r.cur = r.page.Departments[r.idx]
	r.run += 1
	r.idx += 1
	return true
}

func (r *CursorIDDepartmentsAutoPager[T]) Current() T {
	return r.cur
}

func (r *CursorIDDepartmentsAutoPager[T]) Err() error {
	return r.err
}

func (r *CursorIDDepartmentsAutoPager[T]) Index() int {
	return r.run
}

type CursorIDVendors[T any] struct {
	Vendors []T `json:"vendors"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Vendors     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	cfg *requestconfig.RequestConfig
	res *http.Response
}

// Returns the unmodified JSON received from the API
func (r CursorIDVendors[T]) RawJSON() string { return r.JSON.raw }
func (r *CursorIDVendors[T]) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// GetNextPage returns the next page as defined by this pagination style. When
// there is no next page, this function will return a 'nil' for the page value, but
// will not return an error
func (r *CursorIDVendors[T]) GetNextPage() (res *CursorIDVendors[T], err error) {
	if len(r.Vendors) == 0 {
		return nil, nil
	}
	items := r.Vendors
	if items == nil || len(items) == 0 {
		return nil, nil
	}
	cfg := r.cfg.Clone(r.cfg.Context)
	value := reflect.ValueOf(items[len(items)-1])
	field := value.FieldByName("ID")
	err = cfg.Apply(option.WithQuery("start_after", field.Interface().(string)))
	if err != nil {
		return nil, err
	}
	var raw *http.Response
	cfg.ResponseInto = &raw
	cfg.ResponseBodyInto = &res
	err = cfg.Execute()
	if err != nil {
		return nil, err
	}
	res.SetPageConfig(cfg, raw)
	return res, nil
}

func (r *CursorIDVendors[T]) SetPageConfig(cfg *requestconfig.RequestConfig, res *http.Response) {
	if r == nil {
		r = &CursorIDVendors[T]{}
	}
	r.cfg = cfg
	r.res = res
}

type CursorIDVendorsAutoPager[T any] struct {
	page *CursorIDVendors[T]
	cur  T
	idx  int
	run  int
	err  error
	paramObj
}

func NewCursorIDVendorsAutoPager[T any](page *CursorIDVendors[T], err error) *CursorIDVendorsAutoPager[T] {
	return &CursorIDVendorsAutoPager[T]{
		page: page,
		err:  err,
	}
}

func (r *CursorIDVendorsAutoPager[T]) Next() bool {
	if r.page == nil || len(r.page.Vendors) == 0 {
		return false
	}
	if r.idx >= len(r.page.Vendors) {
		r.idx = 0
		r.page, r.err = r.page.GetNextPage()
		if r.err != nil || r.page == nil || len(r.page.Vendors) == 0 {
			return false
		}
	}
	r.cur = r.page.Vendors[r.idx]
	r.run += 1
	r.idx += 1
	return true
}

func (r *CursorIDVendorsAutoPager[T]) Current() T {
	return r.cur
}

func (r *CursorIDVendorsAutoPager[T]) Err() error {
	return r.err
}

func (r *CursorIDVendorsAutoPager[T]) Index() int {
	return r.run
}

type CursorIDUsers[T any] struct {
	Users []T `json:"users"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Users       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	cfg *requestconfig.RequestConfig
	res *http.Response
}

// Returns the unmodified JSON received from the API
func (r CursorIDUsers[T]) RawJSON() string { return r.JSON.raw }
func (r *CursorIDUsers[T]) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// GetNextPage returns the next page as defined by this pagination style. When
// there is no next page, this function will return a 'nil' for the page value, but
// will not return an error
func (r *CursorIDUsers[T]) GetNextPage() (res *CursorIDUsers[T], err error) {
	if len(r.Users) == 0 {
		return nil, nil
	}
	items := r.Users
	if items == nil || len(items) == 0 {
		return nil, nil
	}
	cfg := r.cfg.Clone(r.cfg.Context)
	value := reflect.ValueOf(items[len(items)-1])
	field := value.FieldByName("UserID")
	err = cfg.Apply(option.WithQuery("start_after", field.Interface().(string)))
	if err != nil {
		return nil, err
	}
	var raw *http.Response
	cfg.ResponseInto = &raw
	cfg.ResponseBodyInto = &res
	err = cfg.Execute()
	if err != nil {
		return nil, err
	}
	res.SetPageConfig(cfg, raw)
	return res, nil
}

func (r *CursorIDUsers[T]) SetPageConfig(cfg *requestconfig.RequestConfig, res *http.Response) {
	if r == nil {
		r = &CursorIDUsers[T]{}
	}
	r.cfg = cfg
	r.res = res
}

type CursorIDUsersAutoPager[T any] struct {
	page *CursorIDUsers[T]
	cur  T
	idx  int
	run  int
	err  error
	paramObj
}

func NewCursorIDUsersAutoPager[T any](page *CursorIDUsers[T], err error) *CursorIDUsersAutoPager[T] {
	return &CursorIDUsersAutoPager[T]{
		page: page,
		err:  err,
	}
}

func (r *CursorIDUsersAutoPager[T]) Next() bool {
	if r.page == nil || len(r.page.Users) == 0 {
		return false
	}
	if r.idx >= len(r.page.Users) {
		r.idx = 0
		r.page, r.err = r.page.GetNextPage()
		if r.err != nil || r.page == nil || len(r.page.Users) == 0 {
			return false
		}
	}
	r.cur = r.page.Users[r.idx]
	r.run += 1
	r.idx += 1
	return true
}

func (r *CursorIDUsersAutoPager[T]) Current() T {
	return r.cur
}

func (r *CursorIDUsersAutoPager[T]) Err() error {
	return r.err
}

func (r *CursorIDUsersAutoPager[T]) Index() int {
	return r.run
}

type CursorIDAccountStatements[T any] struct {
	Statements []T `json:"statements"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Statements  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	cfg *requestconfig.RequestConfig
	res *http.Response
}

// Returns the unmodified JSON received from the API
func (r CursorIDAccountStatements[T]) RawJSON() string { return r.JSON.raw }
func (r *CursorIDAccountStatements[T]) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// GetNextPage returns the next page as defined by this pagination style. When
// there is no next page, this function will return a 'nil' for the page value, but
// will not return an error
func (r *CursorIDAccountStatements[T]) GetNextPage() (res *CursorIDAccountStatements[T], err error) {
	if len(r.Statements) == 0 {
		return nil, nil
	}
	items := r.Statements
	if items == nil || len(items) == 0 {
		return nil, nil
	}
	cfg := r.cfg.Clone(r.cfg.Context)
	value := reflect.ValueOf(items[len(items)-1])
	field := value.FieldByName("ID")
	err = cfg.Apply(option.WithQuery("start_after", field.Interface().(string)))
	if err != nil {
		return nil, err
	}
	var raw *http.Response
	cfg.ResponseInto = &raw
	cfg.ResponseBodyInto = &res
	err = cfg.Execute()
	if err != nil {
		return nil, err
	}
	res.SetPageConfig(cfg, raw)
	return res, nil
}

func (r *CursorIDAccountStatements[T]) SetPageConfig(cfg *requestconfig.RequestConfig, res *http.Response) {
	if r == nil {
		r = &CursorIDAccountStatements[T]{}
	}
	r.cfg = cfg
	r.res = res
}

type CursorIDAccountStatementsAutoPager[T any] struct {
	page *CursorIDAccountStatements[T]
	cur  T
	idx  int
	run  int
	err  error
	paramObj
}

func NewCursorIDAccountStatementsAutoPager[T any](page *CursorIDAccountStatements[T], err error) *CursorIDAccountStatementsAutoPager[T] {
	return &CursorIDAccountStatementsAutoPager[T]{
		page: page,
		err:  err,
	}
}

func (r *CursorIDAccountStatementsAutoPager[T]) Next() bool {
	if r.page == nil || len(r.page.Statements) == 0 {
		return false
	}
	if r.idx >= len(r.page.Statements) {
		r.idx = 0
		r.page, r.err = r.page.GetNextPage()
		if r.err != nil || r.page == nil || len(r.page.Statements) == 0 {
			return false
		}
	}
	r.cur = r.page.Statements[r.idx]
	r.run += 1
	r.idx += 1
	return true
}

func (r *CursorIDAccountStatementsAutoPager[T]) Current() T {
	return r.cur
}

func (r *CursorIDAccountStatementsAutoPager[T]) Err() error {
	return r.err
}

func (r *CursorIDAccountStatementsAutoPager[T]) Index() int {
	return r.run
}

type CursorIDRecipientAttachments[T any] struct {
	Attachments []T `json:"attachments"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Attachments respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	cfg *requestconfig.RequestConfig
	res *http.Response
}

// Returns the unmodified JSON received from the API
func (r CursorIDRecipientAttachments[T]) RawJSON() string { return r.JSON.raw }
func (r *CursorIDRecipientAttachments[T]) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// GetNextPage returns the next page as defined by this pagination style. When
// there is no next page, this function will return a 'nil' for the page value, but
// will not return an error
func (r *CursorIDRecipientAttachments[T]) GetNextPage() (res *CursorIDRecipientAttachments[T], err error) {
	if len(r.Attachments) == 0 {
		return nil, nil
	}
	items := r.Attachments
	if items == nil || len(items) == 0 {
		return nil, nil
	}
	cfg := r.cfg.Clone(r.cfg.Context)
	value := reflect.ValueOf(items[len(items)-1])
	field := value.FieldByName("ID")
	err = cfg.Apply(option.WithQuery("start_after", field.Interface().(string)))
	if err != nil {
		return nil, err
	}
	var raw *http.Response
	cfg.ResponseInto = &raw
	cfg.ResponseBodyInto = &res
	err = cfg.Execute()
	if err != nil {
		return nil, err
	}
	res.SetPageConfig(cfg, raw)
	return res, nil
}

func (r *CursorIDRecipientAttachments[T]) SetPageConfig(cfg *requestconfig.RequestConfig, res *http.Response) {
	if r == nil {
		r = &CursorIDRecipientAttachments[T]{}
	}
	r.cfg = cfg
	r.res = res
}

type CursorIDRecipientAttachmentsAutoPager[T any] struct {
	page *CursorIDRecipientAttachments[T]
	cur  T
	idx  int
	run  int
	err  error
	paramObj
}

func NewCursorIDRecipientAttachmentsAutoPager[T any](page *CursorIDRecipientAttachments[T], err error) *CursorIDRecipientAttachmentsAutoPager[T] {
	return &CursorIDRecipientAttachmentsAutoPager[T]{
		page: page,
		err:  err,
	}
}

func (r *CursorIDRecipientAttachmentsAutoPager[T]) Next() bool {
	if r.page == nil || len(r.page.Attachments) == 0 {
		return false
	}
	if r.idx >= len(r.page.Attachments) {
		r.idx = 0
		r.page, r.err = r.page.GetNextPage()
		if r.err != nil || r.page == nil || len(r.page.Attachments) == 0 {
			return false
		}
	}
	r.cur = r.page.Attachments[r.idx]
	r.run += 1
	r.idx += 1
	return true
}

func (r *CursorIDRecipientAttachmentsAutoPager[T]) Current() T {
	return r.cur
}

func (r *CursorIDRecipientAttachmentsAutoPager[T]) Err() error {
	return r.err
}

func (r *CursorIDRecipientAttachmentsAutoPager[T]) Index() int {
	return r.run
}

type CursorIDRecipients[T any] struct {
	Recipients []T `json:"recipients"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Recipients  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	cfg *requestconfig.RequestConfig
	res *http.Response
}

// Returns the unmodified JSON received from the API
func (r CursorIDRecipients[T]) RawJSON() string { return r.JSON.raw }
func (r *CursorIDRecipients[T]) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// GetNextPage returns the next page as defined by this pagination style. When
// there is no next page, this function will return a 'nil' for the page value, but
// will not return an error
func (r *CursorIDRecipients[T]) GetNextPage() (res *CursorIDRecipients[T], err error) {
	if len(r.Recipients) == 0 {
		return nil, nil
	}
	items := r.Recipients
	if items == nil || len(items) == 0 {
		return nil, nil
	}
	cfg := r.cfg.Clone(r.cfg.Context)
	value := reflect.ValueOf(items[len(items)-1])
	field := value.FieldByName("ID")
	err = cfg.Apply(option.WithQuery("start_after", field.Interface().(string)))
	if err != nil {
		return nil, err
	}
	var raw *http.Response
	cfg.ResponseInto = &raw
	cfg.ResponseBodyInto = &res
	err = cfg.Execute()
	if err != nil {
		return nil, err
	}
	res.SetPageConfig(cfg, raw)
	return res, nil
}

func (r *CursorIDRecipients[T]) SetPageConfig(cfg *requestconfig.RequestConfig, res *http.Response) {
	if r == nil {
		r = &CursorIDRecipients[T]{}
	}
	r.cfg = cfg
	r.res = res
}

type CursorIDRecipientsAutoPager[T any] struct {
	page *CursorIDRecipients[T]
	cur  T
	idx  int
	run  int
	err  error
	paramObj
}

func NewCursorIDRecipientsAutoPager[T any](page *CursorIDRecipients[T], err error) *CursorIDRecipientsAutoPager[T] {
	return &CursorIDRecipientsAutoPager[T]{
		page: page,
		err:  err,
	}
}

func (r *CursorIDRecipientsAutoPager[T]) Next() bool {
	if r.page == nil || len(r.page.Recipients) == 0 {
		return false
	}
	if r.idx >= len(r.page.Recipients) {
		r.idx = 0
		r.page, r.err = r.page.GetNextPage()
		if r.err != nil || r.page == nil || len(r.page.Recipients) == 0 {
			return false
		}
	}
	r.cur = r.page.Recipients[r.idx]
	r.run += 1
	r.idx += 1
	return true
}

func (r *CursorIDRecipientsAutoPager[T]) Current() T {
	return r.cur
}

func (r *CursorIDRecipientsAutoPager[T]) Err() error {
	return r.err
}

func (r *CursorIDRecipientsAutoPager[T]) Index() int {
	return r.run
}

type CursorIDRecipientInvites[T any] struct {
	Invites []T `json:"invites"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Invites     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	cfg *requestconfig.RequestConfig
	res *http.Response
}

// Returns the unmodified JSON received from the API
func (r CursorIDRecipientInvites[T]) RawJSON() string { return r.JSON.raw }
func (r *CursorIDRecipientInvites[T]) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// GetNextPage returns the next page as defined by this pagination style. When
// there is no next page, this function will return a 'nil' for the page value, but
// will not return an error
func (r *CursorIDRecipientInvites[T]) GetNextPage() (res *CursorIDRecipientInvites[T], err error) {
	if len(r.Invites) == 0 {
		return nil, nil
	}
	items := r.Invites
	if items == nil || len(items) == 0 {
		return nil, nil
	}
	cfg := r.cfg.Clone(r.cfg.Context)
	value := reflect.ValueOf(items[len(items)-1])
	field := value.FieldByName("ID")
	err = cfg.Apply(option.WithQuery("start_after", field.Interface().(string)))
	if err != nil {
		return nil, err
	}
	var raw *http.Response
	cfg.ResponseInto = &raw
	cfg.ResponseBodyInto = &res
	err = cfg.Execute()
	if err != nil {
		return nil, err
	}
	res.SetPageConfig(cfg, raw)
	return res, nil
}

func (r *CursorIDRecipientInvites[T]) SetPageConfig(cfg *requestconfig.RequestConfig, res *http.Response) {
	if r == nil {
		r = &CursorIDRecipientInvites[T]{}
	}
	r.cfg = cfg
	r.res = res
}

type CursorIDRecipientInvitesAutoPager[T any] struct {
	page *CursorIDRecipientInvites[T]
	cur  T
	idx  int
	run  int
	err  error
	paramObj
}

func NewCursorIDRecipientInvitesAutoPager[T any](page *CursorIDRecipientInvites[T], err error) *CursorIDRecipientInvitesAutoPager[T] {
	return &CursorIDRecipientInvitesAutoPager[T]{
		page: page,
		err:  err,
	}
}

func (r *CursorIDRecipientInvitesAutoPager[T]) Next() bool {
	if r.page == nil || len(r.page.Invites) == 0 {
		return false
	}
	if r.idx >= len(r.page.Invites) {
		r.idx = 0
		r.page, r.err = r.page.GetNextPage()
		if r.err != nil || r.page == nil || len(r.page.Invites) == 0 {
			return false
		}
	}
	r.cur = r.page.Invites[r.idx]
	r.run += 1
	r.idx += 1
	return true
}

func (r *CursorIDRecipientInvitesAutoPager[T]) Current() T {
	return r.cur
}

func (r *CursorIDRecipientInvitesAutoPager[T]) Err() error {
	return r.err
}

func (r *CursorIDRecipientInvitesAutoPager[T]) Index() int {
	return r.run
}

type CursorIDArInvoices[T any] struct {
	Invoices []T `json:"invoices"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Invoices    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	cfg *requestconfig.RequestConfig
	res *http.Response
}

// Returns the unmodified JSON received from the API
func (r CursorIDArInvoices[T]) RawJSON() string { return r.JSON.raw }
func (r *CursorIDArInvoices[T]) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// GetNextPage returns the next page as defined by this pagination style. When
// there is no next page, this function will return a 'nil' for the page value, but
// will not return an error
func (r *CursorIDArInvoices[T]) GetNextPage() (res *CursorIDArInvoices[T], err error) {
	if len(r.Invoices) == 0 {
		return nil, nil
	}
	items := r.Invoices
	if items == nil || len(items) == 0 {
		return nil, nil
	}
	cfg := r.cfg.Clone(r.cfg.Context)
	value := reflect.ValueOf(items[len(items)-1])
	field := value.FieldByName("ID")
	err = cfg.Apply(option.WithQuery("start_after", field.Interface().(string)))
	if err != nil {
		return nil, err
	}
	var raw *http.Response
	cfg.ResponseInto = &raw
	cfg.ResponseBodyInto = &res
	err = cfg.Execute()
	if err != nil {
		return nil, err
	}
	res.SetPageConfig(cfg, raw)
	return res, nil
}

func (r *CursorIDArInvoices[T]) SetPageConfig(cfg *requestconfig.RequestConfig, res *http.Response) {
	if r == nil {
		r = &CursorIDArInvoices[T]{}
	}
	r.cfg = cfg
	r.res = res
}

type CursorIDArInvoicesAutoPager[T any] struct {
	page *CursorIDArInvoices[T]
	cur  T
	idx  int
	run  int
	err  error
	paramObj
}

func NewCursorIDArInvoicesAutoPager[T any](page *CursorIDArInvoices[T], err error) *CursorIDArInvoicesAutoPager[T] {
	return &CursorIDArInvoicesAutoPager[T]{
		page: page,
		err:  err,
	}
}

func (r *CursorIDArInvoicesAutoPager[T]) Next() bool {
	if r.page == nil || len(r.page.Invoices) == 0 {
		return false
	}
	if r.idx >= len(r.page.Invoices) {
		r.idx = 0
		r.page, r.err = r.page.GetNextPage()
		if r.err != nil || r.page == nil || len(r.page.Invoices) == 0 {
			return false
		}
	}
	r.cur = r.page.Invoices[r.idx]
	r.run += 1
	r.idx += 1
	return true
}

func (r *CursorIDArInvoicesAutoPager[T]) Current() T {
	return r.cur
}

func (r *CursorIDArInvoicesAutoPager[T]) Err() error {
	return r.err
}

func (r *CursorIDArInvoicesAutoPager[T]) Index() int {
	return r.run
}

type CursorIDArCustomers[T any] struct {
	Customers []T `json:"customers"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Customers   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	cfg *requestconfig.RequestConfig
	res *http.Response
}

// Returns the unmodified JSON received from the API
func (r CursorIDArCustomers[T]) RawJSON() string { return r.JSON.raw }
func (r *CursorIDArCustomers[T]) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// GetNextPage returns the next page as defined by this pagination style. When
// there is no next page, this function will return a 'nil' for the page value, but
// will not return an error
func (r *CursorIDArCustomers[T]) GetNextPage() (res *CursorIDArCustomers[T], err error) {
	if len(r.Customers) == 0 {
		return nil, nil
	}
	items := r.Customers
	if items == nil || len(items) == 0 {
		return nil, nil
	}
	cfg := r.cfg.Clone(r.cfg.Context)
	value := reflect.ValueOf(items[len(items)-1])
	field := value.FieldByName("ID")
	err = cfg.Apply(option.WithQuery("start_after", field.Interface().(string)))
	if err != nil {
		return nil, err
	}
	var raw *http.Response
	cfg.ResponseInto = &raw
	cfg.ResponseBodyInto = &res
	err = cfg.Execute()
	if err != nil {
		return nil, err
	}
	res.SetPageConfig(cfg, raw)
	return res, nil
}

func (r *CursorIDArCustomers[T]) SetPageConfig(cfg *requestconfig.RequestConfig, res *http.Response) {
	if r == nil {
		r = &CursorIDArCustomers[T]{}
	}
	r.cfg = cfg
	r.res = res
}

type CursorIDArCustomersAutoPager[T any] struct {
	page *CursorIDArCustomers[T]
	cur  T
	idx  int
	run  int
	err  error
	paramObj
}

func NewCursorIDArCustomersAutoPager[T any](page *CursorIDArCustomers[T], err error) *CursorIDArCustomersAutoPager[T] {
	return &CursorIDArCustomersAutoPager[T]{
		page: page,
		err:  err,
	}
}

func (r *CursorIDArCustomersAutoPager[T]) Next() bool {
	if r.page == nil || len(r.page.Customers) == 0 {
		return false
	}
	if r.idx >= len(r.page.Customers) {
		r.idx = 0
		r.page, r.err = r.page.GetNextPage()
		if r.err != nil || r.page == nil || len(r.page.Customers) == 0 {
			return false
		}
	}
	r.cur = r.page.Customers[r.idx]
	r.run += 1
	r.idx += 1
	return true
}

func (r *CursorIDArCustomersAutoPager[T]) Current() T {
	return r.cur
}

func (r *CursorIDArCustomersAutoPager[T]) Err() error {
	return r.err
}

func (r *CursorIDArCustomersAutoPager[T]) Index() int {
	return r.run
}

type CursorIDWebhooks[T any] struct {
	Webhooks []T `json:"webhooks"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Webhooks    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	cfg *requestconfig.RequestConfig
	res *http.Response
}

// Returns the unmodified JSON received from the API
func (r CursorIDWebhooks[T]) RawJSON() string { return r.JSON.raw }
func (r *CursorIDWebhooks[T]) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// GetNextPage returns the next page as defined by this pagination style. When
// there is no next page, this function will return a 'nil' for the page value, but
// will not return an error
func (r *CursorIDWebhooks[T]) GetNextPage() (res *CursorIDWebhooks[T], err error) {
	if len(r.Webhooks) == 0 {
		return nil, nil
	}
	items := r.Webhooks
	if items == nil || len(items) == 0 {
		return nil, nil
	}
	cfg := r.cfg.Clone(r.cfg.Context)
	value := reflect.ValueOf(items[len(items)-1])
	field := value.FieldByName("ID")
	err = cfg.Apply(option.WithQuery("start_after", field.Interface().(string)))
	if err != nil {
		return nil, err
	}
	var raw *http.Response
	cfg.ResponseInto = &raw
	cfg.ResponseBodyInto = &res
	err = cfg.Execute()
	if err != nil {
		return nil, err
	}
	res.SetPageConfig(cfg, raw)
	return res, nil
}

func (r *CursorIDWebhooks[T]) SetPageConfig(cfg *requestconfig.RequestConfig, res *http.Response) {
	if r == nil {
		r = &CursorIDWebhooks[T]{}
	}
	r.cfg = cfg
	r.res = res
}

type CursorIDWebhooksAutoPager[T any] struct {
	page *CursorIDWebhooks[T]
	cur  T
	idx  int
	run  int
	err  error
	paramObj
}

func NewCursorIDWebhooksAutoPager[T any](page *CursorIDWebhooks[T], err error) *CursorIDWebhooksAutoPager[T] {
	return &CursorIDWebhooksAutoPager[T]{
		page: page,
		err:  err,
	}
}

func (r *CursorIDWebhooksAutoPager[T]) Next() bool {
	if r.page == nil || len(r.page.Webhooks) == 0 {
		return false
	}
	if r.idx >= len(r.page.Webhooks) {
		r.idx = 0
		r.page, r.err = r.page.GetNextPage()
		if r.err != nil || r.page == nil || len(r.page.Webhooks) == 0 {
			return false
		}
	}
	r.cur = r.page.Webhooks[r.idx]
	r.run += 1
	r.idx += 1
	return true
}

func (r *CursorIDWebhooksAutoPager[T]) Current() T {
	return r.cur
}

func (r *CursorIDWebhooksAutoPager[T]) Err() error {
	return r.err
}

func (r *CursorIDWebhooksAutoPager[T]) Index() int {
	return r.run
}

type CursorIDCardsPagination[T any] struct {
	Cards []T `json:"cards"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Cards       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	cfg *requestconfig.RequestConfig
	res *http.Response
}

// Returns the unmodified JSON received from the API
func (r CursorIDCardsPagination[T]) RawJSON() string { return r.JSON.raw }
func (r *CursorIDCardsPagination[T]) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// GetNextPage returns the next page as defined by this pagination style. When
// there is no next page, this function will return a 'nil' for the page value, but
// will not return an error
func (r *CursorIDCardsPagination[T]) GetNextPage() (res *CursorIDCardsPagination[T], err error) {
	if len(r.Cards) == 0 {
		return nil, nil
	}
	items := r.Cards
	if items == nil || len(items) == 0 {
		return nil, nil
	}
	cfg := r.cfg.Clone(r.cfg.Context)
	value := reflect.ValueOf(items[len(items)-1])
	field := value.FieldByName("ID")
	err = cfg.Apply(option.WithQuery("start_after", field.Interface().(string)))
	if err != nil {
		return nil, err
	}
	var raw *http.Response
	cfg.ResponseInto = &raw
	cfg.ResponseBodyInto = &res
	err = cfg.Execute()
	if err != nil {
		return nil, err
	}
	res.SetPageConfig(cfg, raw)
	return res, nil
}

func (r *CursorIDCardsPagination[T]) SetPageConfig(cfg *requestconfig.RequestConfig, res *http.Response) {
	if r == nil {
		r = &CursorIDCardsPagination[T]{}
	}
	r.cfg = cfg
	r.res = res
}

type CursorIDCardsPaginationAutoPager[T any] struct {
	page *CursorIDCardsPagination[T]
	cur  T
	idx  int
	run  int
	err  error
	paramObj
}

func NewCursorIDCardsPaginationAutoPager[T any](page *CursorIDCardsPagination[T], err error) *CursorIDCardsPaginationAutoPager[T] {
	return &CursorIDCardsPaginationAutoPager[T]{
		page: page,
		err:  err,
	}
}

func (r *CursorIDCardsPaginationAutoPager[T]) Next() bool {
	if r.page == nil || len(r.page.Cards) == 0 {
		return false
	}
	if r.idx >= len(r.page.Cards) {
		r.idx = 0
		r.page, r.err = r.page.GetNextPage()
		if r.err != nil || r.page == nil || len(r.page.Cards) == 0 {
			return false
		}
	}
	r.cur = r.page.Cards[r.idx]
	r.run += 1
	r.idx += 1
	return true
}

func (r *CursorIDCardsPaginationAutoPager[T]) Current() T {
	return r.cur
}

func (r *CursorIDCardsPaginationAutoPager[T]) Err() error {
	return r.err
}

func (r *CursorIDCardsPaginationAutoPager[T]) Index() int {
	return r.run
}

type CursorIDBudgets[T any] struct {
	Budgets []T `json:"budgets"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Budgets     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	cfg *requestconfig.RequestConfig
	res *http.Response
}

// Returns the unmodified JSON received from the API
func (r CursorIDBudgets[T]) RawJSON() string { return r.JSON.raw }
func (r *CursorIDBudgets[T]) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// GetNextPage returns the next page as defined by this pagination style. When
// there is no next page, this function will return a 'nil' for the page value, but
// will not return an error
func (r *CursorIDBudgets[T]) GetNextPage() (res *CursorIDBudgets[T], err error) {
	if len(r.Budgets) == 0 {
		return nil, nil
	}
	items := r.Budgets
	if items == nil || len(items) == 0 {
		return nil, nil
	}
	cfg := r.cfg.Clone(r.cfg.Context)
	value := reflect.ValueOf(items[len(items)-1])
	field := value.FieldByName("ID")
	err = cfg.Apply(option.WithQuery("start_after", field.Interface().(string)))
	if err != nil {
		return nil, err
	}
	var raw *http.Response
	cfg.ResponseInto = &raw
	cfg.ResponseBodyInto = &res
	err = cfg.Execute()
	if err != nil {
		return nil, err
	}
	res.SetPageConfig(cfg, raw)
	return res, nil
}

func (r *CursorIDBudgets[T]) SetPageConfig(cfg *requestconfig.RequestConfig, res *http.Response) {
	if r == nil {
		r = &CursorIDBudgets[T]{}
	}
	r.cfg = cfg
	r.res = res
}

type CursorIDBudgetsAutoPager[T any] struct {
	page *CursorIDBudgets[T]
	cur  T
	idx  int
	run  int
	err  error
	paramObj
}

func NewCursorIDBudgetsAutoPager[T any](page *CursorIDBudgets[T], err error) *CursorIDBudgetsAutoPager[T] {
	return &CursorIDBudgetsAutoPager[T]{
		page: page,
		err:  err,
	}
}

func (r *CursorIDBudgetsAutoPager[T]) Next() bool {
	if r.page == nil || len(r.page.Budgets) == 0 {
		return false
	}
	if r.idx >= len(r.page.Budgets) {
		r.idx = 0
		r.page, r.err = r.page.GetNextPage()
		if r.err != nil || r.page == nil || len(r.page.Budgets) == 0 {
			return false
		}
	}
	r.cur = r.page.Budgets[r.idx]
	r.run += 1
	r.idx += 1
	return true
}

func (r *CursorIDBudgetsAutoPager[T]) Current() T {
	return r.cur
}

func (r *CursorIDBudgetsAutoPager[T]) Err() error {
	return r.err
}

func (r *CursorIDBudgetsAutoPager[T]) Index() int {
	return r.run
}

type CursorIDBudgetExpenditures[T any] struct {
	Expenditures []T `json:"expenditures"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Expenditures respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
	cfg *requestconfig.RequestConfig
	res *http.Response
}

// Returns the unmodified JSON received from the API
func (r CursorIDBudgetExpenditures[T]) RawJSON() string { return r.JSON.raw }
func (r *CursorIDBudgetExpenditures[T]) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// GetNextPage returns the next page as defined by this pagination style. When
// there is no next page, this function will return a 'nil' for the page value, but
// will not return an error
func (r *CursorIDBudgetExpenditures[T]) GetNextPage() (res *CursorIDBudgetExpenditures[T], err error) {
	if len(r.Expenditures) == 0 {
		return nil, nil
	}
	items := r.Expenditures
	if items == nil || len(items) == 0 {
		return nil, nil
	}
	cfg := r.cfg.Clone(r.cfg.Context)
	value := reflect.ValueOf(items[len(items)-1])
	field := value.FieldByName("ID")
	err = cfg.Apply(option.WithQuery("start_after", field.Interface().(string)))
	if err != nil {
		return nil, err
	}
	var raw *http.Response
	cfg.ResponseInto = &raw
	cfg.ResponseBodyInto = &res
	err = cfg.Execute()
	if err != nil {
		return nil, err
	}
	res.SetPageConfig(cfg, raw)
	return res, nil
}

func (r *CursorIDBudgetExpenditures[T]) SetPageConfig(cfg *requestconfig.RequestConfig, res *http.Response) {
	if r == nil {
		r = &CursorIDBudgetExpenditures[T]{}
	}
	r.cfg = cfg
	r.res = res
}

type CursorIDBudgetExpendituresAutoPager[T any] struct {
	page *CursorIDBudgetExpenditures[T]
	cur  T
	idx  int
	run  int
	err  error
	paramObj
}

func NewCursorIDBudgetExpendituresAutoPager[T any](page *CursorIDBudgetExpenditures[T], err error) *CursorIDBudgetExpendituresAutoPager[T] {
	return &CursorIDBudgetExpendituresAutoPager[T]{
		page: page,
		err:  err,
	}
}

func (r *CursorIDBudgetExpendituresAutoPager[T]) Next() bool {
	if r.page == nil || len(r.page.Expenditures) == 0 {
		return false
	}
	if r.idx >= len(r.page.Expenditures) {
		r.idx = 0
		r.page, r.err = r.page.GetNextPage()
		if r.err != nil || r.page == nil || len(r.page.Expenditures) == 0 {
			return false
		}
	}
	r.cur = r.page.Expenditures[r.idx]
	r.run += 1
	r.idx += 1
	return true
}

func (r *CursorIDBudgetExpendituresAutoPager[T]) Current() T {
	return r.cur
}

func (r *CursorIDBudgetExpendituresAutoPager[T]) Err() error {
	return r.err
}

func (r *CursorIDBudgetExpendituresAutoPager[T]) Index() int {
	return r.run
}

type CursorIDBudgetMembers[T any] struct {
	Members []T `json:"members"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Members     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	cfg *requestconfig.RequestConfig
	res *http.Response
}

// Returns the unmodified JSON received from the API
func (r CursorIDBudgetMembers[T]) RawJSON() string { return r.JSON.raw }
func (r *CursorIDBudgetMembers[T]) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// GetNextPage returns the next page as defined by this pagination style. When
// there is no next page, this function will return a 'nil' for the page value, but
// will not return an error
func (r *CursorIDBudgetMembers[T]) GetNextPage() (res *CursorIDBudgetMembers[T], err error) {
	if len(r.Members) == 0 {
		return nil, nil
	}
	items := r.Members
	if items == nil || len(items) == 0 {
		return nil, nil
	}
	cfg := r.cfg.Clone(r.cfg.Context)
	value := reflect.ValueOf(items[len(items)-1])
	field := value.FieldByName("OrgUserID")
	err = cfg.Apply(option.WithQuery("start_after", field.Interface().(string)))
	if err != nil {
		return nil, err
	}
	var raw *http.Response
	cfg.ResponseInto = &raw
	cfg.ResponseBodyInto = &res
	err = cfg.Execute()
	if err != nil {
		return nil, err
	}
	res.SetPageConfig(cfg, raw)
	return res, nil
}

func (r *CursorIDBudgetMembers[T]) SetPageConfig(cfg *requestconfig.RequestConfig, res *http.Response) {
	if r == nil {
		r = &CursorIDBudgetMembers[T]{}
	}
	r.cfg = cfg
	r.res = res
}

type CursorIDBudgetMembersAutoPager[T any] struct {
	page *CursorIDBudgetMembers[T]
	cur  T
	idx  int
	run  int
	err  error
	paramObj
}

func NewCursorIDBudgetMembersAutoPager[T any](page *CursorIDBudgetMembers[T], err error) *CursorIDBudgetMembersAutoPager[T] {
	return &CursorIDBudgetMembersAutoPager[T]{
		page: page,
		err:  err,
	}
}

func (r *CursorIDBudgetMembersAutoPager[T]) Next() bool {
	if r.page == nil || len(r.page.Members) == 0 {
		return false
	}
	if r.idx >= len(r.page.Members) {
		r.idx = 0
		r.page, r.err = r.page.GetNextPage()
		if r.err != nil || r.page == nil || len(r.page.Members) == 0 {
			return false
		}
	}
	r.cur = r.page.Members[r.idx]
	r.run += 1
	r.idx += 1
	return true
}

func (r *CursorIDBudgetMembersAutoPager[T]) Current() T {
	return r.cur
}

func (r *CursorIDBudgetMembersAutoPager[T]) Err() error {
	return r.err
}

func (r *CursorIDBudgetMembersAutoPager[T]) Index() int {
	return r.run
}

type CursorIDReceipts[T any] struct {
	Receipts []T `json:"receipts"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Receipts    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	cfg *requestconfig.RequestConfig
	res *http.Response
}

// Returns the unmodified JSON received from the API
func (r CursorIDReceipts[T]) RawJSON() string { return r.JSON.raw }
func (r *CursorIDReceipts[T]) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// GetNextPage returns the next page as defined by this pagination style. When
// there is no next page, this function will return a 'nil' for the page value, but
// will not return an error
func (r *CursorIDReceipts[T]) GetNextPage() (res *CursorIDReceipts[T], err error) {
	if len(r.Receipts) == 0 {
		return nil, nil
	}
	items := r.Receipts
	if items == nil || len(items) == 0 {
		return nil, nil
	}
	cfg := r.cfg.Clone(r.cfg.Context)
	value := reflect.ValueOf(items[len(items)-1])
	field := value.FieldByName("ID")
	err = cfg.Apply(option.WithQuery("start_after", field.Interface().(string)))
	if err != nil {
		return nil, err
	}
	var raw *http.Response
	cfg.ResponseInto = &raw
	cfg.ResponseBodyInto = &res
	err = cfg.Execute()
	if err != nil {
		return nil, err
	}
	res.SetPageConfig(cfg, raw)
	return res, nil
}

func (r *CursorIDReceipts[T]) SetPageConfig(cfg *requestconfig.RequestConfig, res *http.Response) {
	if r == nil {
		r = &CursorIDReceipts[T]{}
	}
	r.cfg = cfg
	r.res = res
}

type CursorIDReceiptsAutoPager[T any] struct {
	page *CursorIDReceipts[T]
	cur  T
	idx  int
	run  int
	err  error
	paramObj
}

func NewCursorIDReceiptsAutoPager[T any](page *CursorIDReceipts[T], err error) *CursorIDReceiptsAutoPager[T] {
	return &CursorIDReceiptsAutoPager[T]{
		page: page,
		err:  err,
	}
}

func (r *CursorIDReceiptsAutoPager[T]) Next() bool {
	if r.page == nil || len(r.page.Receipts) == 0 {
		return false
	}
	if r.idx >= len(r.page.Receipts) {
		r.idx = 0
		r.page, r.err = r.page.GetNextPage()
		if r.err != nil || r.page == nil || len(r.page.Receipts) == 0 {
			return false
		}
	}
	r.cur = r.page.Receipts[r.idx]
	r.run += 1
	r.idx += 1
	return true
}

func (r *CursorIDReceiptsAutoPager[T]) Current() T {
	return r.cur
}

func (r *CursorIDReceiptsAutoPager[T]) Err() error {
	return r.err
}

func (r *CursorIDReceiptsAutoPager[T]) Index() int {
	return r.run
}

type CursorIDReimbursements[T any] struct {
	Reimbursements []T `json:"reimbursements"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Reimbursements respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
	cfg *requestconfig.RequestConfig
	res *http.Response
}

// Returns the unmodified JSON received from the API
func (r CursorIDReimbursements[T]) RawJSON() string { return r.JSON.raw }
func (r *CursorIDReimbursements[T]) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// GetNextPage returns the next page as defined by this pagination style. When
// there is no next page, this function will return a 'nil' for the page value, but
// will not return an error
func (r *CursorIDReimbursements[T]) GetNextPage() (res *CursorIDReimbursements[T], err error) {
	if len(r.Reimbursements) == 0 {
		return nil, nil
	}
	items := r.Reimbursements
	if items == nil || len(items) == 0 {
		return nil, nil
	}
	cfg := r.cfg.Clone(r.cfg.Context)
	value := reflect.ValueOf(items[len(items)-1])
	field := value.FieldByName("ID")
	err = cfg.Apply(option.WithQuery("start_after", field.Interface().(string)))
	if err != nil {
		return nil, err
	}
	var raw *http.Response
	cfg.ResponseInto = &raw
	cfg.ResponseBodyInto = &res
	err = cfg.Execute()
	if err != nil {
		return nil, err
	}
	res.SetPageConfig(cfg, raw)
	return res, nil
}

func (r *CursorIDReimbursements[T]) SetPageConfig(cfg *requestconfig.RequestConfig, res *http.Response) {
	if r == nil {
		r = &CursorIDReimbursements[T]{}
	}
	r.cfg = cfg
	r.res = res
}

type CursorIDReimbursementsAutoPager[T any] struct {
	page *CursorIDReimbursements[T]
	cur  T
	idx  int
	run  int
	err  error
	paramObj
}

func NewCursorIDReimbursementsAutoPager[T any](page *CursorIDReimbursements[T], err error) *CursorIDReimbursementsAutoPager[T] {
	return &CursorIDReimbursementsAutoPager[T]{
		page: page,
		err:  err,
	}
}

func (r *CursorIDReimbursementsAutoPager[T]) Next() bool {
	if r.page == nil || len(r.page.Reimbursements) == 0 {
		return false
	}
	if r.idx >= len(r.page.Reimbursements) {
		r.idx = 0
		r.page, r.err = r.page.GetNextPage()
		if r.err != nil || r.page == nil || len(r.page.Reimbursements) == 0 {
			return false
		}
	}
	r.cur = r.page.Reimbursements[r.idx]
	r.run += 1
	r.idx += 1
	return true
}

func (r *CursorIDReimbursementsAutoPager[T]) Current() T {
	return r.cur
}

func (r *CursorIDReimbursementsAutoPager[T]) Err() error {
	return r.err
}

func (r *CursorIDReimbursementsAutoPager[T]) Index() int {
	return r.run
}

type CursorIDSpendRequests[T any] struct {
	SpendRequests []T `json:"spendRequests"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		SpendRequests respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
	cfg *requestconfig.RequestConfig
	res *http.Response
}

// Returns the unmodified JSON received from the API
func (r CursorIDSpendRequests[T]) RawJSON() string { return r.JSON.raw }
func (r *CursorIDSpendRequests[T]) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// GetNextPage returns the next page as defined by this pagination style. When
// there is no next page, this function will return a 'nil' for the page value, but
// will not return an error
func (r *CursorIDSpendRequests[T]) GetNextPage() (res *CursorIDSpendRequests[T], err error) {
	if len(r.SpendRequests) == 0 {
		return nil, nil
	}
	items := r.SpendRequests
	if items == nil || len(items) == 0 {
		return nil, nil
	}
	cfg := r.cfg.Clone(r.cfg.Context)
	value := reflect.ValueOf(items[len(items)-1])
	field := value.FieldByName("ID")
	err = cfg.Apply(option.WithQuery("start_after", field.Interface().(string)))
	if err != nil {
		return nil, err
	}
	var raw *http.Response
	cfg.ResponseInto = &raw
	cfg.ResponseBodyInto = &res
	err = cfg.Execute()
	if err != nil {
		return nil, err
	}
	res.SetPageConfig(cfg, raw)
	return res, nil
}

func (r *CursorIDSpendRequests[T]) SetPageConfig(cfg *requestconfig.RequestConfig, res *http.Response) {
	if r == nil {
		r = &CursorIDSpendRequests[T]{}
	}
	r.cfg = cfg
	r.res = res
}

type CursorIDSpendRequestsAutoPager[T any] struct {
	page *CursorIDSpendRequests[T]
	cur  T
	idx  int
	run  int
	err  error
	paramObj
}

func NewCursorIDSpendRequestsAutoPager[T any](page *CursorIDSpendRequests[T], err error) *CursorIDSpendRequestsAutoPager[T] {
	return &CursorIDSpendRequestsAutoPager[T]{
		page: page,
		err:  err,
	}
}

func (r *CursorIDSpendRequestsAutoPager[T]) Next() bool {
	if r.page == nil || len(r.page.SpendRequests) == 0 {
		return false
	}
	if r.idx >= len(r.page.SpendRequests) {
		r.idx = 0
		r.page, r.err = r.page.GetNextPage()
		if r.err != nil || r.page == nil || len(r.page.SpendRequests) == 0 {
			return false
		}
	}
	r.cur = r.page.SpendRequests[r.idx]
	r.run += 1
	r.idx += 1
	return true
}

func (r *CursorIDSpendRequestsAutoPager[T]) Current() T {
	return r.cur
}

func (r *CursorIDSpendRequestsAutoPager[T]) Err() error {
	return r.err
}

func (r *CursorIDSpendRequestsAutoPager[T]) Index() int {
	return r.run
}
