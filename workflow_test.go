// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package bem_test

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/bem-team/bem-go-sdk"
	"github.com/bem-team/bem-go-sdk/internal/testutil"
	"github.com/bem-team/bem-go-sdk/option"
)

func TestWorkflowNewWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := bem.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.Workflows.New(context.TODO(), bem.WorkflowNewParams{
		MainNodeName: "mainNodeName",
		Name:         "name",
		Nodes: []bem.WorkflowNodeParam{{
			Function: bem.FunctionVersionIdentifierParam{
				ID:         bem.String("id"),
				Name:       bem.String("name"),
				VersionNum: bem.Int(0),
			},
			Metadata: map[string]any{},
			Name:     bem.String("name"),
		}},
		Connectors: []bem.WorkflowConnectorParam{{
			Name:        "name",
			Type:        bem.WorkflowConnectorTypeParagon,
			ConnectorID: bem.String("connectorID"),
			Paragon: bem.WorkflowConnectorParagonParam{
				Configuration: map[string]any{},
				Integration:   bem.String("integration"),
			},
		}},
		DisplayName: bem.String("displayName"),
		Edges: []bem.WorkflowEdgeParam{{
			DestinationNodeName: "destinationNodeName",
			SourceNodeName:      "sourceNodeName",
			DestinationName:     bem.String("destinationName"),
			Metadata:            map[string]any{},
		}},
		Tags: []string{"string"},
	})
	if err != nil {
		var apierr *bem.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestWorkflowGet(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := bem.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.Workflows.Get(context.TODO(), "workflowName")
	if err != nil {
		var apierr *bem.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestWorkflowUpdateWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := bem.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.Workflows.Update(
		context.TODO(),
		"workflowName",
		bem.WorkflowUpdateParams{
			Connectors: []bem.WorkflowConnectorParam{{
				Name:        "name",
				Type:        bem.WorkflowConnectorTypeParagon,
				ConnectorID: bem.String("connectorID"),
				Paragon: bem.WorkflowConnectorParagonParam{
					Configuration: map[string]any{},
					Integration:   bem.String("integration"),
				},
			}},
			DisplayName: bem.String("displayName"),
			Edges: []bem.WorkflowEdgeParam{{
				DestinationNodeName: "destinationNodeName",
				SourceNodeName:      "sourceNodeName",
				DestinationName:     bem.String("destinationName"),
				Metadata:            map[string]any{},
			}},
			MainNodeName: bem.String("mainNodeName"),
			Name:         bem.String("name"),
			Nodes: []bem.WorkflowNodeParam{{
				Function: bem.FunctionVersionIdentifierParam{
					ID:         bem.String("id"),
					Name:       bem.String("name"),
					VersionNum: bem.Int(0),
				},
				Metadata: map[string]any{},
				Name:     bem.String("name"),
			}},
			Tags: []string{"string"},
		},
	)
	if err != nil {
		var apierr *bem.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestWorkflowListWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := bem.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.Workflows.List(context.TODO(), bem.WorkflowListParams{
		DisplayName:             bem.String("displayName"),
		EndingBefore:            bem.String("endingBefore"),
		FunctionIDs:             []string{"string"},
		FunctionIDVersionNums:   []string{"string"},
		FunctionNames:           []string{"string"},
		FunctionNameVersionNums: []string{"string"},
		Limit:                   bem.Int(1),
		SortOrder:               bem.WorkflowListParamsSortOrderAsc,
		StartingAfter:           bem.String("startingAfter"),
		Tags:                    []string{"string"},
		WorkflowIDs:             []string{"string"},
		WorkflowNames:           []string{"string"},
	})
	if err != nil {
		var apierr *bem.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestWorkflowDelete(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := bem.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.Workflows.Delete(context.TODO(), "workflowName")
	if err != nil {
		var apierr *bem.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestWorkflowCallWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := bem.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.Workflows.Call(
		context.TODO(),
		"workflowName",
		bem.WorkflowCallParams{
			Input: bem.WorkflowCallParamsInput{
				BatchFiles: bem.WorkflowCallParamsInputBatchFiles{
					Inputs: []bem.WorkflowCallParamsInputBatchFilesInput{{
						InputContent:    "inputContent",
						InputType:       bem.InputTypeCsv,
						ItemReferenceID: bem.String("itemReferenceID"),
						Tag:             bem.String("tag"),
					}},
				},
				SingleFile: bem.FileInputParam{
					InputContent: "inputContent",
					InputType:    bem.InputTypeCsv,
				},
			},
			Wait:            bem.Bool(true),
			Bucket:          bem.String("bucket"),
			CallReferenceID: bem.String("callReferenceID"),
			Memory: bem.WorkflowCallParamsMemory{
				Read:  []string{"string"},
				Write: bem.String("write"),
			},
			Metadata: map[string]any{},
		},
	)
	if err != nil {
		var apierr *bem.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestWorkflowCopyWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := bem.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.Workflows.Copy(context.TODO(), bem.WorkflowCopyParams{
		SourceWorkflowName:       "sourceWorkflowName",
		TargetWorkflowName:       "targetWorkflowName",
		SourceWorkflowVersionNum: bem.Int(1),
		Tags:                     []string{"string"},
		TargetDisplayName:        bem.String("targetDisplayName"),
		TargetEnvironment:        bem.String("targetEnvironment"),
	})
	if err != nil {
		var apierr *bem.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}
