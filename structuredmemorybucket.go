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
// StructuredMemoryBucketService contains methods and other services that help with
// interacting with the bem API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewStructuredMemoryBucketService] method instead.
type StructuredMemoryBucketService struct {
	options []option.RequestOption
}

// NewStructuredMemoryBucketService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewStructuredMemoryBucketService(opts ...option.RequestOption) (r StructuredMemoryBucketService) {
	r = StructuredMemoryBucketService{}
	r.options = opts
	return
}

// Create a Memory Bucket
func (r *StructuredMemoryBucketService) New(ctx context.Context, body StructuredMemoryBucketNewParams, opts ...option.RequestOption) (res *MemoryBucket, err error) {
	opts = slices.Concat(r.options, opts)
	path := "v3/structured-memory/buckets"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Get a Memory Bucket
func (r *StructuredMemoryBucketService) Get(ctx context.Context, bucketKey string, opts ...option.RequestOption) (res *MemoryBucket, err error) {
	opts = slices.Concat(r.options, opts)
	if bucketKey == "" {
		err = errors.New("missing required bucketKey parameter")
		return nil, err
	}
	path := fmt.Sprintf("v3/structured-memory/buckets/%s", url.PathEscape(bucketKey))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// List Memory Buckets
func (r *StructuredMemoryBucketService) List(ctx context.Context, query StructuredMemoryBucketListParams, opts ...option.RequestOption) (res *pagination.MemoryBucketsPage[MemoryBucket], err error) {
	var raw *http.Response
	opts = slices.Concat(r.options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "v3/structured-memory/buckets"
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

// List Memory Buckets
func (r *StructuredMemoryBucketService) ListAutoPaging(ctx context.Context, query StructuredMemoryBucketListParams, opts ...option.RequestOption) *pagination.MemoryBucketsPageAutoPager[MemoryBucket] {
	return pagination.NewMemoryBucketsPageAutoPager(r.List(ctx, query, opts...))
}

// Delete a bucket and every live entry in it. The bucket key becomes free for a
// new bucket.
func (r *StructuredMemoryBucketService) Delete(ctx context.Context, bucketKey string, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if bucketKey == "" {
		err = errors.New("missing required bucketKey parameter")
		return err
	}
	path := fmt.Sprintf("v3/structured-memory/buckets/%s", url.PathEscape(bucketKey))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, nil, opts...)
	return err
}

// A bucket holds memory entries under a key you choose, for example one bucket per
// supplier or per claim. Bucket keys are unique among the live buckets of an
// environment.
type MemoryBucket struct {
	// Unique identifier of the bucket (`mbkt_...`).
	ID string `json:"id" api:"required"`
	// The date and time the bucket was created.
	CreatedAt time.Time `json:"createdAt" api:"required" format:"date-time"`
	// Key of the bucket: 1 to 128 letters, digits, underscores, or hyphens. Unique
	// among the live buckets of the environment.
	Key string `json:"key" api:"required"`
	// The date and time the bucket was last updated.
	UpdatedAt time.Time `json:"updatedAt" api:"required" format:"date-time"`
	// Human-readable name of the bucket. Omitted when the bucket has none.
	DisplayName string `json:"displayName"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		CreatedAt   respjson.Field
		Key         respjson.Field
		UpdatedAt   respjson.Field
		DisplayName respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MemoryBucket) RawJSON() string { return r.JSON.raw }
func (r *MemoryBucket) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type StructuredMemoryBucketNewParams struct {
	// Key of the bucket: 1 to 128 letters, digits, underscores, or hyphens. A live
	// bucket with the same key returns `409` with `MEMORY_BUCKET_KEY_TAKEN`.
	Key string `json:"key" api:"required"`
	// Optional human-readable name of the bucket.
	DisplayName param.Opt[string] `json:"displayName,omitzero"`
	paramObj
}

func (r StructuredMemoryBucketNewParams) MarshalJSON() (data []byte, err error) {
	type shadow StructuredMemoryBucketNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *StructuredMemoryBucketNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type StructuredMemoryBucketListParams struct {
	// Cursor: return buckets whose `key` sorts before this bucket key.
	EndingBefore param.Opt[string] `query:"endingBefore,omitzero" json:"-"`
	// Maximum number of buckets to return: 1 to 100. Default 50.
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// Cursor: return buckets whose `key` sorts after this bucket key.
	StartingAfter param.Opt[string] `query:"startingAfter,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [StructuredMemoryBucketListParams]'s query parameters as
// `url.Values`.
func (r StructuredMemoryBucketListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
