// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package bem

import (
	"context"
	"encoding/json"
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

// Workflows orchestrate one or more functions into a directed acyclic graph (DAG)
// for document processing.
//
// Use these endpoints to create, update, list, and manage workflows, and to invoke
// them with file input via `POST /v3/workflows/{workflowName}/call`.
//
// The call endpoint accepts files as either multipart form data or JSON with
// base64-encoded content. In the Bem CLI, use `@path/to/file` inside JSON values
// to automatically read and encode files:
//
// ```
//
//	bem workflows call --workflow-name my-workflow \
//	  --input.single-file '{"inputContent": "@file.pdf", "inputType": "pdf"}' \
//	  --wait
//
// ```
//
// WorkflowService contains methods and other services that help with interacting
// with the bem API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewWorkflowService] method instead.
type WorkflowService struct {
	options []option.RequestOption
	// Workflows orchestrate one or more functions into a directed acyclic graph (DAG)
	// for document processing.
	//
	// Use these endpoints to create, update, list, and manage workflows, and to invoke
	// them with file input via `POST /v3/workflows/{workflowName}/call`.
	//
	// The call endpoint accepts files as either multipart form data or JSON with
	// base64-encoded content. In the Bem CLI, use `@path/to/file` inside JSON values
	// to automatically read and encode files:
	//
	// ```
	//
	//	bem workflows call --workflow-name my-workflow \
	//	  --input.single-file '{"inputContent": "@file.pdf", "inputType": "pdf"}' \
	//	  --wait
	//
	// ```
	Versions WorkflowVersionService
}

// NewWorkflowService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewWorkflowService(opts ...option.RequestOption) (r WorkflowService) {
	r = WorkflowService{}
	r.options = opts
	r.Versions = NewWorkflowVersionService(opts...)
	return
}

// **Create a workflow.**
//
// A workflow is a directed acyclic graph of nodes (each pointing at a function)
// with one entry point (`mainNodeName`). The graph runs end-to-end on every call.
//
// ## Required structure
//
//   - `name`: unique within the environment, alphanumeric plus hyphens and
//     underscores.
//   - `mainNodeName`: must match one of the `nodes[].name` values, and must not be
//     the destination of any edge.
//   - `nodes`: at least one. Each node has a unique `name` and a `function`
//     reference (by `functionName` or `functionID`, optionally pinned to a
//     `versionNum`).
//   - `edges`: optional for single-node workflows. For branching sources (Classify,
//     semantic Split), each edge carries a `destinationName` matching a
//     `classifications[].name` or `itemClasses[].name` on the source function.
//
// The created workflow is at `versionNum: 1`. Subsequent
// `PATCH /v3/workflows/{workflowName}` calls produce new versions.
//
// ## Common patterns
//
//   - **Single-node**: one extract/classify function, no edges.
//   - **Sequential**: extract → enrich → payload_shaping (linear edges).
//   - **Branching**: classify → multiple extracts (one edge per classification
//     name).
//   - **Split-then-process**: split → multiple extracts (one edge per item class).
//
// See [Workflows explained](/guide/workflows-explained) for end-to-end examples of
// each pattern.
func (r *WorkflowService) New(ctx context.Context, body WorkflowNewParams, opts ...option.RequestOption) (res *Workflow, err error) {
	var env WorkflowNewResponseEnvelope
	opts = slices.Concat(r.options, opts)
	path := "v3/workflows"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Workflow
	return res, nil
}

// **Retrieve a workflow's current version by name.**
//
// Returns the full workflow record: `currentVersionNum`, `mainNodeName`, the
// `nodes` array (with each node's function reference and pinned `versionNum` if
// any), and the `edges` array. To inspect a historical version, use
// `GET /v3/workflows/{workflowName}/versions/{versionNum}`.
func (r *WorkflowService) Get(ctx context.Context, workflowName string, opts ...option.RequestOption) (res *WorkflowGetResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if workflowName == "" {
		err = errors.New("missing required workflowName parameter")
		return nil, err
	}
	path := fmt.Sprintf("v3/workflows/%s", url.PathEscape(workflowName))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// **Update a workflow. Updates create a new version.**
//
// The previous version remains addressable and immutable. Pending and running
// calls captured at the old version continue against it; new calls run against the
// new version.
//
// ## Topology updates
//
// To change the graph you must provide `mainNodeName`, `nodes`, AND `edges`
// together — partial topology updates are rejected. The full graph is replaced
// atomically.
//
// ## Metadata-only updates
//
// Omit all three fields to update only `displayName`, `tags`, or `name` while
// keeping the topology of the current version.
//
// ## Reverting
//
// To roll back, fetch the desired prior version and resubmit its
// `mainNodeName`/`nodes`/`edges` as a new update. Versions themselves are
// immutable — there is no "pin to version N" operation at the workflow level (use
// `nodes[].function.versionNum` to pin individual functions).
func (r *WorkflowService) Update(ctx context.Context, workflowName string, body WorkflowUpdateParams, opts ...option.RequestOption) (res *WorkflowUpdateResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if workflowName == "" {
		err = errors.New("missing required workflowName parameter")
		return nil, err
	}
	path := fmt.Sprintf("v3/workflows/%s", url.PathEscape(workflowName))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, body, &res, opts...)
	return res, err
}

