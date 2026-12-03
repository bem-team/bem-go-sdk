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

// The Calls API provides a unified interface for invoking both **Workflows** and
// **Functions**.
//
// Use this API when you want to:
//
// - Execute a complete workflow that chains multiple functions together
// - Call a single function directly without defining a workflow
// - Submit batch requests with multiple inputs in a single API call
// - Track execution status using call reference IDs
//
// **Key Difference**: Calls vs Function Calls
//
//   - **Calls API** (`/v3/calls`): High-level API for invoking workflows or
//     functions by name/ID. Supports batch processing and workflow orchestration.
//   - **Function Calls API** (`/v3/functions/{functionName}/call`): Direct function
//     invocation with function-type-specific arguments. Better for granular control
//     over individual function calls.
//
// CallService contains methods and other services that help with interacting with
// the bem API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewCallService] method instead.
type CallService struct {
	options []option.RequestOption
}

// NewCallService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewCallService(opts ...option.RequestOption) (r CallService) {
	r = CallService{}
	r.options = opts
	return
}

// **Retrieve a workflow call by ID.**
//
// Returns the full call object including status, workflow details, terminal
// outputs, and terminal errors. `outputs` and `errors` are both populated once the
// call finishes — they are not mutually exclusive (a partially-completed workflow
// may have both).
//
// ## Status
//
// | Status      | Description                                                 |
// | ----------- | ----------------------------------------------------------- |
// | `pending`   | Queued, not yet started                                     |
// | `running`   | Currently executing                                         |
// | `completed` | All enclosed function calls finished without errors         |
// | `failed`    | One or more enclosed function calls produced an error event |
//
// Poll this endpoint or configure a webhook subscription to detect completion.
func (r *CallService) Get(ctx context.Context, callID string, opts ...option.RequestOption) (res *CallGetResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if callID == "" {
		err = errors.New("missing required callID parameter")
		return nil, err
	}
	path := fmt.Sprintf("v3/calls/%s", url.PathEscape(callID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// **List workflow calls with filtering and pagination.**
//
// Returns calls created via `POST /v3/workflows/{workflowName}/call`.
//
// ## Filtering
//
// - `callIDs`: Specific call identifiers
// - `referenceIDs`: Your custom reference IDs
// - `workflowIDs` / `workflowNames`: Filter by workflow
// - `functionIDs` / `functionNames`: Filter by function (function calls only)
// - `callTypes`: Restrict to workflow calls or to function calls
//
// ## Pagination
//
// Use `startingAfter` and `endingBefore` cursors with a default limit of 50.
func (r *CallService) List(ctx context.Context, query CallListParams, opts ...option.RequestOption) (res *pagination.CallsPage[Call], err error) {
	var raw *http.Response
	opts = slices.Concat(r.options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "v3/calls"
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

// **List workflow calls with filtering and pagination.**
//
// Returns calls created via `POST /v3/workflows/{workflowName}/call`.
//
// ## Filtering
//
// - `callIDs`: Specific call identifiers
// - `referenceIDs`: Your custom reference IDs
// - `workflowIDs` / `workflowNames`: Filter by workflow
// - `functionIDs` / `functionNames`: Filter by function (function calls only)
// - `callTypes`: Restrict to workflow calls or to function calls
//
// ## Pagination
//
// Use `startingAfter` and `endingBefore` cursors with a default limit of 50.
func (r *CallService) ListAutoPaging(ctx context.Context, query CallListParams, opts ...option.RequestOption) *pagination.CallsPageAutoPager[Call] {
	return pagination.NewCallsPageAutoPager(r.List(ctx, query, opts...))
}

// **Retrieve the full execution trace of a workflow call.**
//
// Returns all function calls and events emitted during the call as flat arrays.
// The DAG can be reconstructed using `FunctionCallResponseBase.sourceEventID` (the
// event that spawned each function call) and each event's `functionCallID` (the
// function call that emitted it).
//
// ## Graph structure
//
//   - A function call with no `sourceEventID` is the root.
//   - An event's `functionCallID` points to the function call that emitted it.
//   - A function call's `sourceEventID` points to the event that triggered it.
//   - `workflowNodeName` identifies the DAG node; `incomingDestinationName`
//     identifies the labelled outlet used to reach this call (absent for unlabelled
//     edges and root calls).
//
// The trace is available as soon as the call exists and grows as execution
// proceeds.
func (r *CallService) GetTrace(ctx context.Context, callID string, opts ...option.RequestOption) (res *CallGetTraceResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if callID == "" {
		err = errors.New("missing required callID parameter")
		return nil, err
	}
	path := fmt.Sprintf("v3/calls/%s/trace", url.PathEscape(callID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// A call returned by the V3 API.
//
// Compared to the V2 `Call` model:
//
//   - Terminal outputs are split into `outputs` (non-error events) and `errors`
//     (error events)
//   - The deprecated `functionCalls` field is removed (use
//     `GET /v3/calls/{callID}/trace`)
//   - `url` and `traceUrl` hint fields are included for resource discovery
//
// Most calls are workflow calls, and `POST /v3/workflows/{workflowName}/call` only
// ever creates those. `GET /v3/calls` and `GET /v3/calls/{callID}` also return
// direct and adhoc function calls, which carry the function-scoped fields instead
// of the workflow-scoped ones — read `callType` to tell them apart.
type Call struct {
	// Unique identifier of the call.
	CallID string `json:"callID" api:"required"`
	// What kind of call this is. Always present.
	//
	//   - `workflow` — created by `POST /v3/workflows/{workflowName}/call`; carries the
	//     `workflow*` fields.
	//   - `direct_function` / `adhoc_function` — a call against a single function;
	//     carries the `function*` fields instead.
	//
	// Any of "workflow", "direct_function", "adhoc_function".
	CallType CallCallType `json:"callType" api:"required"`
	// The date and time the call was created.
	CreatedAt time.Time `json:"createdAt" api:"required" format:"date-time"`
	// Terminal error events of this call. Workflow calls are not atomic — `errors` and
	// `outputs` may both be non-empty if some enclosed function calls succeeded and
	// others failed.
	//
	// Retrieve individual errors via `GET /v3/errors/{eventID}`.
	Errors []ErrorEvent `json:"errors" api:"required"`
	// Terminal non-error outputs of this call: primary events (non-split-collection)
	// that did not trigger any downstream function calls. Workflow calls are not
	// atomic — `outputs` and `errors` may both be non-empty if some enclosed function
	// calls succeeded and others failed.
	//
	// Each element is a polymorphic event object; inspect `eventType` to determine the
	// type. Retrieve individual outputs via `GET /v3/outputs/{eventID}`.
	Outputs []EventUnion `json:"outputs" api:"required"`
	// Hint URL for the full execution trace: `GET /v3/calls/{callID}/trace`.
	TraceURL string `json:"traceUrl" api:"required"`
	// Hint URL for retrieving this call: `GET /v3/calls/{callID}`.
	URL string `json:"url" api:"required"`
	// Your reference ID for this call, propagated from the original request.
	CallReferenceID string `json:"callReferenceID"`
	// The date and time the call finished. Only set once status is `completed` or
	// `failed`.
	FinishedAt time.Time `json:"finishedAt" format:"date-time"`
	// Unique identifier of the function. Only set for function calls.
	FunctionID string `json:"functionID"`
	// Name of the function. Only set for function calls.
	FunctionName string `json:"functionName"`
	// The type of the function.
	//
	// Any of "transform", "extract", "route", "classify", "send", "split", "join",
	// "analyze", "payload_shaping", "enrich", "parse", "render", "read_memory",
	// "write_memory".
	FunctionType FunctionType `json:"functionType"`
	// Version number of the function. Only set for function calls.
	FunctionVersionNum int64 `json:"functionVersionNum"`
	// Input to the main function call.
	Input CallInput `json:"input"`
	// Status of call.
	//
	// Any of "pending", "running", "completed", "failed".
	Status CallStatus `json:"status"`
	// Unique identifier of the workflow. Only set when `callType` is `workflow`.
	WorkflowID string `json:"workflowID"`
	// Name of the workflow. Only set when `callType` is `workflow`.
	WorkflowName string `json:"workflowName"`
	// Version number of the workflow. Only set when `callType` is `workflow`.
	WorkflowVersionNum int64 `json:"workflowVersionNum"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CallID             respjson.Field
		CallType           respjson.Field
		CreatedAt          respjson.Field
		Errors             respjson.Field
		Outputs            respjson.Field
		TraceURL           respjson.Field
		URL                respjson.Field
		CallReferenceID    respjson.Field
		FinishedAt         respjson.Field
		FunctionID         respjson.Field
		FunctionName       respjson.Field
		FunctionType       respjson.Field
		FunctionVersionNum respjson.Field
		Input              respjson.Field
		Status             respjson.Field
		WorkflowID         respjson.Field
		WorkflowName       respjson.Field
		WorkflowVersionNum respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r Call) RawJSON() string { return r.JSON.raw }
func (r *Call) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// What kind of call this is. Always present.
//
//   - `workflow` — created by `POST /v3/workflows/{workflowName}/call`; carries the
//     `workflow*` fields.
//   - `direct_function` / `adhoc_function` — a call against a single function;
//     carries the `function*` fields instead.
type CallCallType string

const (
	CallCallTypeWorkflow       CallCallType = "workflow"
	CallCallTypeDirectFunction CallCallType = "direct_function"
	CallCallTypeAdhocFunction  CallCallType = "adhoc_function"
)

// Input to the main function call.
type CallInput struct {
	BatchFiles CallInputBatchFiles `json:"batchFiles"`
	SingleFile CallInputSingleFile `json:"singleFile"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		BatchFiles  respjson.Field
		SingleFile  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallInput) RawJSON() string { return r.JSON.raw }
func (r *CallInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallInputBatchFiles struct {
	Inputs []CallInputBatchFilesInput `json:"inputs"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Inputs      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallInputBatchFiles) RawJSON() string { return r.JSON.raw }
func (r *CallInputBatchFiles) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallInputBatchFilesInput struct {
	// Input type of the file
	InputType string `json:"inputType"`
	// Item reference ID
	ItemReferenceID string `json:"itemReferenceID"`
	// Presigned S3 URL for the file
	S3URL string `json:"s3URL"`
	// Caller-supplied label for this document (max 1000 characters), echoed back from
	// the request.
	Tag string `json:"tag"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		InputType       respjson.Field
		ItemReferenceID respjson.Field
		S3URL           respjson.Field
		Tag             respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallInputBatchFilesInput) RawJSON() string { return r.JSON.raw }
func (r *CallInputBatchFilesInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallInputSingleFile struct {
	// Input type of the file
	InputType string `json:"inputType"`
	// Presigned S3 URL for the file
	S3URL string `json:"s3URL"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		InputType   respjson.Field
		S3URL       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallInputSingleFile) RawJSON() string { return r.JSON.raw }
func (r *CallInputSingleFile) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Status of call.
type CallStatus string

const (
	CallStatusPending   CallStatus = "pending"
	CallStatusRunning   CallStatus = "running"
	CallStatusCompleted CallStatus = "completed"
	CallStatusFailed    CallStatus = "failed"
)

type CallGetResponse struct {
	// A call returned by the V3 API.
	//
	// Compared to the V2 `Call` model:
	//
	//   - Terminal outputs are split into `outputs` (non-error events) and `errors`
	//     (error events)
	//   - The deprecated `functionCalls` field is removed (use
	//     `GET /v3/calls/{callID}/trace`)
	//   - `url` and `traceUrl` hint fields are included for resource discovery
	//
	// Most calls are workflow calls, and `POST /v3/workflows/{workflowName}/call` only
	// ever creates those. `GET /v3/calls` and `GET /v3/calls/{callID}` also return
	// direct and adhoc function calls, which carry the function-scoped fields instead
	// of the workflow-scoped ones — read `callType` to tell them apart.
	Call Call `json:"call"`
	// Error message if the call retrieval failed, or if the call itself failed when
	// using `wait=true`.
	Error string `json:"error"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Call        respjson.Field
		Error       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallGetResponse) RawJSON() string { return r.JSON.raw }
func (r *CallGetResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// What a workflow call read from memory: its selectors and the entries they
// resolved to when bem accepted the call. Present only on calls of a workflow with
// a Read Memory node.
//
// The Extract that the Read Memory node feeds receives these entries as context.
// An evaluation of that Extract's output runs without the Read Capture.
type CallReadCapture struct {
	// The entries the selectors resolved to: at most 20.
	Entries []MemoryEntrySnapshot `json:"entries" api:"required"`
	// The call's selectors in normalized form, for example
	// `bem://memory/buckets/supplier-1042?kind=invoice`. They can differ in form from
	// the strings the call sent.
	Selectors []string `json:"selectors" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Entries     respjson.Field
		Selectors   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallReadCapture) RawJSON() string { return r.JSON.raw }
func (r *CallReadCapture) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Response from `GET /v3/calls/{callID}/trace`.
//
// Contains the full execution DAG as flat arrays of function calls and events.
// Reconstruct the graph using `FunctionCallResponseBase.sourceEventID` (the event
// that spawned each function call) and each event's `functionCallID` (the function
// call that emitted it).
type CallGetTraceResponse struct {
	// Error message if trace retrieval failed.
	Error string `json:"error"`
	// Full execution DAG of a call as flat arrays. Reconstruct the graph using
	// FunctionCallResponseBase.sourceEventID and each event's functionCallID.
	Trace CallGetTraceResponseTrace `json:"trace"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Error       respjson.Field
		Trace       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallGetTraceResponse) RawJSON() string { return r.JSON.raw }
func (r *CallGetTraceResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Full execution DAG of a call as flat arrays. Reconstruct the graph using
// FunctionCallResponseBase.sourceEventID and each event's functionCallID.
type CallGetTraceResponseTrace struct {
	// All events emitted within this call, polymorphic by eventType.
	Events []any `json:"events" api:"required"`
	// All function calls executed within this call.
	FunctionCalls []CallGetTraceResponseTraceFunctionCall `json:"functionCalls" api:"required"`
	// What the call read from Structured Memory. Present only for a call of a workflow
	// with a Read Memory node.
	ReadCapture CallReadCapture `json:"readCapture"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Events        respjson.Field
		FunctionCalls respjson.Field
		ReadCapture   respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallGetTraceResponseTrace) RawJSON() string { return r.JSON.raw }
func (r *CallGetTraceResponseTrace) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallGetTraceResponseTraceFunctionCall struct {
	// Unique identifier for this function call
	FunctionCallID string `json:"functionCallID" api:"required"`
	// ID of the function that was called
	FunctionID string `json:"functionID" api:"required"`
	// Name of the function that was called
	FunctionName string `json:"functionName" api:"required"`
	// User-provided reference ID for tracking
	ReferenceID string `json:"referenceID" api:"required"`
	// The date and time this function call started.
	StartedAt time.Time `json:"startedAt" api:"required" format:"date-time"`
	// The status of the action.
	//
	// Any of "pending", "running", "completed", "failed".
	Status string `json:"status" api:"required"`
	// The type of the function.
	//
	// Any of "transform", "extract", "route", "classify", "send", "split", "join",
	// "analyze", "payload_shaping", "enrich", "parse", "render", "read_memory",
	// "write_memory".
	Type FunctionType `json:"type" api:"required"`
	// Array of activity steps for this function call
	Activity []CallGetTraceResponseTraceFunctionCallActivity `json:"activity"`
	// The date and time this function call finished. Absent while still running.
	FinishedAt time.Time `json:"finishedAt" format:"date-time"`
	// Version number of the function
	FunctionVersionNum int64 `json:"functionVersionNum"`
	// The labelled outlet on the upstream node that routed execution to this call.
	// Absent for root calls, unlabelled edges, and pre-migration rows.
	IncomingDestinationName string `json:"incomingDestinationName"`
	// Array of all file inputs with their S3 URLs
	Inputs []CallGetTraceResponseTraceFunctionCallInput `json:"inputs"`
	// Input type for single file input (set when there's exactly one file input)
	InputType string `json:"inputType"`
	// Presigned S3 URL for single file input (set when there's exactly one file input)
	S3URL string `json:"s3URL"`
	// ID of the event that spawned this function call (for DAG reconstruction). Nil
	// for the root function call.
	SourceEventID string `json:"sourceEventID"`
	// ID of the function call that spawned this function call (for DAG reconstruction)
	SourceFunctionCallID string `json:"sourceFunctionCallID"`
	// ID of the workflow call this function call belongs to (top-level execution
	// context)
	WorkflowCallID string `json:"workflowCallID"`
	// Name of the workflow DAG call-site node this function call is executing. Absent
	// for non-workflow calls and pre-migration rows.
	WorkflowNodeName string `json:"workflowNodeName"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		FunctionCallID          respjson.Field
		FunctionID              respjson.Field
		FunctionName            respjson.Field
		ReferenceID             respjson.Field
		StartedAt               respjson.Field
		Status                  respjson.Field
		Type                    respjson.Field
		Activity                respjson.Field
		FinishedAt              respjson.Field
		FunctionVersionNum      respjson.Field
		IncomingDestinationName respjson.Field
		Inputs                  respjson.Field
		InputType               respjson.Field
		S3URL                   respjson.Field
		SourceEventID           respjson.Field
		SourceFunctionCallID    respjson.Field
		WorkflowCallID          respjson.Field
		WorkflowNodeName        respjson.Field
		ExtraFields             map[string]respjson.Field
		raw                     string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallGetTraceResponseTraceFunctionCall) RawJSON() string { return r.JSON.raw }
func (r *CallGetTraceResponseTraceFunctionCall) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallGetTraceResponseTraceFunctionCallActivity struct {
	DisplayName string `json:"displayName"`
	// Any of "pending", "running", "completed", "failed".
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DisplayName respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallGetTraceResponseTraceFunctionCallActivity) RawJSON() string { return r.JSON.raw }
func (r *CallGetTraceResponseTraceFunctionCallActivity) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallGetTraceResponseTraceFunctionCallInput struct {
	// Input type of the file
	InputType string `json:"inputType"`
	// Item reference ID for batch inputs
	ItemReferenceID string `json:"itemReferenceID"`
	// Presigned S3 URL for the file input
	S3URL string `json:"s3URL"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		InputType       respjson.Field
		ItemReferenceID respjson.Field
		S3URL           respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CallGetTraceResponseTraceFunctionCallInput) RawJSON() string { return r.JSON.raw }
func (r *CallGetTraceResponseTraceFunctionCallInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CallListParams struct {
	EndingBefore param.Opt[string] `query:"endingBefore,omitzero" json:"-"`
	Limit        param.Opt[int64]  `query:"limit,omitzero" json:"-"`
	// Case-insensitive substring match against `callReferenceID`.
	ReferenceIDSubstring param.Opt[string] `query:"referenceIDSubstring,omitzero" json:"-"`
	StartingAfter        param.Opt[string] `query:"startingAfter,omitzero" json:"-"`
	CallIDs              []string          `query:"callIDs,omitzero" json:"-"`
	// Filter by call type. Omit to return every call regardless of type.
	//
	// Any of "workflow", "direct_function", "adhoc_function".
	CallTypes []string `query:"callTypes,omitzero" json:"-"`
	// Filter by function API ID. Only matches function calls — workflow calls carry no
	// function reference of their own.
	FunctionIDs []string `query:"functionIDs,omitzero" json:"-"`
	// Filter by function name. Only matches function calls.
	FunctionNames []string `query:"functionNames,omitzero" json:"-"`
	ReferenceIDs  []string `query:"referenceIDs,omitzero" json:"-"`
	// Any of "asc", "desc".
	SortOrder CallListParamsSortOrder `query:"sortOrder,omitzero" json:"-"`
	// Filter by one or more statuses.
	//
	// Any of "pending", "running", "completed", "failed".
	Statuses      []string `query:"statuses,omitzero" json:"-"`
	WorkflowIDs   []string `query:"workflowIDs,omitzero" json:"-"`
	WorkflowNames []string `query:"workflowNames,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [CallListParams]'s query parameters as `url.Values`.
func (r CallListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type CallListParamsSortOrder string

const (
	CallListParamsSortOrderAsc  CallListParamsSortOrder = "asc"
	CallListParamsSortOrderDesc CallListParamsSortOrder = "desc"
)
