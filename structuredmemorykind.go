// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package bem

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"slices"
	"time"

	"github.com/bem-team/bem-go-sdk/internal/apijson"
	"github.com/bem-team/bem-go-sdk/internal/apiquery"
	"github.com/bem-team/bem-go-sdk/internal/requestconfig"
	"github.com/bem-team/bem-go-sdk/option"
	"github.com/bem-team/bem-go-sdk/packages/pagination"
	"github.com/bem-team/bem-go-sdk/packages/param"
	"github.com/bem-team/bem-go-sdk/packages/respjson"
)

// Structured Memory stores typed records, called entries, that a workflow can read
// as context and write as results.
//
//   - A **bucket** groups entries under a key you choose, such as one bucket per
//     supplier (`supplier-1042`).
//   - A **kind** names a category of entry, such as `supplier-profile` or `invoice`.
//     Each kind has numbered versions. A version fixes the JSON Schema that entry
//     `attributes` must match, and its file rule says whether each entry holds one
//     file (a PDF or an image).
//   - An **entry** is identified by its bucket, its kind, and its key (`INV-2041`).
//     Entries are write-once: to replace one, delete it and create it again.
//
// A workflow uses memory through two function types. A `read_memory` node sends
// the entries a call selects to an Extract as context. A `write_memory` node saves
// the Extract output as a new entry and produces a `write_memory` event. A call
// names what it reads and where it writes in its `memory` input, with Memory URIs
// such as `bem://memory/buckets/supplier-1042?kind=invoice`.
//
// Lists page by key: pass the last `key` (or `name` for kinds) of a page as
// `startingAfter` to get the next page, or the first as `endingBefore` to get the
// previous page. `limit` is 1 to 100, default 50.
//
// A failed request returns a body such as
// `{"error": "memory bucket \"supplier-1042\" not found", "code": "MEMORY_BUCKET_NOT_FOUND"}`.
// `MemoryErrorV3` lists the codes.
//
// StructuredMemoryKindService contains methods and other services that help with
// interacting with the bem API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewStructuredMemoryKindService] method instead.
type StructuredMemoryKindService struct {
	options []option.RequestOption
	// Structured Memory stores typed records, called entries, that a workflow can read
	// as context and write as results.
	//
	//   - A **bucket** groups entries under a key you choose, such as one bucket per
	//     supplier (`supplier-1042`).
	//   - A **kind** names a category of entry, such as `supplier-profile` or `invoice`.
	//     Each kind has numbered versions. A version fixes the JSON Schema that entry
	//     `attributes` must match, and its file rule says whether each entry holds one
	//     file (a PDF or an image).
	//   - An **entry** is identified by its bucket, its kind, and its key (`INV-2041`).
	//     Entries are write-once: to replace one, delete it and create it again.
	//
	// A workflow uses memory through two function types. A `read_memory` node sends
	// the entries a call selects to an Extract as context. A `write_memory` node saves
	// the Extract output as a new entry and produces a `write_memory` event. A call
	// names what it reads and where it writes in its `memory` input, with Memory URIs
	// such as `bem://memory/buckets/supplier-1042?kind=invoice`.
	//
	// Lists page by key: pass the last `key` (or `name` for kinds) of a page as
	// `startingAfter` to get the next page, or the first as `endingBefore` to get the
	// previous page. `limit` is 1 to 100, default 50.
	//
	// A failed request returns a body such as
	// `{"error": "memory bucket \"supplier-1042\" not found", "code": "MEMORY_BUCKET_NOT_FOUND"}`.
	// `MemoryErrorV3` lists the codes.
	Versions StructuredMemoryKindVersionService
}

// NewStructuredMemoryKindService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewStructuredMemoryKindService(opts ...option.RequestOption) (r StructuredMemoryKindService) {
	r = StructuredMemoryKindService{}
	r.options = opts
	r.Versions = NewStructuredMemoryKindVersionService(opts...)
	return
}

