package main

import (
	"testing"

	sdk "valetudo-plugins/sdk/go"
)

func TestTemplateCatalogCompleteness(t *testing.T) {
	if err := sdk.ValidateCatalog(appCatalog, sdk.SupportedLangs); err != nil {
		t.Fatalf("template appCatalog completeness error: %v", err)
	}
}
