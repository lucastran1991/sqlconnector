package db

import (
	"testing"
)

func TestConnect(t *testing.T) {
	// Load DB config
	LoadDBConfigFromFile("../../../postgres.config")
	
	db, err := Connect()
	if err != nil {
		t.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()
}
