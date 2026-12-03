// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package pagination

import (
	"context"
	"fmt"
	"net/http"
	"reflect"

	"github.com/bem-team/bem-go-sdk/internal/apijson"
	"github.com/bem-team/bem-go-sdk/internal/requestconfig"
	"github.com/bem-team/bem-go-sdk/option"
	"github.com/bem-team/bem-go-sdk/packages/param"
	"github.com/bem-team/bem-go-sdk/packages/respjson"
)

// aliased to make [param.APIUnion] private when embedding
type paramUnion = param.APIUnion

// aliased to make [param.APIObject] private when embedding
type paramObj = param.APIObject

type FunctionsPage[T any] struct {
	Functions []T `json:"functions"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Functions   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	cfg *requestconfig.RequestConfig
	res *http.Response
}

// Returns the unmodified JSON received from the API
func (r FunctionsPage[T]) RawJSON() string { return r.JSON.raw }
func (r *FunctionsPage[T]) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// GetNextPage returns the next page as defined by this pagination style. When
// there is no next page, this function will return a 'nil' for the page value, but
// will not return an error
func (r *FunctionsPage[T]) GetNextPage() (res *FunctionsPage[T], err error) {
	if len(r.Functions) == 0 {
		return nil, nil
	}
	items := r.Functions
	if items == nil || len(items) == 0 {
		return nil, nil
	}
	cfg := r.cfg.Clone(r.cfg.Context)
	value := reflect.ValueOf(items[len(items)-1])
	field := value.FieldByName("FunctionID")
	err = cfg.Apply(option.WithQuery("startingAfter", field.Interface().(string)))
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

func (r *FunctionsPage[T]) SetPageConfig(cfg *requestconfig.RequestConfig, res *http.Response) {
	if r == nil {
		r = &FunctionsPage[T]{}
	}
	r.cfg = cfg
	r.res = res
}

type FunctionsPageAutoPager[T any] struct {
	page *FunctionsPage[T]
	cur  T
	idx  int
	run  int
	err  error
	paramObj
}

func NewFunctionsPageAutoPager[T any](page *FunctionsPage[T], err error) *FunctionsPageAutoPager[T] {
	return &FunctionsPageAutoPager[T]{
		page: page,
		err:  err,
	}
}

func (r *FunctionsPageAutoPager[T]) Next() bool {
	if r.page == nil || len(r.page.Functions) == 0 {
		return false
	}
	if r.idx >= len(r.page.Functions) {
		r.idx = 0
		r.page, r.err = r.page.GetNextPage()
		if r.err != nil || r.page == nil || len(r.page.Functions) == 0 {
			return false
		}
	}
	r.cur = r.page.Functions[r.idx]
	r.run += 1
	r.idx += 1
	return true
}

func (r *FunctionsPageAutoPager[T]) Current() T {
	return r.cur
}

func (r *FunctionsPageAutoPager[T]) Err() error {
	return r.err
}

func (r *FunctionsPageAutoPager[T]) Index() int {
	return r.run
}

type WorkflowsPage[T any] struct {
	Workflows []T `json:"workflows"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Workflows   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	cfg *requestconfig.RequestConfig
	res *http.Response
}

