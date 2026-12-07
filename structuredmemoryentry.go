// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package bem

import (
	"context"
	"errors"
	"fmt"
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
// StructuredMemoryEntryService contains methods and other services that help with
// interacting with the bem API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewStructuredMemoryEntryService] method instead.
type StructuredMemoryEntryService struct {
	options []option.RequestOption
}

// NewStructuredMemoryEntryService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewStructuredMemoryEntryService(opts ...option.RequestOption) (r StructuredMemoryEntryService) {
	r = StructuredMemoryEntryService{}
	r.options = opts
	return
}

// Create an entry in a bucket. The attributes must match the schema of the kind
// version named in the body, and the kind version's file rule decides whether the
// entry holds a file.
//
// Send the body as JSON, with the file base64-encoded in `file.inputContent`. An
// entry is write-once: no request changes it after it is saved.
func (r *StructuredMemoryEntryService) New(ctx context.Context, bucketKey string, body StructuredMemoryEntryNewParams, opts ...option.RequestOption) (res *MemoryEntry, err error) {
	opts = slices.Concat(r.options, opts)
	if bucketKey == "" {
		err = errors.New("missing required bucketKey parameter")
		return nil, err
	}
	path := fmt.Sprintf("v3/structured-memory/buckets/%s/entries", url.PathEscape(bucketKey))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Get a Memory Entry
func (r *StructuredMemoryEntryService) Get(ctx context.Context, entryKey string, query StructuredMemoryEntryGetParams, opts ...option.RequestOption) (res *MemoryEntry, err error) {
	opts = slices.Concat(r.options, opts)
	if query.BucketKey == "" {
		err = errors.New("missing required bucketKey parameter")
		return nil, err
	}
	if query.KindName == "" {
		err = errors.New("missing required kindName parameter")
		return nil, err
	}
	if entryKey == "" {
		err = errors.New("missing required entryKey parameter")
		return nil, err
	}
	path := fmt.Sprintf("v3/structured-memory/buckets/%s/kinds/%s/entries/%s", url.PathEscape(query.BucketKey), url.PathEscape(query.KindName), url.PathEscape(entryKey))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// List Memory Entries
func (r *StructuredMemoryEntryService) List(ctx context.Context, kindName string, params StructuredMemoryEntryListParams, opts ...option.RequestOption) (res *pagination.MemoryEntriesPage[MemoryEntry], err error) {
	var raw *http.Response
	opts = slices.Concat(r.options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	if params.BucketKey == "" {
		err = errors.New("missing required bucketKey parameter")
		return nil, err
	}
	if kindName == "" {
		err = errors.New("missing required kindName parameter")
		return nil, err
	}
	path := fmt.Sprintf("v3/structured-memory/buckets/%s/kinds/%s/entries", url.PathEscape(params.BucketKey), url.PathEscape(kindName))
	cfg, err := requestconfig.NewRequestConfig(ctx, http.MethodGet, path, params, &res, opts...)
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

// List Memory Entries
func (r *StructuredMemoryEntryService) ListAutoPaging(ctx context.Context, kindName string, params StructuredMemoryEntryListParams, opts ...option.RequestOption) *pagination.MemoryEntriesPageAutoPager[MemoryEntry] {
	return pagination.NewMemoryEntriesPageAutoPager(r.List(ctx, kindName, params, opts...))
}

// Delete an entry. Its key becomes free for a new entry of the same kind in the
// bucket.
func (r *StructuredMemoryEntryService) Delete(ctx context.Context, entryKey string, body StructuredMemoryEntryDeleteParams, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if body.BucketKey == "" {
		err = errors.New("missing required bucketKey parameter")
		return err
	}
	if body.KindName == "" {
		err = errors.New("missing required kindName parameter")
		return err
	}
	if entryKey == "" {
		err = errors.New("missing required entryKey parameter")
		return err
	}
	path := fmt.Sprintf("v3/structured-memory/buckets/%s/kinds/%s/entries/%s", url.PathEscape(body.BucketKey), url.PathEscape(body.KindName), url.PathEscape(entryKey))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, nil, opts...)
	return err
}

// A live memory entry. An entry is identified by its bucket, its kind, and its
// key. Entries are write-once: no request changes a saved entry. To replace one,
// delete it and create it again.
type MemoryEntry struct {
	// Unique identifier of the entry (`ment_...`).
	ID string `json:"id" api:"required"`
	// Attributes of the entry. Object keys come back in storage order, which can
	// differ from the order they were sent.
	Attributes any `json:"attributes" api:"required"`
	// Key of the bucket that holds the entry.
	BucketKey string `json:"bucketKey" api:"required"`
	// The date and time the entry was created.
	CreatedAt time.Time `json:"createdAt" api:"required" format:"date-time"`
	// Key of the entry: 1 to 256 letters, digits, underscores, hyphens, or periods,
	// other than `.` and `..`.
	Key string `json:"key" api:"required"`
	// Name of the entry's kind.
	KindName string `json:"kindName" api:"required"`
	// Number of the kind version whose schema the attributes match.
	KindVersionNum int64 `json:"kindVersionNum" api:"required"`
	// File of the entry. Omitted when the entry holds no file.
	File MemoryEntryFile `json:"file"`
	// ID of the workflow call whose Write Memory function saved the entry. Omitted for
	// an entry created through the API.
	ProducingCallID string `json:"producingCallID"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID              respjson.Field
		Attributes      respjson.Field
		BucketKey       respjson.Field
		CreatedAt       respjson.Field
		Key             respjson.Field
		KindName        respjson.Field
		KindVersionNum  respjson.Field
		File            respjson.Field
		ProducingCallID respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MemoryEntry) RawJSON() string { return r.JSON.raw }
func (r *MemoryEntry) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type StructuredMemoryEntryNewParams struct {
	// Attributes of the entry. They must match the kind version's `attributesSchema`,
	// or the request returns `400` with `MEMORY_ATTRIBUTES_INVALID`.
	Attributes any `json:"attributes,omitzero" api:"required"`
	// Key of the entry: 1 to 256 letters, digits, underscores, hyphens, or periods,
	// other than `.` and `..`. A live entry of the same kind with the same key in the
	// bucket returns `409` with `MEMORY_IDENTITY_OCCUPIED`.
	Key string `json:"key" api:"required"`
	// Name of the entry's kind. An unknown kind returns `400` with
	// `MEMORY_KIND_NOT_FOUND`.
	KindName string `json:"kindName" api:"required"`
	// Number of the kind version the attributes must match. An unknown version returns
	// `400` with `MEMORY_KIND_VERSION_NOT_FOUND`.
	KindVersionNum int64 `json:"kindVersionNum" api:"required"`
	// File of the entry. Required when the kind version has a file rule, and refused
	// when it has none; either mistake returns `400` with `MEMORY_FILE_INVALID`.
	File StructuredMemoryEntryNewParamsFile `json:"file,omitzero"`
	paramObj
}

func (r StructuredMemoryEntryNewParams) MarshalJSON() (data []byte, err error) {
	type shadow StructuredMemoryEntryNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *StructuredMemoryEntryNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// File of the entry. Required when the kind version has a file rule, and refused
// when it has none; either mistake returns `400` with `MEMORY_FILE_INVALID`.
//
// The properties InputContent, InputType are required.
type StructuredMemoryEntryNewParamsFile struct {
	// Base64-encoded file content, at most 50 MB once decoded. The bytes must be a
	// file of `inputType`. In the Bem CLI, use `@path/to/file` to embed the file
	// automatically.
	InputContent string `json:"inputContent" api:"required"`
	// Type of the file. The kind version's file rule must accept it. `jfif` and `jpg`
	// are accepted as `jpeg`.
	//
	// Any of "pdf", "png", "jpeg", "heic", "heif", "webp".
	InputType MemoryEntryFileType `json:"inputType,omitzero" api:"required"`
	// Name of the file, used when the file is downloaded. At most 255 bytes, with no
	// control characters.
	Name param.Opt[string] `json:"name,omitzero"`
	paramObj
}

func (r StructuredMemoryEntryNewParamsFile) MarshalJSON() (data []byte, err error) {
	type shadow StructuredMemoryEntryNewParamsFile
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *StructuredMemoryEntryNewParamsFile) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type StructuredMemoryEntryGetParams struct {
	BucketKey string `path:"bucketKey" api:"required" json:"-"`
	KindName  string `path:"kindName" api:"required" json:"-"`
	paramObj
}

type StructuredMemoryEntryListParams struct {
	BucketKey string `path:"bucketKey" api:"required" json:"-"`
	// Cursor: return entries whose `key` sorts before this entry key.
	EndingBefore param.Opt[string] `query:"endingBefore,omitzero" json:"-"`
	// Maximum number of entries to return: 1 to 100. Default 50.
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// Cursor: return entries whose `key` sorts after this entry key.
	StartingAfter param.Opt[string] `query:"startingAfter,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [StructuredMemoryEntryListParams]'s query parameters as
// `url.Values`.
func (r StructuredMemoryEntryListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type StructuredMemoryEntryDeleteParams struct {
	BucketKey string `path:"bucketKey" api:"required" json:"-"`
	KindName  string `path:"kindName" api:"required" json:"-"`
	paramObj
}
