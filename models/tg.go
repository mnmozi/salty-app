package models

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

type TgService struct {
	Templates_s3_service *S3Service
	Openai_svc           *OpenAIService
}

func (tg *TgService) Suggest(userInput, templateKeyName *string) (*string, error) {

	// // Convert schema to json.RawMessage
	// bodyBytes, err := tg.Templates_s3_service.GetObject(templateKeyName)
	// if err != nil {
	// 	return nil, err
	// }
	// schema := json.RawMessage(bodyBytes)

	// Read the schema from the file using os.ReadFile
	schemaFilePath := "./lb-modules.json"
	fileContent, err := os.ReadFile(schemaFilePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read schema file '%s': %w", schemaFilePath, err)
	}

	var schema json.RawMessage = fileContent

	// Convert the file content to json.RawMessage
	ctx := context.Background()
	first_response, err := tg.Openai_svc.Suggest(userInput, schema, ctx)
	if err != nil {
		return nil, fmt.Errorf("CreateChatCompletion error: %w", err)
	}
	jsonOutput := *first_response

	var jsonData map[string]interface{}
	err = json.Unmarshal([]byte(jsonOutput), &jsonData)
	if err != nil {
		return nil, fmt.Errorf("error unmarshalling JSON response: %w", err)
	}

	var schemaMap map[string]interface{}
	if err := json.Unmarshal(schema, &schemaMap); err != nil {
		return nil, fmt.Errorf("error unmarshalling JSON schema: %w", err)
	}

	var tipsOutput []ErrorTip
	searchKey := "USER_ERROR"
	searchUserError(&searchKey, jsonData, "", schemaMap, &tipsOutput)

	yamlOutput, err := yaml.Marshal(jsonData)
	if err != nil {
		return nil, fmt.Errorf("error converting JSON to YAML: %w", err)
	}

	yamlResult := string(yamlOutput)
	output := fmt.Sprintf("result: %v, tips: %v", yamlResult, tipsOutput)
	fmt.Println("Generated YAML Output:\n", yamlResult)
	return &output, nil
}

// Struct to hold USER_ERROR details
type ErrorTip struct {
	Path        string `json:"path"`
	Description string `json:"description"`
}

// Function to recursively search for "USER_ERROR" and collect tips
func searchUserError(searchKey *string, data map[string]interface{}, path string, schema map[string]interface{}, output *[]ErrorTip) {
	for key, value := range data {
		currentPath := path + "." + key

		switch v := value.(type) {
		case string:
			if v == *searchKey { //"USER_ERROR" {
				description := getDescription(schema, currentPath[1:])
				*output = append(*output, ErrorTip{Path: currentPath[1:], Description: description})
			}
		case map[string]interface{}:
			searchUserError(searchKey, v, currentPath, schema, output)
		case []interface{}:
			for i, item := range v {
				if obj, ok := item.(map[string]interface{}); ok {
					searchUserError(searchKey, obj, fmt.Sprintf("%s[%d]", currentPath, i), schema, output)
				}
			}
		}
	}
}

func getDescription(schema map[string]interface{}, path string) string {
	keys := strings.Split(path, ".")
	schemaData := schema

	for _, key := range keys {
		// Handle array cases like key[0]
		key = strings.Split(key, "[")[0]

		props, ok := schemaData["properties"].(map[string]interface{})
		if !ok {
			return "No description found"
		}

		fieldSchema, exists := props[key]
		if !exists {
			return "No description found"
		}

		schemaData, _ = fieldSchema.(map[string]interface{})
	}

	if desc, exists := schemaData["description"].(string); exists {
		return desc
	}
	return "No description available"
}

// func getDescription(schema map[string]interface{}, path string) string {
// 	keys := strings.Split(path, ".")
// 	schemaData := schema

// 	for _, key := range keys {
// 		// Handle array cases like key[0]
// 		if strings.Contains(key, "[") {
// 			key = key[:strings.Index(key, "[")] // Remove index
// 		}

// 		// Navigate schema properties
// 		if val, exists := schemaData["properties"]; exists {
// 			if props, ok := val.(map[string]interface{}); ok {
// 				if fieldSchema, fieldExists := props[key]; fieldExists {
// 					if fieldMap, isMap := fieldSchema.(map[string]interface{}); isMap {
// 						schemaData = fieldMap
// 					}
// 				} else {
// 					return "No description found"
// 				}
// 			}
// 		}
// 	}

// 	// Return description if found
// 	if desc, exists := schemaData["description"].(string); exists {
// 		return desc
// 	}
// 	return "No description available"
// }
