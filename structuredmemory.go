// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package bem

import (
	"github.com/bem-team/bem-go-sdk/internal/apijson"
	"github.com/bem-team/bem-go-sdk/option"
	"github.com/bem-team/bem-go-sdk/packages/respjson"
)

// StructuredMemoryService contains methods and other services that help with
// interacting with the bem API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewStructuredMemoryService] method instead.
type StructuredMemoryService struct {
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
	Buckets StructuredMemoryBucketService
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
	Kinds StructuredMemoryKindService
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
	Entries StructuredMemoryEntryService
}

// NewStructuredMemoryService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewStructuredMemoryService(opts ...option.RequestOption) (r StructuredMemoryService) {
	r = StructuredMemoryService{}
	r.options = opts
	r.Buckets = NewStructuredMemoryBucketService(opts...)
	r.Kinds = NewStructuredMemoryKindService(opts...)
	r.Entries = NewStructuredMemoryEntryService(opts...)
	return
}

// The file of a memory entry, as responses return it.
type MemoryEntryFile struct {
	// Type of the file.
	//
	// Any of "pdf", "png", "jpeg", "heic", "heif", "webp".
	InputType MemoryEntryFileType `json:"inputType" api:"required"`
	// Short-lived link that downloads the file. Each response signs a new link.
	// Omitted when bem could not sign a link; request the entry again to get one.
	DownloadURL string `json:"downloadURL" format:"uri"`
	// Name of the file as it was uploaded. Omitted when the upload had no name.
	Name string `json:"name"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		InputType   respjson.Field
		DownloadURL respjson.Field
		Name        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MemoryEntryFile) RawJSON() string { return r.JSON.raw }
func (r *MemoryEntryFile) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Type of an entry file. bem can add types to this list.
type MemoryEntryFileType string

const (
	MemoryEntryFileTypePdf  MemoryEntryFileType = "pdf"
	MemoryEntryFileTypePng  MemoryEntryFileType = "png"
	MemoryEntryFileTypeJpeg MemoryEntryFileType = "jpeg"
	MemoryEntryFileTypeHeic MemoryEntryFileType = "heic"
	MemoryEntryFileTypeHeif MemoryEntryFileType = "heif"
	MemoryEntryFileTypeWebp MemoryEntryFileType = "webp"
)

// A memory entry as it was when it was read or saved. A Read Capture and a
// `write_memory` event carry entries in this shape.
type MemoryEntrySnapshot struct {
	// Unique identifier of the entry (`ment_...`).
	ID string `json:"id" api:"required"`
	// Attributes of the entry. Object keys come back in storage order, which can
	// differ from the order they were sent.
	Attributes any `json:"attributes" api:"required"`
	// Key of the bucket that holds the entry.
	BucketKey string `json:"bucketKey" api:"required"`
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
func (r MemoryEntrySnapshot) RawJSON() string { return r.JSON.raw }
func (r *MemoryEntrySnapshot) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
