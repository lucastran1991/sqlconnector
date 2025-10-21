package db

import (
	"database/sql"
	"fmt"
	"log"
	"sqlconnector/internal/models"
)

func CreateRecord(db *sql.DB, modelName string, data map[string]interface{}) error {
	// Get encrypted table name
	tableName, err := models.GetEncryptedTableName(modelName)
	if err != nil {
		return fmt.Errorf("failed to get table name: %v", err)
	}
	
	fields := ""
	values := ""
	params := []interface{}{}
	
	// Constructing query with encrypted fields
	idx := 1
	for key, val := range data {
		encryptedField, err := models.GetEncryptedField(modelName, key)
		if err != nil {
			return fmt.Errorf("failed to get encrypted field: %v", err)
		}
		
		if idx > 1 {
			fields += ", "
			values += ", "
		}
		fields += encryptedField
		values += fmt.Sprintf("$%d", idx)
		params = append(params, val)
		idx++
	}
	
	query := fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s)", tableName, fields, values)
	log.Printf("Executing query: %s with params: %v", query, params)
	
	_, err = db.Exec(query, params...)
	if err != nil {
		log.Printf("Error creating record: %v", err)
		return err
	}

	log.Println("Record created successfully.")
	return nil
}

// Additional CRUD operations can be added following the same pattern
