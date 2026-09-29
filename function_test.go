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

func TestFunctionNewWithOptionalParams(t *testing.T) {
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
	_, err := client.Functions.New(context.TODO(), bem.FunctionNewParams{
		CreateFunction: bem.CreateFunctionUnionParam{
			OfExtract: &bem.CreateFunctionExtractParam{
				FunctionName:           "functionName",
				DisplayName:            bem.String("displayName"),
				EnableBoundingBoxes:    bem.Bool(true),
				OutputSchema:           map[string]any{},
				OutputSchemaName:       bem.String("outputSchemaName"),
				PreCount:               bem.Bool(true),
				SuperExtract:           bem.Bool(true),
				TabularChunkingEnabled: bem.Bool(true),
				Tags:                   []string{"string"},
			},
		},
	})
	if err != nil {
		var apierr *bem.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestFunctionGetWithOptionalParams(t *testing.T) {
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
	_, err := client.Functions.Get(
		context.TODO(),
		"functionName",
		bem.FunctionGetParams{
			IncludeExtraSettings: bem.Bool(true),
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

func TestFunctionUpdateWithOptionalParams(t *testing.T) {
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
	_, err := client.Functions.Update(
		context.TODO(),
		"functionName",
		bem.FunctionUpdateParams{
			UpdateFunction: bem.UpdateFunctionUnionParam{
				OfExtract: &bem.UpdateFunctionExtractParam{
					DisplayName:            bem.String("displayName"),
					EnableBoundingBoxes:    bem.Bool(true),
					FunctionName:           bem.String("functionName"),
					OutputSchema:           map[string]any{},
					OutputSchemaName:       bem.String("outputSchemaName"),
					PreCount:               bem.Bool(true),
					SuperExtract:           bem.Bool(true),
					TabularChunkingEnabled: bem.Bool(true),
					Tags:                   []string{"string"},
				},
			},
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

func TestFunctionListWithOptionalParams(t *testing.T) {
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
	_, err := client.Functions.List(context.TODO(), bem.FunctionListParams{
		DisplayName:             bem.String("displayName"),
		EndingBefore:            bem.String("endingBefore"),
		FunctionIDs:             []string{"string"},
		FunctionNames:           []string{"string"},
		IncludeExtraSettings:    bem.Bool(true),
		Limit:                   bem.Int(1),
		SortOrder:               bem.FunctionListParamsSortOrderAsc,
		StartingAfter:           bem.String("startingAfter"),
		Tags:                    []string{"string"},
		Types:                   []bem.FunctionType{bem.FunctionTypeTransform},
		WorkflowIDs:             []string{"string"},
		WorkflowIDVersionNums:   []string{"string"},
		WorkflowNames:           []string{"string"},
		WorkflowNameVersionNums: []string{"string"},
	})
	if err != nil {
		var apierr *bem.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestFunctionDelete(t *testing.T) {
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
	err := client.Functions.Delete(context.TODO(), "functionName")
	if err != nil {
		var apierr *bem.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestFunctionCompareMetricsWithOptionalParams(t *testing.T) {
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
	_, err := client.Functions.CompareMetrics(context.TODO(), bem.FunctionCompareMetricsParams{
		FunctionName:         "invoice-extractor",
		BaselineVersionNum:   bem.Int(2),
		ComparisonVersionNum: bem.Int(3),
		IsRegression:         bem.Bool(true),
	})
	if err != nil {
		var apierr *bem.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestFunctionEstimateReviewRequirementsWithOptionalParams(t *testing.T) {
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
	_, err := client.Functions.EstimateReviewRequirements(context.TODO(), bem.FunctionEstimateReviewRequirementsParams{
		FunctionName:       "invoice-extractor",
		ConfidenceLevels:   []int64{0},
		ConfidenceMethod:   bem.FunctionEstimateReviewRequirementsParamsConfidenceMethodWald,
		EvaluationVersion:  bem.FunctionEstimateReviewRequirementsParamsEvaluationVersion0_1_0Gemini,
		FunctionVersionNum: bem.Int(2),
		IsRegression:       bem.Bool(true),
		MarginOfError:      bem.Float(0.05),
		ThresholdMax:       bem.Float(0),
		ThresholdMin:       bem.Float(0),
		ThresholdStep:      bem.Float(0.001),
	})
	if err != nil {
		var apierr *bem.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestFunctionGetMetricsWithOptionalParams(t *testing.T) {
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
	_, err := client.Functions.GetMetrics(context.TODO(), bem.FunctionGetMetricsParams{
		DisplayName:             bem.String("displayName"),
		EndingBefore:            bem.String("endingBefore"),
		FunctionIDs:             []string{"string"},
		FunctionNames:           []string{"string"},
		Limit:                   bem.Int(1),
		SortOrder:               bem.FunctionGetMetricsParamsSortOrderAsc,
		StartingAfter:           bem.String("startingAfter"),
		Tags:                    []string{"string"},
		Types:                   []bem.FunctionType{bem.FunctionTypeTransform},
		WorkflowIDs:             []string{"string"},
		WorkflowIDVersionNums:   []string{"string"},
		WorkflowNames:           []string{"string"},
		WorkflowNameVersionNums: []string{"string"},
	})
	if err != nil {
		var apierr *bem.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}
