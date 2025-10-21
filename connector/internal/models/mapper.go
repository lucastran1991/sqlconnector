package models

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
)

type ModelMapping struct {
	ModelID       string            `json:"model_id"`
	AttributeList map[string]string `json:"attribute_list"`
}

var modelMappings map[string]ModelMapping

func LoadFieldMappings(filepath string) error {
	file, err := ioutil.ReadFile(filepath)
	if err != nil {
		return err
	}

	err = json.Unmarshal(file, &modelMappings)
	if err != nil {
		return err
	}

	log.Printf("Field mappings loaded successfully. %d models found.\n", len(modelMappings))
	return nil
}

func GetEncryptedTableName(modelName string) (string, error) {
	model, exists := modelMappings[modelName]
	if !exists {
		return "", fmt.Errorf("model '%s' not found in mappings", modelName)
	}
	return model.ModelID, nil
}

func GetEncryptedField(modelName, fieldName string) (string, error) {
	model, exists := modelMappings[modelName]
	if !exists {
		return "", fmt.Errorf("model '%s' not found in mappings", modelName)
	}
	
	encryptedField, exists := model.AttributeList[fieldName]
	if !exists {
		return "", fmt.Errorf("field '%s' not found in model '%s'", fieldName, modelName)
	}
	
	return encryptedField, nil
}

func GetAllFields(modelName string) (map[string]string, error) {
	model, exists := modelMappings[modelName]
	if !exists {
		return nil, fmt.Errorf("model '%s' not found in mappings", modelName)
	}
	return model.AttributeList, nil
}
