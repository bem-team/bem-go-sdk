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

func TestStructuredMemoryKindNewWithOptionalParams(t *testing.T) {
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
	_, err := client.StructuredMemory.Kinds.New(context.TODO(), bem.StructuredMemoryKindNewParams{
		AttributesSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"invoiceNumber": map[string]any{
					"type": "string",
				},
				"totalAmount": map[string]any{
					"type": "number",
				},
			},
			"required": []string{
				"invoiceNumber",
				"totalAmount",
			},
		},
		Name: "invoice",
		File: bem.MemoryKindFileRuleParam{
			InputTypes: []bem.MemoryEntryFileType{bem.MemoryEntryFileTypePdf},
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

func TestStructuredMemoryKindListWithOptionalParams(t *testing.T) {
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
	_, err := client.StructuredMemory.Kinds.List(context.TODO(), bem.StructuredMemoryKindListParams{
		EndingBefore:  bem.String("endingBefore"),
		Limit:         bem.Int(0),
		StartingAfter: bem.String("startingAfter"),
	})
	if err != nil {
		var apierr *bem.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}
