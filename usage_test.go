// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package khulnasoftapi_test

import (
	"context"
	"os"
	"testing"

	"github.com/khulnasoft/khulnasoft-api"
	"github.com/khulnasoft/khulnasoft-api/internal/testutil"
	"github.com/khulnasoft/khulnasoft-api/option"
)

func TestUsage(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := khulnasoftapi.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	pet, err := client.Pet.Update(context.TODO(), khulnasoftapi.PetUpdateParams{
		Pet: khulnasoftapi.PetParam{
			Name:      "doggie",
			PhotoURLs: []string{"string"},
		},
	})
	if err != nil {
		t.Fatalf("err should be nil: %s", err.Error())
	}
	t.Logf("%+v\n", pet.ID)
}
