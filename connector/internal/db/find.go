package db

import (
	"database/sql"
	"fmt"
	"log"
	"sqlconnector/internal/models"
)

func FindRecord(db *sql.DB, modelName string, filters map[string]interface{}) (*sql.Rows, error) {
	// Get encrypted table name
	tableName, err := models.GetEncryptedTableName(modelName)
	if err != nil {
		return nil, fmt.Errorf("failed to get table name: %v", err)
	}
	
	conditions := ""
	params := []interface{}{}
	
	// Constructing query conditions with encrypted fields
	idx := 1
	for key, val := range filters {
		encryptedField, err := models.GetEncryptedField(modelName, key)
		if err != nil {
			return nil, fmt.Errorf("failed to get encrypted field: %v", err)
		}
		
		if idx > 1 {
			conditions += " AND "
		}
		conditions += fmt.Sprintf("%s = $%d", encryptedField, idx)
		params = append(params, val)
		idx++
	}

	query := fmt.Sprintf("SELECT * FROM %s WHERE %s", tableName, conditions)
	log.Printf("Executing query: %s with params: %v", query, params)
	
	rows, err := db.Query(query, params...)
	if err != nil {
		log.Printf("Error finding record: %v", err)
		return nil, err
	}

	log.Println("Records retrieved successfully.")
	return rows, nil
}