// **List workflows in the current environment.**
//
// Returns each workflow's current version, including its node graph and main node.
// Combine filters freely — they AND together.
//
// ## Filtering
//
//   - `workflowIDs` / `workflowNames`: exact-match identity filters.
//   - `displayName`: case-insensitive substring match.
//   - `tags`: returns workflows tagged with any of the supplied tags.
//   - `functionIDs` / `functionNames`: returns only workflows that reference the
//     named functions in any node. Useful for "which workflows depend on this
//     function?" lookups before changing or deleting a function.
//   - `functionIDVersionNums` / `functionNameVersionNums`: the same lookup narrowed
//     to nodes pinned to a specific function version.
//
// ## Pagination
//
// Cursor-based with `startingAfter` and `endingBefore` (workflowIDs). Default
// limit 50, maximum 100.
func (r *WorkflowService) List(ctx context.Context, query WorkflowListParams, opts ...option.RequestOption) (res *pagination.WorkflowsPage[Workflow], err error) {
	var raw *http.Response
	opts = slices.Concat(r.options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "v3/workflows"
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

// **List workflows in the current environment.**
//
// Returns each workflow's current version, including its node graph and main node.
// Combine filters freely — they AND together.
//
// ## Filtering
//
//   - `workflowIDs` / `workflowNames`: exact-match identity filters.
//   - `displayName`: case-insensitive substring match.
//   - `tags`: returns workflows tagged with any of the supplied tags.
//   - `functionIDs` / `functionNames`: returns only workflows that reference the
//     named functions in any node. Useful for "which workflows depend on this
//     function?" lookups before changing or deleting a function.
//   - `functionIDVersionNums` / `functionNameVersionNums`: the same lookup narrowed
//     to nodes pinned to a specific function version.
//
// ## Pagination
//
// Cursor-based with `startingAfter` and `endingBefore` (workflowIDs). Default
// limit 50, maximum 100.
func (r *WorkflowService) ListAutoPaging(ctx context.Context, query WorkflowListParams, opts ...option.RequestOption) *pagination.WorkflowsPageAutoPager[Workflow] {
	return pagination.NewWorkflowsPageAutoPager(r.List(ctx, query, opts...))
}

// **Delete a workflow and every one of its versions.**
//
// Permanent. Running and queued calls against this workflow continue to completion
// against the version they captured at call time; subsequent attempts to call the
// workflow return `404 Not Found`.
//
// Functions referenced by the deleted workflow are not removed — they remain
// available to other workflows or for direct reference.
//
// Any connectors attached to the workflow are torn down first. Teardown is
// best-effort: per-connector failures are reported in `connectorErrors` but do not
// block the deletion, so check that array rather than relying on the status code
// alone.
func (r *WorkflowService) Delete(ctx context.Context, workflowName string, opts ...option.RequestOption) (res *WorkflowDeleteResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if workflowName == "" {
		err = errors.New("missing required workflowName parameter")
		return nil, err
	}
	path := fmt.Sprintf("v3/workflows/%s", url.PathEscape(workflowName))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &res, opts...)
	return res, err
}

// **Invoke a workflow.**
//
// Submit the input file as either a multipart form request or a JSON request with
// base64-encoded file content. The workflow name is derived from the URL path.
//
// ## Input Formats
//
//   - **Multipart form** (`multipart/form-data`): attach the file directly via the
//     `file` or `files` fields. Set `wait` in the form body to control synchronous
//     behaviour. For `files`, an optional `tags` field labels each file, aligned
//     positionally by index.
//   - **JSON** (`application/json`): base64-encode the file content and set it in
//     `input.singleFile.inputContent` or `input.batchFiles.inputs[*].inputContent`.
//     Pass `wait=true` as a query parameter to control synchronous behaviour.
//
// ## Synchronous vs Asynchronous
//
// By default the call is created asynchronously and this endpoint returns
// `202 Accepted` immediately with a `pending` call object. Set `wait` to `true` to
// block until the call completes (up to 30 seconds):
//
//   - On success: returns `200 OK` with the completed call, `outputs` populated
//   - On failure: returns `500 Internal Server Error` with the call and an `error`
//     message
//   - On timeout: returns `202 Accepted` with the still-running call
//
// ## Tracking
//
// Poll `GET /v3/calls/{callID}` to check status, or configure a webhook
// subscription to receive events when the call finishes.
//
// ## CLI Usage
//
// Use `@path/to/file` inside JSON string values to embed file contents
// automatically. Binary files (PDF, images, audio) are base64-encoded; text files
// are embedded as strings.
//
// Single file (synchronous):
//
// ```bash
//
//	bem workflows call \
//	  --workflow-name my-workflow \
//	  --input.single-file '{"inputContent": "@invoice.pdf", "inputType": "pdf"}' \
//	  --wait
//
// ```
//
// Single file (asynchronous, returns callID immediately):
//
// ```bash
//
//	bem workflows call \
//	  --workflow-name my-workflow \
//	  --input.single-file '{"inputContent": "@invoice.pdf", "inputType": "pdf"}'
//
// ```
//
// Batch files:
//
// ```bash
//
//	bem workflows call \
//	  --workflow-name my-workflow \
//	  --input.batch-files '{"inputs": [{"inputContent": "@a.pdf", "inputType": "pdf"}, {"inputContent": "@b.png", "inputType": "png"}]}'
//
// ```
//
// Alternative: pass the full `--input` flag as JSON:
//
// ```bash
//
//	bem workflows call \
//	  --workflow-name my-workflow \
//	  --input '{"singleFile": {"inputContent": "@invoice.pdf", "inputType": "pdf"}}' \
//	  --wait
//
// ```
//
// **Important:** `--wait` is a boolean flag. Use `--wait` or `--wait=true`. Do
// **not** use `--wait true` (with a space) — the `true` will be parsed as an
// unexpected positional argument.
//
// Supported `inputType` values: csv, docx, email, heic, heif, html, jfif, jpeg,
// json, m4a, mp3, mov, mp4, pdf, png, pptx, text, wav, webp, xls, xlsx, xml.
// `jfif` (and `jpg`) are normalized to `jpeg`.
func (r *WorkflowService) Call(ctx context.Context, workflowName string, params WorkflowCallParams, opts ...option.RequestOption) (res *CallGetResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if workflowName == "" {
		err = errors.New("missing required workflowName parameter")
		return nil, err
	}
	path := fmt.Sprintf("v3/workflows/%s/call", url.PathEscape(workflowName))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// **Copy a workflow to a new name.**
//
// Forks the source workflow's current version into a brand-new workflow at
// `versionNum: 1`. The full node graph and edges are carried over, but the
// _functions_ the copied nodes reference are shared, not duplicated — both
// workflows now point at the same functions.
//
// Useful for forking a production workflow to test a topology change without
// disturbing the live caller.
func (r *WorkflowService) Copy(ctx context.Context, body WorkflowCopyParams, opts ...option.RequestOption) (res *WorkflowCopyResponse, err error) {
	opts = slices.Concat(r.options, opts)
	path := "v3/workflows/copy"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

type FunctionVersionIdentifier struct {
	// Unique identifier of function. Provide either id or name, not both.
	ID string `json:"id"`
	// Name of function. Must be UNIQUE on a per-environment basis. Provide either id
	// or name, not both.
	Name string `json:"name"`
	// Version number of function.
	VersionNum int64 `json:"versionNum"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Name        respjson.Field
		VersionNum  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FunctionVersionIdentifier) RawJSON() string { return r.JSON.raw }
func (r *FunctionVersionIdentifier) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this FunctionVersionIdentifier to a
// FunctionVersionIdentifierParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// FunctionVersionIdentifierParam.Overrides()
func (r FunctionVersionIdentifier) ToParam() FunctionVersionIdentifierParam {
	return param.Override[FunctionVersionIdentifierParam](json.RawMessage(r.RawJSON()))
}

type FunctionVersionIdentifierParam struct {
	// Unique identifier of function. Provide either id or name, not both.
	ID param.Opt[string] `json:"id,omitzero"`
	// Name of function. Must be UNIQUE on a per-environment basis. Provide either id
	// or name, not both.
	Name param.Opt[string] `json:"name,omitzero"`
	// Version number of function.
	VersionNum param.Opt[int64] `json:"versionNum,omitzero"`
	paramObj
}

func (r FunctionVersionIdentifierParam) MarshalJSON() (data []byte, err error) {
	type shadow FunctionVersionIdentifierParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *FunctionVersionIdentifierParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// V3 read representation of a workflow version.
type Workflow struct {
	// Unique identifier of the workflow.
	ID string `json:"id" api:"required"`
	// Connectors currently attached to this workflow. For version-scoped reads
	// (`/versions/{n}`) this is always empty — connectors are current-state and not
	// part of version history.
	Connectors []WorkflowConnector `json:"connectors" api:"required"`
	// The date and time the workflow was created.
	CreatedAt time.Time `json:"createdAt" api:"required" format:"date-time"`
	// All directed edges in this workflow version's DAG.
	Edges []WorkflowEdgeResponse `json:"edges" api:"required"`
	// Name of the entry-point call-site node.
	MainNodeName string `json:"mainNodeName" api:"required"`
	// Unique name of the workflow within the environment.
	Name string `json:"name" api:"required"`
	// All call-site nodes in this workflow version's DAG.
	Nodes []WorkflowNodeResponse `json:"nodes" api:"required"`
	// Whether this workflow is hidden from other members of the account in the bem web
	// app. When true, only account owners and admins and explicitly granted users see
	// the workflow and its calls, outputs, and errors in the app. On the API, an API
	// key with the `admin` role still reads a restricted workflow and its data. For a
	// key with any other role, lists of workflows, calls, outputs and errors leave it
	// out, and requests for it by ID return `404`.
	Restricted bool `json:"restricted" api:"required"`
	// The date and time the workflow was last updated.
	UpdatedAt time.Time `json:"updatedAt" api:"required" format:"date-time"`
	// Version number of this workflow version.
	VersionNum int64 `json:"versionNum" api:"required"`
	// Audit trail information.
	Audit WorkflowAudit `json:"audit"`
	// Human-readable display name.
	DisplayName string `json:"displayName"`
	// Inbound email address associated with the workflow, if any.
	EmailAddress string `json:"emailAddress"`
	// Tags associated with the workflow.
	Tags []string `json:"tags"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID           respjson.Field
		Connectors   respjson.Field
		CreatedAt    respjson.Field
		Edges        respjson.Field
		MainNodeName respjson.Field
		Name         respjson.Field
		Nodes        respjson.Field
		Restricted   respjson.Field
		UpdatedAt    respjson.Field
		VersionNum   respjson.Field
		Audit        respjson.Field
		DisplayName  respjson.Field
		EmailAddress respjson.Field
		Tags         respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r Workflow) RawJSON() string { return r.JSON.raw }
func (r *Workflow) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A connector attached to a workflow. Ingestion point that triggers the workflow.
type WorkflowConnector struct {
	// Unique connector API ID.
	ConnectorID string `json:"connectorID" api:"required"`
	// Human-friendly connector name.
	Name string `json:"name" api:"required"`
	// Discriminator for a workflow connector. V3 supports `paragon` only.
	//
	// Any of "paragon".
	Type WorkflowConnectorType `json:"type" api:"required"`
	// Paragon-integration configuration on a workflow connector.
	Paragon WorkflowConnectorParagon `json:"paragon"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ConnectorID respjson.Field
		Name        respjson.Field
		Type        respjson.Field
		Paragon     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkflowConnector) RawJSON() string { return r.JSON.raw }
func (r *WorkflowConnector) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Paragon-integration configuration on a workflow connector.
type WorkflowConnectorParagon struct {
	// Opaque per-integration configuration (e.g. `{"folderId": "..."}`).
	Configuration any `json:"configuration" api:"required"`
	// Paragon integration key (e.g. "googledrive").
	Integration string `json:"integration" api:"required"`
	// Paragon sync ID managed by the server. Read-only.
	SyncID string `json:"syncID" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Configuration respjson.Field
		Integration   respjson.Field
		SyncID        respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkflowConnectorParagon) RawJSON() string { return r.JSON.raw }
func (r *WorkflowConnectorParagon) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WorkflowAudit struct {
	// Information about who created the current version.
	VersionCreatedBy UserActionSummary `json:"versionCreatedBy"`
	// Information about who created the workflow.
	WorkflowCreatedBy UserActionSummary `json:"workflowCreatedBy"`
	// Information about who last updated the workflow.
	WorkflowLastUpdatedBy UserActionSummary `json:"workflowLastUpdatedBy"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		VersionCreatedBy      respjson.Field
		WorkflowCreatedBy     respjson.Field
		WorkflowLastUpdatedBy respjson.Field
		ExtraFields           map[string]respjson.Field
		raw                   string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkflowAudit) RawJSON() string { return r.JSON.raw }
func (r *WorkflowAudit) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Create/update entry for a connector inline with the workflow.
//
// The properties Name, Type are required.
type WorkflowConnectorParam struct {
	// Human-friendly connector name.
	Name string `json:"name" api:"required"`
	// Discriminator for a workflow connector. V3 supports `paragon` only.
	//
	// Any of "paragon".
	Type WorkflowConnectorType `json:"type,omitzero" api:"required"`
	// Present → update. Absent → create.
	ConnectorID param.Opt[string] `json:"connectorID,omitzero"`
	// Request-side config block for a Paragon connector. Fields absent on update are
	// unchanged.
	Paragon WorkflowConnectorParagonParam `json:"paragon,omitzero"`
	paramObj
}

func (r WorkflowConnectorParam) MarshalJSON() (data []byte, err error) {
	type shadow WorkflowConnectorParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkflowConnectorParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Request-side config block for a Paragon connector. Fields absent on update are
// unchanged.
type WorkflowConnectorParagonParam struct {
	// Paragon integration key. Required on create.
	Integration param.Opt[string] `json:"integration,omitzero"`
	// Opaque per-integration configuration. Required on create.
	Configuration any `json:"configuration,omitzero"`
	paramObj
}

func (r WorkflowConnectorParagonParam) MarshalJSON() (data []byte, err error) {
	type shadow WorkflowConnectorParagonParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkflowConnectorParagonParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Per-connector failure surfaced alongside a successful workflow DAG save.
type WorkflowConnectorError struct {
	// Machine-readable error code.
	Code string `json:"code" api:"required"`
	// Human-readable error message.
	Message string `json:"message" api:"required"`
	// Which diff operation was attempted.
	//
	// Any of "create", "update", "delete".
	Operation WorkflowConnectorErrorOperation `json:"operation" api:"required"`
	// Populated for update/delete failures.
	ConnectorID string `json:"connectorID"`
	// Populated for create failures.
	Name string `json:"name"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Code        respjson.Field
		Message     respjson.Field
		Operation   respjson.Field
		ConnectorID respjson.Field
		Name        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkflowConnectorError) RawJSON() string { return r.JSON.raw }
func (r *WorkflowConnectorError) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Which diff operation was attempted.
type WorkflowConnectorErrorOperation string

const (
	WorkflowConnectorErrorOperationCreate WorkflowConnectorErrorOperation = "create"
	WorkflowConnectorErrorOperationUpdate WorkflowConnectorErrorOperation = "update"
	WorkflowConnectorErrorOperationDelete WorkflowConnectorErrorOperation = "delete"
)

// Discriminator for a workflow connector. V3 supports `paragon` only.
type WorkflowConnectorType string

const (
	WorkflowConnectorTypeParagon WorkflowConnectorType = "paragon"
)

// A directed edge between two named call-site nodes.
//
// The properties DestinationNodeName, SourceNodeName are required.
type WorkflowEdgeParam struct {
	// Name of the destination node.
	DestinationNodeName string `json:"destinationNodeName" api:"required"`
	// Name of the source node.
	SourceNodeName string `json:"sourceNodeName" api:"required"`
	// Labelled outlet on the source node that activates this edge. Omit for the
	// default (unlabelled) outlet.
	DestinationName param.Opt[string] `json:"destinationName,omitzero"`
	// Opaque free-form JSON object attached to this edge. Stored and returned
	// verbatim; the server does not interpret it.
	Metadata any `json:"metadata,omitzero"`
	paramObj
}

func (r WorkflowEdgeParam) MarshalJSON() (data []byte, err error) {
	type shadow WorkflowEdgeParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkflowEdgeParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Read representation of a directed edge between call-site nodes.
type WorkflowEdgeResponse struct {
	// Name of the destination node.
	DestinationNodeName string `json:"destinationNodeName" api:"required"`
	// Name of the source node.
	SourceNodeName string `json:"sourceNodeName" api:"required"`
	// Labelled outlet on the source node, if any.
	DestinationName string `json:"destinationName"`
	// Opaque free-form JSON object attached to this edge on create/update. Returned
	// verbatim; never interpreted by the server.
	Metadata any `json:"metadata"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DestinationNodeName respjson.Field
		SourceNodeName      respjson.Field
		DestinationName     respjson.Field
		Metadata            respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkflowEdgeResponse) RawJSON() string { return r.JSON.raw }
func (r *WorkflowEdgeResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A single function call-site node in a workflow DAG.
//
// The property Function is required.
type WorkflowNodeParam struct {
	// The function (and version) to execute at this call site.
	Function FunctionVersionIdentifierParam `json:"function,omitzero" api:"required"`
	// Name for this call site. Must be unique within the workflow version. Defaults to
	// the function's own name when omitted.
	Name param.Opt[string] `json:"name,omitzero"`
	// Opaque free-form JSON object attached to this node. Stored and returned
	// verbatim; the server does not interpret it. Intended for client-side concerns
	// such as canvas display properties (position, color, collapsed state, etc.).
	Metadata any `json:"metadata,omitzero"`
	paramObj
}

func (r WorkflowNodeParam) MarshalJSON() (data []byte, err error) {
	type shadow WorkflowNodeParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkflowNodeParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Read representation of a call-site node.
type WorkflowNodeResponse struct {
	// Function (and version) executing at this call site.
	Function FunctionVersionIdentifier `json:"function" api:"required"`
	// Name of this call site, unique within the workflow version.
	Name string `json:"name" api:"required"`
	// Opaque free-form JSON object attached to this node on create/update. Returned
	// verbatim; never interpreted by the server.
	Metadata any `json:"metadata"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Function    respjson.Field
		Name        respjson.Field
		Metadata    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkflowNodeResponse) RawJSON() string { return r.JSON.raw }
func (r *WorkflowNodeResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WorkflowGetResponse struct {
	// Error message if the workflow retrieval failed.
	Error string `json:"error"`
	// V3 read representation of a workflow version.
	Workflow Workflow `json:"workflow"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Error       respjson.Field
		Workflow    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkflowGetResponse) RawJSON() string { return r.JSON.raw }
func (r *WorkflowGetResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WorkflowUpdateResponse struct {
	// Per-connector failures from the diff/apply phase. Empty or omitted when all
	// operations succeeded.
	ConnectorErrors []WorkflowConnectorError `json:"connectorErrors"`
	// Error message if the workflow update failed.
	Error string `json:"error"`
	// V3 read representation of a workflow version.
	Workflow Workflow `json:"workflow"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ConnectorErrors respjson.Field
		Error           respjson.Field
		Workflow        respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkflowUpdateResponse) RawJSON() string { return r.JSON.raw }
func (r *WorkflowUpdateResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WorkflowDeleteResponse struct {
	// Per-connector failures from tearing down the deleted workflow's connectors.
	// Connector teardown is best-effort: a failure here is reported but does not block
	// the deletion, so a `200` response with a non-empty `connectorErrors` means the
	// workflow is gone while one or more of its connectors may still need manual
	// cleanup. Empty or omitted when all teardowns succeeded.
	ConnectorErrors []WorkflowConnectorError `json:"connectorErrors"`
	// Error message if the workflow deletion failed.
	Error string `json:"error"`
	// Identifies the workflow that was deleted, pinned to the version number it was on
	// at deletion time.
	Workflow WorkflowDeleteResponseWorkflow `json:"workflow"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ConnectorErrors respjson.Field
		Error           respjson.Field
		Workflow        respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkflowDeleteResponse) RawJSON() string { return r.JSON.raw }
func (r *WorkflowDeleteResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Identifies the workflow that was deleted, pinned to the version number it was on
// at deletion time.
type WorkflowDeleteResponseWorkflow struct {
	// Unique identifier of workflow.
	ID string `json:"id" api:"required"`
	// Unique name of workflow. Must be UNIQUE on a per-environment basis.
	Name string `json:"name" api:"required"`
	// Version number of workflow version.
	VersionNum int64 `json:"versionNum" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Name        respjson.Field
		VersionNum  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkflowDeleteResponseWorkflow) RawJSON() string { return r.JSON.raw }
func (r *WorkflowDeleteResponseWorkflow) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WorkflowCopyResponse struct {
	// Functions that were copied when copying to a different environment. Empty when
	// copying within the same environment.
	CopiedFunctions []WorkflowCopyResponseCopiedFunction `json:"copiedFunctions"`
	// The environment the workflow was copied to.
	Environment string `json:"environment"`
	// Error message if the workflow copy failed.
	Error string `json:"error"`
	// V3 read representation of a workflow version.
	Workflow Workflow `json:"workflow"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CopiedFunctions respjson.Field
		Environment     respjson.Field
		Error           respjson.Field
		Workflow        respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkflowCopyResponse) RawJSON() string { return r.JSON.raw }
func (r *WorkflowCopyResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WorkflowCopyResponseCopiedFunction struct {
	// ID of the source function that was copied.
	SourceFunctionID string `json:"sourceFunctionID" api:"required"`
	// Name of the source function that was copied.
	SourceFunctionName string `json:"sourceFunctionName" api:"required"`
	// Version number of the source function that was copied.
	SourceVersionNum int64 `json:"sourceVersionNum" api:"required"`
	// ID of the newly created function in the target environment.
	TargetFunctionID string `json:"targetFunctionID" api:"required"`
	// Name of the newly created function in the target environment.
	TargetFunctionName string `json:"targetFunctionName" api:"required"`
	// Version number of the newly created function in the target environment.
	TargetVersionNum int64 `json:"targetVersionNum" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		SourceFunctionID   respjson.Field
		SourceFunctionName respjson.Field
		SourceVersionNum   respjson.Field
		TargetFunctionID   respjson.Field
		TargetFunctionName respjson.Field
		TargetVersionNum   respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkflowCopyResponseCopiedFunction) RawJSON() string { return r.JSON.raw }
func (r *WorkflowCopyResponseCopiedFunction) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WorkflowNewParams struct {
	// Name of the entry-point node. Must not be a destination of any edge.
	MainNodeName string `json:"mainNodeName" api:"required"`
	// Unique name for the workflow. Must match `^[a-zA-Z0-9_-]{1,128}$`.
	Name string `json:"name" api:"required"`
	// Call-site nodes in the DAG. At least one is required.
	Nodes []WorkflowNodeParam `json:"nodes,omitzero" api:"required"`
	// Human-readable display name.
	DisplayName param.Opt[string] `json:"displayName,omitzero"`
	// Connectors to attach to the workflow at creation. If any entry fails to
	// provision, the entire workflow creation is rolled back.
	Connectors []WorkflowConnectorParam `json:"connectors,omitzero"`
	// Directed edges between nodes. Omit or leave empty for single-node workflows.
	Edges []WorkflowEdgeParam `json:"edges,omitzero"`
	// Tags to categorize and organize the workflow.
	Tags []string `json:"tags,omitzero"`
	paramObj
}

func (r WorkflowNewParams) MarshalJSON() (data []byte, err error) {
	type shadow WorkflowNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkflowNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WorkflowNewResponseEnvelope struct {
	// Per-connector failures from the diff/apply phase. Empty or omitted when all
	// operations succeeded.
	ConnectorErrors []WorkflowConnectorError `json:"connectorErrors"`
	// Error message if the workflow creation failed.
	Error string `json:"error"`
	// V3 read representation of a workflow version.
	Workflow Workflow `json:"workflow"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ConnectorErrors respjson.Field
		Error           respjson.Field
		Workflow        respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkflowNewResponseEnvelope) RawJSON() string { return r.JSON.raw }
func (r *WorkflowNewResponseEnvelope) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WorkflowUpdateParams struct {
	// Human-readable display name.
	DisplayName param.Opt[string] `json:"displayName,omitzero"`
	// `mainNodeName`, `nodes`, and `edges` must be provided together to update the DAG
	// topology. If none are provided the topology is copied unchanged from the current
	// version.
	MainNodeName param.Opt[string] `json:"mainNodeName,omitzero"`
	// New name for the workflow (renames it). Must match `^[a-zA-Z0-9_-]{1,128}$`.
	Name param.Opt[string] `json:"name,omitzero"`
	// Declarative, full-desired-state array of connectors. If omitted, existing
	// connectors are left unchanged. If provided, it replaces the current set: entries
	// with `connectorID` are updates, entries without are creates, and existing
	// connectors whose `connectorID` is absent are deleted.
	Connectors []WorkflowConnectorParam `json:"connectors,omitzero"`
	Edges      []WorkflowEdgeParam      `json:"edges,omitzero"`
	Nodes      []WorkflowNodeParam      `json:"nodes,omitzero"`
	// Tags to categorize and organize the workflow.
	Tags []string `json:"tags,omitzero"`
	paramObj
}

func (r WorkflowUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow WorkflowUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkflowUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WorkflowListParams struct {
	DisplayName   param.Opt[string] `query:"displayName,omitzero" json:"-"`
	EndingBefore  param.Opt[string] `query:"endingBefore,omitzero" json:"-"`
	Limit         param.Opt[int64]  `query:"limit,omitzero" json:"-"`
	StartingAfter param.Opt[string] `query:"startingAfter,omitzero" json:"-"`
	FunctionIDs   []string          `query:"functionIDs,omitzero" json:"-"`
	// Return only workflows with a node pinned to a specific function version. Each
	// entry is `<functionID>.<versionNum>` — for example
	// `fn_2c9AXIj48cUYJtCuv1gsQtHGDzK.4`.
	FunctionIDVersionNums []string `query:"functionIDVersionNums,omitzero" json:"-"`
	FunctionNames         []string `query:"functionNames,omitzero" json:"-"`
	// Return only workflows with a node pinned to a specific function version, keyed
	// by function name. Each entry is `<functionName>.<versionNum>` — for example
	// `invoice-extract.4`.
	FunctionNameVersionNums []string `query:"functionNameVersionNums,omitzero" json:"-"`
	// Any of "asc", "desc".
	SortOrder     WorkflowListParamsSortOrder `query:"sortOrder,omitzero" json:"-"`
	Tags          []string                    `query:"tags,omitzero" json:"-"`
	WorkflowIDs   []string                    `query:"workflowIDs,omitzero" json:"-"`
	WorkflowNames []string                    `query:"workflowNames,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [WorkflowListParams]'s query parameters as `url.Values`.
func (r WorkflowListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type WorkflowListParamsSortOrder string

const (
	WorkflowListParamsSortOrderAsc  WorkflowListParamsSortOrder = "asc"
	WorkflowListParamsSortOrderDesc WorkflowListParamsSortOrder = "desc"
)

type WorkflowCallParams struct {
	// Input file(s) for a call. Provide exactly one of `singleFile` or `batchFiles`.
	//
	// In the CLI, use the nested flags `--input.single-file` or `--input.batch-files`
	// with `@path/to/file` for automatic file embedding:
	// `--input.single-file '{"inputContent": "@invoice.pdf", "inputType": "pdf"}' --wait`
	Input WorkflowCallParamsInput `json:"input,omitzero" api:"required"`
	// Block until the call completes (up to 30 seconds) and return the finished call
	// object. Default: `false`. This is a boolean flag — use `--wait` or
	// `--wait=true`, not `--wait true`.
	Wait param.Opt[bool] `query:"wait,omitzero" json:"-"`
	// Optional bucket NAME that entities extracted by the workflow's parse function(s)
	// land in. Resolution precedence: this call-level bucket > the parse function's
	// configured `defaultBucket` > the account+environment default bucket. A
	// non-existent bucket name returns 400, but only when the workflow contains a
	// parse function; on a parse-free workflow it is ignored.
	Bucket param.Opt[string] `json:"bucket,omitzero"`
	// Your reference ID for tracking this call.
	CallReferenceID param.Opt[string] `json:"callReferenceID,omitzero"`
	// Structured Memory input: the selectors the workflow's Read Memory node reads
	// (`read`) and the entry its Write Memory node saves (`write`). Required when the
	// workflow has either node, and refused when it has neither.
	Memory WorkflowCallParamsMemory `json:"memory,omitzero"`
	// Arbitrary JSON object attached to this call. Stored on the call record and
	// injected into `transformedContent` under the reserved `_metadata` key (alongside
	// `referenceID`). Must be a JSON object. Maximum size: 4 KB.
	Metadata any `json:"metadata,omitzero"`
	paramObj
}

func (r WorkflowCallParams) MarshalJSON() (data []byte, err error) {
	type shadow WorkflowCallParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkflowCallParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// URLQuery serializes [WorkflowCallParams]'s query parameters as `url.Values`.
func (r WorkflowCallParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Input file(s) for a call. Provide exactly one of `singleFile` or `batchFiles`.
//
// In the CLI, use the nested flags `--input.single-file` or `--input.batch-files`
// with `@path/to/file` for automatic file embedding:
// `--input.single-file '{"inputContent": "@invoice.pdf", "inputType": "pdf"}' --wait`
type WorkflowCallParamsInput struct {
	// Multiple files to process in one call. Each item in the `inputs` array has its
	// own `inputContent` and `inputType`.
	BatchFiles WorkflowCallParamsInputBatchFiles `json:"batchFiles,omitzero"`
	// A single file input with base64-encoded content.
	//
	// When using the Bem CLI, use `@path/to/file` in the `inputContent` field to
	// automatically read and base64-encode the file:
	// `--input.single-file '{"inputContent": "@file.pdf", "inputType": "pdf"}' --wait`
	SingleFile FileInputParam `json:"singleFile,omitzero"`
	paramObj
}

func (r WorkflowCallParamsInput) MarshalJSON() (data []byte, err error) {
	type shadow WorkflowCallParamsInput
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkflowCallParamsInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Multiple files to process in one call. Each item in the `inputs` array has its
// own `inputContent` and `inputType`.
type WorkflowCallParamsInputBatchFiles struct {
	Inputs []WorkflowCallParamsInputBatchFilesInput `json:"inputs,omitzero"`
	paramObj
}

func (r WorkflowCallParamsInputBatchFiles) MarshalJSON() (data []byte, err error) {
	type shadow WorkflowCallParamsInputBatchFiles
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkflowCallParamsInputBatchFiles) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties InputContent, InputType are required.
type WorkflowCallParamsInputBatchFilesInput struct {
	// Base64-encoded file content. In the Bem CLI, use `@path/to/file` to embed file
	// contents automatically.
	InputContent string `json:"inputContent" api:"required"`
	// The input type of the content you're sending for transformation.
	//
	// `jfif` is accepted as an alias for `jpeg` — JFIF is the same format under a
	// different extension — and is normalized to `jpeg`, so responses and webhooks
	// report `jpeg` for a JFIF upload. The undeclared alias `jpg` behaves the same
	// way.
	//
	// Any of "csv", "docx", "email", "heic", "html", "jfif", "jpeg", "json", "heif",
	// "m4a", "mov", "mp3", "mp4", "pdf", "png", "pptx", "text", "wav", "webp", "xls",
	// "xlsx", "xml".
	InputType       InputType         `json:"inputType,omitzero" api:"required"`
	ItemReferenceID param.Opt[string] `json:"itemReferenceID,omitzero"`
	// Caller-supplied label for this document (e.g. "invoice", "purchase_order"),
	// shown to the model to help it tell inputs apart. Currently used by Join
	// functions.
	Tag param.Opt[string] `json:"tag,omitzero"`
	paramObj
}

func (r WorkflowCallParamsInputBatchFilesInput) MarshalJSON() (data []byte, err error) {
	type shadow WorkflowCallParamsInputBatchFilesInput
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkflowCallParamsInputBatchFilesInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Structured Memory input: the selectors the workflow's Read Memory node reads
// (`read`) and the entry its Write Memory node saves (`write`). Required when the
// workflow has either node, and refused when it has neither.
type WorkflowCallParamsMemory struct {
	// The one entry the call's Write Memory node saves. The bucket must exist when the
	// call is made. The save fails if a live entry of the function's kind already has
	// the key in the bucket.
	Write param.Opt[string] `json:"write,omitzero"`
	// 1 to 10 selectors. Together they must resolve to at most 20 entries, and the
	// files of those entries must total at most 100 MB, or the call returns `400` with
	// `MEMORY_READ_LIMIT_EXCEEDED`. Every bucket and kind they name must exist.
	//
	// A call with a Read Memory node refuses video and `xlsx` input. When a selected
	// entry holds a file, the call input must be one PDF or one image.
	Read []string `json:"read,omitzero"`
	paramObj
}

func (r WorkflowCallParamsMemory) MarshalJSON() (data []byte, err error) {
	type shadow WorkflowCallParamsMemory
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkflowCallParamsMemory) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WorkflowCopyParams struct {
	// Name of the source workflow to copy from.
	SourceWorkflowName string `json:"sourceWorkflowName" api:"required"`
	// Name for the new copied workflow. Must be unique within the target environment.
	TargetWorkflowName string `json:"targetWorkflowName" api:"required"`
	// Optional version number of the source workflow to copy. If not provided, copies
	// the current version.
	SourceWorkflowVersionNum param.Opt[int64] `json:"sourceWorkflowVersionNum,omitzero"`
	// Optional display name for the copied workflow. If not provided, uses the source
	// workflow's display name with " (Copy)" appended.
	TargetDisplayName param.Opt[string] `json:"targetDisplayName,omitzero"`
	// Optional target environment name. If provided, copies the workflow to a
	// different environment. When copying to a different environment, all functions
	// used in the workflow will also be copied.
	TargetEnvironment param.Opt[string] `json:"targetEnvironment,omitzero"`
	// Optional tags for the copied workflow. If not provided, uses the source
	// workflow's tags.
	Tags []string `json:"tags,omitzero"`
	paramObj
}

func (r WorkflowCopyParams) MarshalJSON() (data []byte, err error) {
	type shadow WorkflowCopyParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkflowCopyParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
