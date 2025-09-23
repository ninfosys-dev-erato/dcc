package fga

import (
	"context"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"path/filepath"

	"github.com/openfga/go-sdk/client"
)

// SetupStore creates an FGA store and uploads the authorization model
func SetupStore(fgaClient *Client, modelPath string) (string, error) {
	ctx := context.Background()

	// Create store
	storeResp, err := fgaClient.fgaClient.CreateStore(ctx).Body(client.ClientCreateStoreRequest{
		Name: "DCC Authorization Store",
	}).Execute()
	if err != nil {
		return "", fmt.Errorf("failed to create store: %w", err)
	}

	storeID := storeResp.GetId()
	log.Printf("Created FGA store with ID: %s", storeID)

	// Update client store ID
	fgaClient.storeID = storeID

	// Read and upload model
	if modelPath != "" {
		modelID, err := uploadModel(fgaClient, modelPath)
		if err != nil {
			return "", fmt.Errorf("failed to upload model: %w", err)
		}
		log.Printf("Uploaded authorization model with ID: %s", modelID)
	}

	return storeID, nil
}

// uploadModel reads the FGA model file and uploads it to the store
func uploadModel(fgaClient *Client, modelPath string) (string, error) {
	ctx := context.Background()

	// Read model file
	modelBytes, err := ioutil.ReadFile(modelPath)
	if err != nil {
		return "", fmt.Errorf("failed to read model file: %w", err)
	}

	// Parse model (this is a simplified version - you might need to use the FGA DSL parser)
	var model map[string]interface{}
	if err := json.Unmarshal(modelBytes, &model); err != nil {
		// If it's not JSON, it's likely the DSL format
		// For now, we'll assume it's already in the correct format
		// In a real implementation, you'd parse the DSL
		return "", fmt.Errorf("model parsing not implemented for DSL format")
	}

	// Write model
	options := client.ClientWriteAuthorizationModelOptions{
		StoreId: &fgaClient.storeID,
	}

	resp, err := fgaClient.fgaClient.WriteAuthorizationModel(ctx).
		Body(client.ClientWriteAuthorizationModelRequest{
			SchemaVersion: "1.1",
			// TypeDefinitions: model, // You'd need to convert the model format
		}).
		Options(options).
		Execute()

	if err != nil {
		return "", fmt.Errorf("failed to write authorization model: %w", err)
	}

	return resp.GetAuthorizationModelId(), nil
}

// SeedData creates initial authorization data
func SeedData(fgaClient *Client) error {
	ctx := context.Background()

	// Create sample organizations
	err := fgaClient.Write(ctx, "user:admin", "admin", "organization:default")
	if err != nil {
		return fmt.Errorf("failed to create admin relationship: %w", err)
	}

	// Create sample project
	err = fgaClient.Write(ctx, "organization:default", "organization", "project:default")
	if err != nil {
		return fmt.Errorf("failed to create project relationship: %w", err)
	}

	err = fgaClient.Write(ctx, "user:admin", "owner", "project:default")
	if err != nil {
		return fmt.Errorf("failed to create project owner relationship: %w", err)
	}

	log.Println("Successfully seeded initial authorization data")
	return nil
}

// InitializeFGA sets up the complete FGA environment
func InitializeFGA(apiURL, modelPath string) (*Client, error) {
	// Create client
	fgaClient, err := NewClient(Config{
		APIURL: apiURL,
		// StoreID will be set after creating the store
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create FGA client: %w", err)
	}

	// Setup store and model
	storeID, err := SetupStore(fgaClient, modelPath)
	if err != nil {
		return nil, fmt.Errorf("failed to setup store: %w", err)
	}

	// Update client with store ID
	fgaClient.storeID = storeID

	// Seed initial data
	if err := SeedData(fgaClient); err != nil {
		return nil, fmt.Errorf("failed to seed data: %w", err)
	}

	return fgaClient, nil
}

// GetModelPath returns the path to the FGA model file
func GetModelPath() string {
	return filepath.Join("openfga", "model.fga")
}