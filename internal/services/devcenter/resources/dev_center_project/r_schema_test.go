// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package dev_center_project

import (
	"testing"

	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func TestDevCenterProjectSchema_newArguments(t *testing.T) {
	args := (Resource{}).Arguments()

	displayName, ok := args["display_name"]
	if !ok {
		t.Fatalf("expected `display_name` to be present in schema")
	}
	if !displayName.Optional || displayName.Type != pluginsdk.TypeString {
		t.Fatalf("expected `display_name` to be an optional string")
	}

	syncTypes, ok := args["catalog_item_sync_types"]
	if !ok {
		t.Fatalf("expected `catalog_item_sync_types` to be present in schema")
	}
	if !syncTypes.Optional || syncTypes.Type != pluginsdk.TypeSet {
		t.Fatalf("expected `catalog_item_sync_types` to be an optional set")
	}

	elemSchema, ok := syncTypes.Elem.(*pluginsdk.Schema)
	if !ok || elemSchema.ValidateFunc == nil {
		t.Fatalf("expected `catalog_item_sync_types` elem schema to have a ValidateFunc")
	}

	if _, errs := elemSchema.ValidateFunc("EnvironmentDefinition", "catalog_item_sync_types"); len(errs) != 0 {
		t.Fatalf("expected `EnvironmentDefinition` to be valid, got errors: %v", errs)
	}

	if _, errs := elemSchema.ValidateFunc("InvalidType", "catalog_item_sync_types"); len(errs) == 0 {
		t.Fatalf("expected `InvalidType` to fail validation")
	}
}
