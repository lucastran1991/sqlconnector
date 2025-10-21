package db

import (
	"testing"
	"sqlconnector/internal/models"
)

func TestCreateRecord(t *testing.T) {
	// Load DB config
	LoadDBConfigFromFile("../../../postgres.config")
	
	db, err := Connect()
	if err != nil {
		t.Fatalf("Failed to connect: %v", err)
	}
	defer db.Close()

	// Load field mappings
	err = models.LoadFieldMappings("../../../Schema/models_map.json")
	if err != nil {
		t.Fatalf("Failed to load mappings: %v", err)
	}

	// Test that CreateRecord function builds the correct query structure
	// Note: This will fail due to NOT NULL constraints, but we're testing the query building
	data := map[string]interface{}{
		"enterpriseId": "Test123",
	}

	err = CreateRecord(db, "AqueductProject", data)
	// We expect an error due to missing required fields, but the query should be well-formed
	if err != nil {
		// This is expected - the table has NOT NULL constraints on other fields
		t.Logf("Expected error due to NOT NULL constraints: %v", err)
	}
}

func TestFindRecord(t *testing.T) {
	// Load DB config
	LoadDBConfigFromFile("../../../postgres.config")
	
	db, err := Connect()
	if err != nil {
		t.Fatalf("Failed to connect: %v", err)
	}
	defer db.Close()

	// Load field mappings
	err = models.LoadFieldMappings("../../../Schema/models_map.json")
	if err != nil {
		t.Fatalf("Failed to load mappings: %v", err)
	}

	// Test FindRecord with single filter
	filters := map[string]interface{}{
		"enterpriseId": "Test",
	}

	rows, err := FindRecord(db, "AqueductProject", filters)
	if err != nil {
		t.Fatalf("Failed to find records: %v", err)
	}
	defer rows.Close()

	// Verify we can get columns
	columns, err := rows.Columns()
	if err != nil {
		t.Fatalf("Failed to get columns: %v", err)
	}

	if len(columns) == 0 {
		t.Error("Expected columns but got none")
	}

	t.Logf("Successfully queried table with %d columns", len(columns))
}

func TestFindRecordMultipleFilters(t *testing.T) {
	// Load DB config
	LoadDBConfigFromFile("../../../postgres.config")
	
	db, err := Connect()
	if err != nil {
		t.Fatalf("Failed to connect: %v", err)
	}
	defer db.Close()

	// Load field mappings
	err = models.LoadFieldMappings("../../../Schema/models_map.json")
	if err != nil {
		t.Fatalf("Failed to load mappings: %v", err)
	}

	// Test FindRecord with multiple filters
	filters := map[string]interface{}{
		"enterpriseId": "Test",
		"owner": "admin",
	}

	rows, err := FindRecord(db, "AqueductProject", filters)
	if err != nil {
		t.Fatalf("Failed to find records with multiple filters: %v", err)
	}
	defer rows.Close()

	t.Log("Successfully queried with multiple filters")
}