// Returns the unmodified JSON received from the API
func (r WorkflowsPage[T]) RawJSON() string { return r.JSON.raw }
func (r *WorkflowsPage[T]) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// GetNextPage returns the next page as defined by this pagination style. When
// there is no next page, this function will return a 'nil' for the page value, but
// will not return an error
func (r *WorkflowsPage[T]) GetNextPage() (res *WorkflowsPage[T], err error) {
	if len(r.Workflows) == 0 {
		return nil, nil
	}
	items := r.Workflows
	if items == nil || len(items) == 0 {
		return nil, nil
	}
	cfg := r.cfg.Clone(r.cfg.Context)
	value := reflect.ValueOf(items[len(items)-1])
	field := value.FieldByName("ID")
	err = cfg.Apply(option.WithQuery("startingAfter", field.Interface().(string)))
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

func (r *WorkflowsPage[T]) SetPageConfig(cfg *requestconfig.RequestConfig, res *http.Response) {
	if r == nil {
		r = &WorkflowsPage[T]{}
	}
	r.cfg = cfg
	r.res = res
}

type WorkflowsPageAutoPager[T any] struct {
	page *WorkflowsPage[T]
	cur  T
	idx  int
	run  int
	err  error
	paramObj
}

func NewWorkflowsPageAutoPager[T any](page *WorkflowsPage[T], err error) *WorkflowsPageAutoPager[T] {
	return &WorkflowsPageAutoPager[T]{
		page: page,
		err:  err,
	}
}

func (r *WorkflowsPageAutoPager[T]) Next() bool {
	if r.page == nil || len(r.page.Workflows) == 0 {
		return false
	}
	if r.idx >= len(r.page.Workflows) {
		r.idx = 0
		r.page, r.err = r.page.GetNextPage()
		if r.err != nil || r.page == nil || len(r.page.Workflows) == 0 {
			return false
		}
	}
	r.cur = r.page.Workflows[r.idx]
	r.run += 1
	r.idx += 1
	return true
}

func (r *WorkflowsPageAutoPager[T]) Current() T {
	return r.cur
}

func (r *WorkflowsPageAutoPager[T]) Err() error {
	return r.err
}

func (r *WorkflowsPageAutoPager[T]) Index() int {
	return r.run
}

type CallsPage[T any] struct {
	Calls []T `json:"calls"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Calls       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	cfg *requestconfig.RequestConfig
	res *http.Response
}

// Returns the unmodified JSON received from the API
func (r CallsPage[T]) RawJSON() string { return r.JSON.raw }
func (r *CallsPage[T]) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// GetNextPage returns the next page as defined by this pagination style. When
// there is no next page, this function will return a 'nil' for the page value, but
// will not return an error
func (r *CallsPage[T]) GetNextPage() (res *CallsPage[T], err error) {
	if len(r.Calls) == 0 {
		return nil, nil
	}
	items := r.Calls
	if items == nil || len(items) == 0 {
		return nil, nil
	}
	cfg := r.cfg.Clone(r.cfg.Context)
	value := reflect.ValueOf(items[len(items)-1])
	field := value.FieldByName("CallID")
	err = cfg.Apply(option.WithQuery("startingAfter", field.Interface().(string)))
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

func (r *CallsPage[T]) SetPageConfig(cfg *requestconfig.RequestConfig, res *http.Response) {
	if r == nil {
		r = &CallsPage[T]{}
	}
	r.cfg = cfg
	r.res = res
}

type CallsPageAutoPager[T any] struct {
	page *CallsPage[T]
	cur  T
	idx  int
	run  int
	err  error
	paramObj
}

func NewCallsPageAutoPager[T any](page *CallsPage[T], err error) *CallsPageAutoPager[T] {
	return &CallsPageAutoPager[T]{
		page: page,
		err:  err,
	}
}

func (r *CallsPageAutoPager[T]) Next() bool {
	if r.page == nil || len(r.page.Calls) == 0 {
		return false
	}
	if r.idx >= len(r.page.Calls) {
		r.idx = 0
		r.page, r.err = r.page.GetNextPage()
		if r.err != nil || r.page == nil || len(r.page.Calls) == 0 {
			return false
		}
	}
	r.cur = r.page.Calls[r.idx]
	r.run += 1
	r.idx += 1
	return true
}

func (r *CallsPageAutoPager[T]) Current() T {
	return r.cur
}

func (r *CallsPageAutoPager[T]) Err() error {
	return r.err
}

func (r *CallsPageAutoPager[T]) Index() int {
	return r.run
}

type OutputsPage[T any] struct {
	Outputs []T `json:"outputs"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Outputs     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	cfg *requestconfig.RequestConfig
	res *http.Response
}

// Returns the unmodified JSON received from the API
func (r OutputsPage[T]) RawJSON() string { return r.JSON.raw }
func (r *OutputsPage[T]) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// GetNextPage returns the next page as defined by this pagination style. When
// there is no next page, this function will return a 'nil' for the page value, but
// will not return an error
func (r *OutputsPage[T]) GetNextPage() (res *OutputsPage[T], err error) {
	if len(r.Outputs) == 0 {
		return nil, nil
	}
	items := r.Outputs
	if items == nil || len(items) == 0 {
		return nil, nil
	}
	cfg := r.cfg.Clone(r.cfg.Context)
	value := reflect.ValueOf(items[len(items)-1])
	field := value.FieldByName("EventID")
	err = cfg.Apply(option.WithQuery("startingAfter", field.Interface().(string)))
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

func (r *OutputsPage[T]) SetPageConfig(cfg *requestconfig.RequestConfig, res *http.Response) {
	if r == nil {
		r = &OutputsPage[T]{}
	}
	r.cfg = cfg
	r.res = res
}

type OutputsPageAutoPager[T any] struct {
	page *OutputsPage[T]
	cur  T
	idx  int
	run  int
	err  error
	paramObj
}

func NewOutputsPageAutoPager[T any](page *OutputsPage[T], err error) *OutputsPageAutoPager[T] {
	return &OutputsPageAutoPager[T]{
		page: page,
		err:  err,
	}
}

func (r *OutputsPageAutoPager[T]) Next() bool {
	if r.page == nil || len(r.page.Outputs) == 0 {
		return false
	}
	if r.idx >= len(r.page.Outputs) {
		r.idx = 0
		r.page, r.err = r.page.GetNextPage()
		if r.err != nil || r.page == nil || len(r.page.Outputs) == 0 {
			return false
		}
	}
	r.cur = r.page.Outputs[r.idx]
	r.run += 1
	r.idx += 1
	return true
}

func (r *OutputsPageAutoPager[T]) Current() T {
	return r.cur
}

func (r *OutputsPageAutoPager[T]) Err() error {
	return r.err
}

func (r *OutputsPageAutoPager[T]) Index() int {
	return r.run
}

type ErrorsPage[T any] struct {
	Errors []T `json:"errors"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Errors      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	cfg *requestconfig.RequestConfig
	res *http.Response
}

// Returns the unmodified JSON received from the API
func (r ErrorsPage[T]) RawJSON() string { return r.JSON.raw }
func (r *ErrorsPage[T]) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// GetNextPage returns the next page as defined by this pagination style. When
// there is no next page, this function will return a 'nil' for the page value, but
// will not return an error
func (r *ErrorsPage[T]) GetNextPage() (res *ErrorsPage[T], err error) {
	if len(r.Errors) == 0 {
		return nil, nil
	}
	items := r.Errors
	if items == nil || len(items) == 0 {
		return nil, nil
	}
	cfg := r.cfg.Clone(r.cfg.Context)
	value := reflect.ValueOf(items[len(items)-1])
	field := value.FieldByName("EventID")
	err = cfg.Apply(option.WithQuery("startingAfter", field.Interface().(string)))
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

func (r *ErrorsPage[T]) SetPageConfig(cfg *requestconfig.RequestConfig, res *http.Response) {
	if r == nil {
		r = &ErrorsPage[T]{}
	}
	r.cfg = cfg
	r.res = res
}

type ErrorsPageAutoPager[T any] struct {
	page *ErrorsPage[T]
	cur  T
	idx  int
	run  int
	err  error
	paramObj
}

func NewErrorsPageAutoPager[T any](page *ErrorsPage[T], err error) *ErrorsPageAutoPager[T] {
	return &ErrorsPageAutoPager[T]{
		page: page,
		err:  err,
	}
}

func (r *ErrorsPageAutoPager[T]) Next() bool {
	if r.page == nil || len(r.page.Errors) == 0 {
		return false
	}
	if r.idx >= len(r.page.Errors) {
		r.idx = 0
		r.page, r.err = r.page.GetNextPage()
		if r.err != nil || r.page == nil || len(r.page.Errors) == 0 {
			return false
		}
	}
	r.cur = r.page.Errors[r.idx]
	r.run += 1
	r.idx += 1
	return true
}

func (r *ErrorsPageAutoPager[T]) Current() T {
	return r.cur
}

func (r *ErrorsPageAutoPager[T]) Err() error {
	return r.err
}

func (r *ErrorsPageAutoPager[T]) Index() int {
	return r.run
}

type WorkflowVersionsPage[T any] struct {
	Versions []T `json:"versions"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Versions    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	cfg *requestconfig.RequestConfig
	res *http.Response
}

// Returns the unmodified JSON received from the API
func (r WorkflowVersionsPage[T]) RawJSON() string { return r.JSON.raw }
func (r *WorkflowVersionsPage[T]) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// GetNextPage returns the next page as defined by this pagination style. When
// there is no next page, this function will return a 'nil' for the page value, but
// will not return an error
func (r *WorkflowVersionsPage[T]) GetNextPage() (res *WorkflowVersionsPage[T], err error) {
	if len(r.Versions) == 0 {
		return nil, nil
	}
	items := r.Versions
	if items == nil || len(items) == 0 {
		return nil, nil
	}
	cfg := r.cfg.Clone(r.cfg.Context)
	value := reflect.ValueOf(items[len(items)-1])
	field := value.FieldByName("VersionNum")
	err = cfg.Apply(option.WithQuery("startingAfter", field.Interface().(string)))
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

func (r *WorkflowVersionsPage[T]) SetPageConfig(cfg *requestconfig.RequestConfig, res *http.Response) {
	if r == nil {
		r = &WorkflowVersionsPage[T]{}
	}
	r.cfg = cfg
	r.res = res
}

type WorkflowVersionsPageAutoPager[T any] struct {
	page *WorkflowVersionsPage[T]
	cur  T
	idx  int
	run  int
	err  error
	paramObj
}

func NewWorkflowVersionsPageAutoPager[T any](page *WorkflowVersionsPage[T], err error) *WorkflowVersionsPageAutoPager[T] {
	return &WorkflowVersionsPageAutoPager[T]{
		page: page,
		err:  err,
	}
}

func (r *WorkflowVersionsPageAutoPager[T]) Next() bool {
	if r.page == nil || len(r.page.Versions) == 0 {
		return false
	}
	if r.idx >= len(r.page.Versions) {
		r.idx = 0
		r.page, r.err = r.page.GetNextPage()
		if r.err != nil || r.page == nil || len(r.page.Versions) == 0 {
			return false
		}
	}
	r.cur = r.page.Versions[r.idx]
	r.run += 1
	r.idx += 1
	return true
}

func (r *WorkflowVersionsPageAutoPager[T]) Current() T {
	return r.cur
}

func (r *WorkflowVersionsPageAutoPager[T]) Err() error {
	return r.err
}

func (r *WorkflowVersionsPageAutoPager[T]) Index() int {
	return r.run
}

type ViewsPage[T any] struct {
	Views []T `json:"views"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Views       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	cfg *requestconfig.RequestConfig
	res *http.Response
}

// Returns the unmodified JSON received from the API
func (r ViewsPage[T]) RawJSON() string { return r.JSON.raw }
func (r *ViewsPage[T]) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// GetNextPage returns the next page as defined by this pagination style. When
// there is no next page, this function will return a 'nil' for the page value, but
// will not return an error
func (r *ViewsPage[T]) GetNextPage() (res *ViewsPage[T], err error) {
	if len(r.Views) == 0 {
		return nil, nil
	}
	items := r.Views
	if items == nil || len(items) == 0 {
		return nil, nil
	}
	cfg := r.cfg.Clone(r.cfg.Context)
	value := reflect.ValueOf(items[len(items)-1])
	field := value.FieldByName("ViewID")
	err = cfg.Apply(option.WithQuery("startingAfter", field.Interface().(string)))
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

func (r *ViewsPage[T]) SetPageConfig(cfg *requestconfig.RequestConfig, res *http.Response) {
	if r == nil {
		r = &ViewsPage[T]{}
	}
	r.cfg = cfg
	r.res = res
}

type ViewsPageAutoPager[T any] struct {
	page *ViewsPage[T]
	cur  T
	idx  int
	run  int
	err  error
	paramObj
}

func NewViewsPageAutoPager[T any](page *ViewsPage[T], err error) *ViewsPageAutoPager[T] {
	return &ViewsPageAutoPager[T]{
		page: page,
		err:  err,
	}
}

func (r *ViewsPageAutoPager[T]) Next() bool {
	if r.page == nil || len(r.page.Views) == 0 {
		return false
	}
	if r.idx >= len(r.page.Views) {
		r.idx = 0
		r.page, r.err = r.page.GetNextPage()
		if r.err != nil || r.page == nil || len(r.page.Views) == 0 {
			return false
		}
	}
	r.cur = r.page.Views[r.idx]
	r.run += 1
	r.idx += 1
	return true
}

func (r *ViewsPageAutoPager[T]) Current() T {
	return r.cur
}

func (r *ViewsPageAutoPager[T]) Err() error {
	return r.err
}

func (r *ViewsPageAutoPager[T]) Index() int {
	return r.run
}

type BucketsPage[T any] struct {
	Buckets []T `json:"buckets"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Buckets     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	cfg *requestconfig.RequestConfig
	res *http.Response
}

// Returns the unmodified JSON received from the API
func (r BucketsPage[T]) RawJSON() string { return r.JSON.raw }
func (r *BucketsPage[T]) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// GetNextPage returns the next page as defined by this pagination style. When
// there is no next page, this function will return a 'nil' for the page value, but
// will not return an error
func (r *BucketsPage[T]) GetNextPage() (res *BucketsPage[T], err error) {
	if len(r.Buckets) == 0 {
		return nil, nil
	}
	items := r.Buckets
	if items == nil || len(items) == 0 {
		return nil, nil
	}
	cfg := r.cfg.Clone(r.cfg.Context)
	value := reflect.ValueOf(items[len(items)-1])
	field := value.FieldByName("BucketID")
	err = cfg.Apply(option.WithQuery("startingAfter", field.Interface().(string)))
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

func (r *BucketsPage[T]) SetPageConfig(cfg *requestconfig.RequestConfig, res *http.Response) {
	if r == nil {
		r = &BucketsPage[T]{}
	}
	r.cfg = cfg
	r.res = res
}

type BucketsPageAutoPager[T any] struct {
	page *BucketsPage[T]
	cur  T
	idx  int
	run  int
	err  error
	paramObj
}

func NewBucketsPageAutoPager[T any](page *BucketsPage[T], err error) *BucketsPageAutoPager[T] {
	return &BucketsPageAutoPager[T]{
		page: page,
		err:  err,
	}
}

func (r *BucketsPageAutoPager[T]) Next() bool {
	if r.page == nil || len(r.page.Buckets) == 0 {
		return false
	}
	if r.idx >= len(r.page.Buckets) {
		r.idx = 0
		r.page, r.err = r.page.GetNextPage()
		if r.err != nil || r.page == nil || len(r.page.Buckets) == 0 {
			return false
		}
	}
	r.cur = r.page.Buckets[r.idx]
	r.run += 1
	r.idx += 1
	return true
}

func (r *BucketsPageAutoPager[T]) Current() T {
	return r.cur
}

func (r *BucketsPageAutoPager[T]) Err() error {
	return r.err
}

func (r *BucketsPageAutoPager[T]) Index() int {
	return r.run
}

type MemoryBucketsPage[T any] struct {
	Buckets []T `json:"buckets"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Buckets     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	cfg *requestconfig.RequestConfig
	res *http.Response
}

// Returns the unmodified JSON received from the API
func (r MemoryBucketsPage[T]) RawJSON() string { return r.JSON.raw }
func (r *MemoryBucketsPage[T]) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// GetNextPage returns the next page as defined by this pagination style. When
// there is no next page, this function will return a 'nil' for the page value, but
// will not return an error
func (r *MemoryBucketsPage[T]) GetNextPage() (res *MemoryBucketsPage[T], err error) {
	if len(r.Buckets) == 0 {
		return nil, nil
	}
	items := r.Buckets
	if items == nil || len(items) == 0 {
		return nil, nil
	}
	cfg := r.cfg.Clone(r.cfg.Context)
	value := reflect.ValueOf(items[len(items)-1])
	field := value.FieldByName("Key")
	err = cfg.Apply(option.WithQuery("startingAfter", field.Interface().(string)))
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

func (r *MemoryBucketsPage[T]) SetPageConfig(cfg *requestconfig.RequestConfig, res *http.Response) {
	if r == nil {
		r = &MemoryBucketsPage[T]{}
	}
	r.cfg = cfg
	r.res = res
}

type MemoryBucketsPageAutoPager[T any] struct {
	page *MemoryBucketsPage[T]
	cur  T
	idx  int
	run  int
	err  error
	paramObj
}

func NewMemoryBucketsPageAutoPager[T any](page *MemoryBucketsPage[T], err error) *MemoryBucketsPageAutoPager[T] {
	return &MemoryBucketsPageAutoPager[T]{
		page: page,
		err:  err,
	}
}

func (r *MemoryBucketsPageAutoPager[T]) Next() bool {
	if r.page == nil || len(r.page.Buckets) == 0 {
		return false
	}
	if r.idx >= len(r.page.Buckets) {
		r.idx = 0
		r.page, r.err = r.page.GetNextPage()
		if r.err != nil || r.page == nil || len(r.page.Buckets) == 0 {
			return false
		}
	}
	r.cur = r.page.Buckets[r.idx]
	r.run += 1
	r.idx += 1
	return true
}

func (r *MemoryBucketsPageAutoPager[T]) Current() T {
	return r.cur
}

func (r *MemoryBucketsPageAutoPager[T]) Err() error {
	return r.err
}

func (r *MemoryBucketsPageAutoPager[T]) Index() int {
	return r.run
}

type MemoryKindsPage[T any] struct {
	Kinds []T `json:"kinds"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Kinds       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	cfg *requestconfig.RequestConfig
	res *http.Response
}

// Returns the unmodified JSON received from the API
func (r MemoryKindsPage[T]) RawJSON() string { return r.JSON.raw }
func (r *MemoryKindsPage[T]) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// GetNextPage returns the next page as defined by this pagination style. When
// there is no next page, this function will return a 'nil' for the page value, but
// will not return an error
func (r *MemoryKindsPage[T]) GetNextPage() (res *MemoryKindsPage[T], err error) {
	if len(r.Kinds) == 0 {
		return nil, nil
	}
	items := r.Kinds
	if items == nil || len(items) == 0 {
		return nil, nil
	}
	cfg := r.cfg.Clone(r.cfg.Context)
	value := reflect.ValueOf(items[len(items)-1])
	field := value.FieldByName("Name")
	err = cfg.Apply(option.WithQuery("startingAfter", field.Interface().(string)))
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

func (r *MemoryKindsPage[T]) SetPageConfig(cfg *requestconfig.RequestConfig, res *http.Response) {
	if r == nil {
		r = &MemoryKindsPage[T]{}
	}
	r.cfg = cfg
	r.res = res
}

type MemoryKindsPageAutoPager[T any] struct {
	page *MemoryKindsPage[T]
	cur  T
	idx  int
	run  int
	err  error
	paramObj
}

func NewMemoryKindsPageAutoPager[T any](page *MemoryKindsPage[T], err error) *MemoryKindsPageAutoPager[T] {
	return &MemoryKindsPageAutoPager[T]{
		page: page,
		err:  err,
	}
}

func (r *MemoryKindsPageAutoPager[T]) Next() bool {
	if r.page == nil || len(r.page.Kinds) == 0 {
		return false
	}
	if r.idx >= len(r.page.Kinds) {
		r.idx = 0
		r.page, r.err = r.page.GetNextPage()
		if r.err != nil || r.page == nil || len(r.page.Kinds) == 0 {
			return false
		}
	}
	r.cur = r.page.Kinds[r.idx]
	r.run += 1
	r.idx += 1
	return true
}

func (r *MemoryKindsPageAutoPager[T]) Current() T {
	return r.cur
}

func (r *MemoryKindsPageAutoPager[T]) Err() error {
	return r.err
}

func (r *MemoryKindsPageAutoPager[T]) Index() int {
	return r.run
}

type MemoryEntriesPage[T any] struct {
	Entries []T `json:"entries"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Entries     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	cfg *requestconfig.RequestConfig
	res *http.Response
}

// Returns the unmodified JSON received from the API
func (r MemoryEntriesPage[T]) RawJSON() string { return r.JSON.raw }
func (r *MemoryEntriesPage[T]) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// GetNextPage returns the next page as defined by this pagination style. When
// there is no next page, this function will return a 'nil' for the page value, but
// will not return an error
func (r *MemoryEntriesPage[T]) GetNextPage() (res *MemoryEntriesPage[T], err error) {
	if len(r.Entries) == 0 {
		return nil, nil
	}
	items := r.Entries
	if items == nil || len(items) == 0 {
		return nil, nil
	}
	cfg := r.cfg.Clone(r.cfg.Context)
	value := reflect.ValueOf(items[len(items)-1])
	field := value.FieldByName("Key")
	err = cfg.Apply(option.WithQuery("startingAfter", field.Interface().(string)))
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

func (r *MemoryEntriesPage[T]) SetPageConfig(cfg *requestconfig.RequestConfig, res *http.Response) {
	if r == nil {
		r = &MemoryEntriesPage[T]{}
	}
	r.cfg = cfg
	r.res = res
}

type MemoryEntriesPageAutoPager[T any] struct {
	page *MemoryEntriesPage[T]
	cur  T
	idx  int
	run  int
	err  error
	paramObj
}

func NewMemoryEntriesPageAutoPager[T any](page *MemoryEntriesPage[T], err error) *MemoryEntriesPageAutoPager[T] {
	return &MemoryEntriesPageAutoPager[T]{
		page: page,
		err:  err,
	}
}

func (r *MemoryEntriesPageAutoPager[T]) Next() bool {
	if r.page == nil || len(r.page.Entries) == 0 {
		return false
	}
	if r.idx >= len(r.page.Entries) {
		r.idx = 0
		r.page, r.err = r.page.GetNextPage()
		if r.err != nil || r.page == nil || len(r.page.Entries) == 0 {
			return false
		}
	}
	r.cur = r.page.Entries[r.idx]
	r.run += 1
	r.idx += 1
	return true
}

func (r *MemoryEntriesPageAutoPager[T]) Current() T {
	return r.cur
}

func (r *MemoryEntriesPageAutoPager[T]) Err() error {
	return r.err
}

func (r *MemoryEntriesPageAutoPager[T]) Index() int {
	return r.run
}

type CollectionsPage[T any] struct {
	Collections []T   `json:"collections"`
	Page        int64 `json:"page"`
	TotalPages  int64 `json:"totalPages"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Collections respjson.Field
		Page        respjson.Field
		TotalPages  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	cfg *requestconfig.RequestConfig
	res *http.Response
}

// Returns the unmodified JSON received from the API
func (r CollectionsPage[T]) RawJSON() string { return r.JSON.raw }
func (r *CollectionsPage[T]) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// GetNextPage returns the next page as defined by this pagination style. When
// there is no next page, this function will return a 'nil' for the page value, but
// will not return an error
func (r *CollectionsPage[T]) GetNextPage() (res *CollectionsPage[T], err error) {
	if len(r.Collections) == 0 {
		return nil, nil
	}
	currentPage := r.Page
	if r.TotalPages > 0 && currentPage >= r.TotalPages {
		return nil, nil
	}
	cfg := r.cfg.Clone(context.Background())
	query := cfg.Request.URL.Query()
	query.Set("page", fmt.Sprintf("%d", currentPage+1))
	cfg.Request.URL.RawQuery = query.Encode()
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

func (r *CollectionsPage[T]) SetPageConfig(cfg *requestconfig.RequestConfig, res *http.Response) {
	if r == nil {
		r = &CollectionsPage[T]{}
	}
	r.cfg = cfg
	r.res = res
}

type CollectionsPageAutoPager[T any] struct {
	page *CollectionsPage[T]
	cur  T
	idx  int
	run  int
	err  error
	paramObj
}

func NewCollectionsPageAutoPager[T any](page *CollectionsPage[T], err error) *CollectionsPageAutoPager[T] {
	return &CollectionsPageAutoPager[T]{
		page: page,
		err:  err,
	}
}

func (r *CollectionsPageAutoPager[T]) Next() bool {
	if r.page == nil || len(r.page.Collections) == 0 {
		return false
	}
	if r.idx >= len(r.page.Collections) {
		r.idx = 0
		r.page, r.err = r.page.GetNextPage()
		if r.err != nil || r.page == nil || len(r.page.Collections) == 0 {
			return false
		}
	}
	r.cur = r.page.Collections[r.idx]
	r.run += 1
	r.idx += 1
	return true
}

func (r *CollectionsPageAutoPager[T]) Current() T {
	return r.cur
}

func (r *CollectionsPageAutoPager[T]) Err() error {
	return r.err
}

func (r *CollectionsPageAutoPager[T]) Index() int {
	return r.run
}
