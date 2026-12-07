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
	"github.com/bem-team/bem-go-sdk/internal/requestconfig"
	"github.com/bem-team/bem-go-sdk/option"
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
// StructuredMemoryKindVersionService contains methods and other services that help
// with interacting with the bem API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewStructuredMemoryKindVersionService] method instead.
type StructuredMemoryKindVersionService struct {
	options []option.RequestOption
}

// NewStructuredMemoryKindVersionService generates a new service that applies the
// given options to each request. These options are applied after the parent
// client's options (if there is one), and before any request-specific options.
func NewStructuredMemoryKindVersionService(opts ...option.RequestOption) (r StructuredMemoryKindVersionService) {
	r = StructuredMemoryKindVersionService{}
	r.options = opts
	return
}

// Create the next version of a kind. The new version's number is the kind's
// `latestVersionNum` plus one. Existing entries keep the version they were saved
// under.
func (r *StructuredMemoryKindVersionService) New(ctx context.Context, kindName string, body StructuredMemoryKindVersionNewParams, opts ...option.RequestOption) (res *MemoryKindVersion, err error) {
	opts = slices.Concat(r.options, opts)
	if kindName == "" {
		err = errors.New("missing required kindName parameter")
		return nil, err
	}
	path := fmt.Sprintf("v3/structured-memory/kinds/%s/versions", url.PathEscape(kindName))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Get a Memory Kind Version
func (r *StructuredMemoryKindVersionService) Get(ctx context.Context, versionNum int64, query StructuredMemoryKindVersionGetParams, opts ...option.RequestOption) (res *MemoryKindVersion, err error) {
	opts = slices.Concat(r.options, opts)
	if query.KindName == "" {
		err = errors.New("missing required kindName parameter")
		return nil, err
	}
	path := fmt.Sprintf("v3/structured-memory/kinds/%s/versions/%v", url.PathEscape(query.KindName), versionNum)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// One version of a kind. A version never changes after it is created: to change a
// kind's schema or file rule, create a new version.
type MemoryKindVersion struct {
	// Unique identifier of the kind version (`mkndv_...`).
	ID string `json:"id" api:"required"`
	// JSON Schema that the `attributes` of every entry of this version match. Object
	// keys come back in storage order, which can differ from the order they were sent.
	AttributesSchema any `json:"attributesSchema" api:"required"`
	// The date and time the version was created.
	CreatedAt time.Time `json:"createdAt" api:"required" format:"date-time"`
	// Name of the kind this version belongs to.
	KindName string `json:"kindName" api:"required"`
	// Number of this version within its kind. Starts at 1.
	VersionNum int64 `json:"versionNum" api:"required"`
	// File rule of this version. Omitted when entries of this version hold no file.
	File MemoryKindFileRule `json:"file"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID               respjson.Field
		AttributesSchema respjson.Field
		CreatedAt        respjson.Field
		KindName         respjson.Field
		VersionNum       respjson.Field
		File             respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MemoryKindVersion) RawJSON() string { return r.JSON.raw }
func (r *MemoryKindVersion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type StructuredMemoryKindVersionNewParams struct {
	// JSON Schema that the `attributes` of every entry of the new version must match.
	// The root must be an object, and the schema follows the same rules as an Extract
	// function's `outputSchema`. A schema that breaks these rules returns `400` with
	// `MEMORY_REQUEST_INVALID`, and `error` names `attributesSchema`.
	AttributesSchema any `json:"attributesSchema,omitzero" api:"required"`
	// File rule of the new version. Omit it when entries of this version hold no file.
	// Set it, with the accepted types in `inputTypes`, when every entry of this
	// version must hold one file.
	File MemoryKindFileRuleParam `json:"file,omitzero"`
	paramObj
}

func (r StructuredMemoryKindVersionNewParams) MarshalJSON() (data []byte, err error) {
	type shadow StructuredMemoryKindVersionNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *StructuredMemoryKindVersionNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type StructuredMemoryKindVersionGetParams struct {
	KindName string `path:"kindName" api:"required" json:"-"`
	paramObj
}