// Create a kind and its version 1.
func (r *StructuredMemoryKindService) New(ctx context.Context, body StructuredMemoryKindNewParams, opts ...option.RequestOption) (res *MemoryKind, err error) {
	opts = slices.Concat(r.options, opts)
	path := "v3/structured-memory/kinds"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// List Memory Kinds
func (r *StructuredMemoryKindService) List(ctx context.Context, query StructuredMemoryKindListParams, opts ...option.RequestOption) (res *pagination.MemoryKindsPage[MemoryKind], err error) {
	var raw *http.Response
	opts = slices.Concat(r.options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "v3/structured-memory/kinds"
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

// List Memory Kinds
func (r *StructuredMemoryKindService) ListAutoPaging(ctx context.Context, query StructuredMemoryKindListParams, opts ...option.RequestOption) *pagination.MemoryKindsPageAutoPager[MemoryKind] {
	return pagination.NewMemoryKindsPageAutoPager(r.List(ctx, query, opts...))
}

// A kind is a named category of memory entry, such as `supplier-profile` or
// `invoice`. Each kind has numbered versions; a version fixes the attributes
// schema and the file rule of the entries saved under it. Kind names are unique in
// an environment.
type MemoryKind struct {
	// Unique identifier of the kind (`mknd_...`).
	ID string `json:"id" api:"required"`
	// The date and time the kind was created.
	CreatedAt time.Time `json:"createdAt" api:"required" format:"date-time"`
	// Number of the newest version of the kind. Version numbers start at 1.
	LatestVersionNum int64 `json:"latestVersionNum" api:"required"`
	// Name of the kind: 1 to 128 letters, digits, underscores, or hyphens. Unique in
	// the environment.
	Name string `json:"name" api:"required"`
	// The date and time the kind was last updated.
	UpdatedAt time.Time `json:"updatedAt" api:"required" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID               respjson.Field
		CreatedAt        respjson.Field
		LatestVersionNum respjson.Field
		Name             respjson.Field
		UpdatedAt        respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MemoryKind) RawJSON() string { return r.JSON.raw }
func (r *MemoryKind) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The file rule of a kind version. When a version has a file rule, every entry of
// that version holds exactly one file, of a type that `inputTypes` lists. A rule
// with no `inputTypes`, an empty `inputTypes`, or any other member returns `400`
// with `MEMORY_REQUEST_INVALID`.
type MemoryKindFileRule struct {
	// Entry file types that this version accepts: one or more. `jfif` and `jpg` are
	// accepted as `jpeg`.
	InputTypes []MemoryEntryFileType `json:"inputTypes" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		InputTypes  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MemoryKindFileRule) RawJSON() string { return r.JSON.raw }
func (r *MemoryKindFileRule) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this MemoryKindFileRule to a MemoryKindFileRuleParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// MemoryKindFileRuleParam.Overrides()
func (r MemoryKindFileRule) ToParam() MemoryKindFileRuleParam {
	return param.Override[MemoryKindFileRuleParam](json.RawMessage(r.RawJSON()))
}

// The file rule of a kind version. When a version has a file rule, every entry of
// that version holds exactly one file, of a type that `inputTypes` lists. A rule
// with no `inputTypes`, an empty `inputTypes`, or any other member returns `400`
// with `MEMORY_REQUEST_INVALID`.
//
// The property InputTypes is required.
type MemoryKindFileRuleParam struct {
	// Entry file types that this version accepts: one or more. `jfif` and `jpg` are
	// accepted as `jpeg`.
	InputTypes []MemoryEntryFileType `json:"inputTypes,omitzero" api:"required"`
	paramObj
}

func (r MemoryKindFileRuleParam) MarshalJSON() (data []byte, err error) {
	type shadow MemoryKindFileRuleParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *MemoryKindFileRuleParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type StructuredMemoryKindNewParams struct {
	// JSON Schema that the `attributes` of every entry of version 1 must match. The
	// root must be an object, and the schema follows the same rules as an Extract
	// function's `outputSchema`. A schema that breaks these rules returns `400` with
	// `MEMORY_REQUEST_INVALID`, and `error` names `attributesSchema`.
	//
	// Responses return the schema's object keys in storage order, which can differ
	// from the order you sent.
	AttributesSchema any `json:"attributesSchema,omitzero" api:"required"`
	// Name of the kind: 1 to 128 letters, digits, underscores, or hyphens. A kind with
	// the same name returns `409` with `MEMORY_KIND_NAME_TAKEN`.
	Name string `json:"name" api:"required"`
	// File rule of version 1. Omit it when entries of this version hold no file. Set
	// it, with the accepted types in `inputTypes`, when every entry of this version
	// must hold one file.
	File MemoryKindFileRuleParam `json:"file,omitzero"`
	paramObj
}

func (r StructuredMemoryKindNewParams) MarshalJSON() (data []byte, err error) {
	type shadow StructuredMemoryKindNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *StructuredMemoryKindNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type StructuredMemoryKindListParams struct {
	// Cursor: return kinds whose `name` sorts before this kind name.
	EndingBefore param.Opt[string] `query:"endingBefore,omitzero" json:"-"`
	// Maximum number of kinds to return: 1 to 100. Default 50.
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// Cursor: return kinds whose `name` sorts after this kind name.
	StartingAfter param.Opt[string] `query:"startingAfter,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [StructuredMemoryKindListParams]'s query parameters as
// `url.Values`.
func (r StructuredMemoryKindListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
