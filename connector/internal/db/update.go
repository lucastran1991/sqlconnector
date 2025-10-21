package db

import (
	"database/sql"
	"fmt"
	"log"
	"sqlconnector/internal/models"
)

func UpdateRecord(db *sql.DB, modelName string, filters map[string]interface{}, data map[string]interface{}) (int64, error) {
	// Get encrypted table name
	tableName, err := models.GetEncryptedTableName(modelName)
	if err != nil {
		return 0, fmt.Errorf("failed to get table name: %v", err)
	}
	
	// Build SET clause
	setClause := ""
	params := []interface{}{}
	idx := 1
	
	for key, val := range data {
		encryptedField, err := models.GetEncryptedField(modelName, key)
		if err != nil {
			return 0, fmt.Errorf("failed to get encrypted field: %v", err)
		}
		
		if idx > 1 {
			setClause += ", "
		}
		setClause += fmt.Sprintf("%s = $%d", encryptedField, idx)
		params = append(params, val)
		idx++
	}
	
	// Build WHERE clause
	whereClause := ""
	for key, val := range filters {
		encryptedField, err := models.GetEncryptedField(modelName, key)
		if err != nil {
			return 0, fmt.Errorf("failed to get encrypted field: %v", err)
		}
		
		if len(whereClause) > 0 {
			whereClause += " AND "
		}
		whereClause += fmt.Sprintf("%s = $%d", encryptedField, idx)
		params = append(params, val)
		idx++
	}
	
	query := fmt.Sprintf("UPDATE %s SET %s WHERE %s", tableName, setClause, whereClause)
	log.Printf("Executing query: %s with params: %v", query, params)
	
	result, err := db.Exec(query, params...)
	if err != nil {
		log.Printf("Error updating record: %v", err)
		return 0, err
	}
	
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return 0, err
	}

	log.Printf("Updated %d record(s)", rowsAffected)
	return rowsAffected, nil
}

