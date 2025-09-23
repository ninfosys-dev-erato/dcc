package fga

import (
	"context"
	"fmt"
	"log"
	"os"

	openfga "github.com/openfga/go-sdk"
	"github.com/openfga/go-sdk/client"
	"github.com/openfga/go-sdk/credentials"
)

type Client struct {
	fgaClient *client.OpenFgaClient
	storeID   string
}

type Config struct {
	APIURL  string
	StoreID string
	ModelID string
}

func NewClient(cfg Config) (*Client, error) {
	fgaClient, err := client.NewSdkClient(&client.ClientConfiguration{
		ApiUrl:      cfg.APIURL,
		Credentials: &credentials.Credentials{Method: credentials.CredentialsMethodNone},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create OpenFGA client: %w", err)
	}

	return &Client{
		fgaClient: fgaClient,
		storeID:   cfg.StoreID,
	}, nil
}

func NewClientFromEnv() (*Client, error) {
	apiURL := os.Getenv("OPENFGA_API_URL")
	if apiURL == "" {
		apiURL = "http://openfga:8080"
	}

	storeID := os.Getenv("OPENFGA_STORE_ID")
	if storeID == "" {
		return nil, fmt.Errorf("OPENFGA_STORE_ID environment variable is required")
	}

	return NewClient(Config{
		APIURL:  apiURL,
		StoreID: storeID,
	})
}

// Check verifies if a user has permission to perform an action on a resource
func (c *Client) Check(ctx context.Context, user, relation, object string) (bool, error) {
	body := client.ClientCheckRequest{
		User:     user,
		Relation: relation,
		Object:   object,
	}

	options := client.ClientCheckOptions{
		StoreId: &c.storeID,
	}

	data, err := c.fgaClient.Check(ctx).Body(body).Options(options).Execute()
	if err != nil {
		return false, fmt.Errorf("failed to check permission: %w", err)
	}

	return data.GetAllowed(), nil
}

// Write creates a relationship tuple
func (c *Client) Write(ctx context.Context, user, relation, object string) error {
	body := client.ClientWriteRequest{
		Writes: []client.ClientTupleKey{
			{
				User:     user,
				Relation: relation,
				Object:   object,
			},
		},
	}

	options := client.ClientWriteOptions{
		StoreId: &c.storeID,
	}

	_, err := c.fgaClient.Write(ctx).Body(body).Options(options).Execute()
	if err != nil {
		return fmt.Errorf("failed to write relationship: %w", err)
	}

	return nil
}

// Delete removes a relationship tuple
func (c *Client) Delete(ctx context.Context, user, relation, object string) error {
	body := client.ClientWriteRequest{
		Deletes: []client.ClientTupleKeyWithoutCondition{
			{
				User:     user,
				Relation: relation,
				Object:   object,
			},
		},
	}

	options := client.ClientWriteOptions{
		StoreId: &c.storeID,
	}

	_, err := c.fgaClient.Write(ctx).Body(body).Options(options).Execute()
	if err != nil {
		return fmt.Errorf("failed to delete relationship: %w", err)
	}

	return nil
}

// ListObjects returns all objects of a given type that the user has the specified relation to
func (c *Client) ListObjects(ctx context.Context, user, relation, objectType string) ([]string, error) {
	body := client.ClientListObjectsRequest{
		User:     user,
		Relation: relation,
		Type:     objectType,
	}

	options := client.ClientListObjectsOptions{
		StoreId: &c.storeID,
	}

	data, err := c.fgaClient.ListObjects(ctx).Body(body).Options(options).Execute()
	if err != nil {
		return nil, fmt.Errorf("failed to list objects: %w", err)
	}

	return data.GetObjects(), nil
}

// CheckMultiple verifies multiple permissions at once
func (c *Client) CheckMultiple(ctx context.Context, checks []CheckRequest) ([]bool, error) {
	var requests []client.ClientCheckRequest
	for _, check := range checks {
		requests = append(requests, client.ClientCheckRequest{
			User:     check.User,
			Relation: check.Relation,
			Object:   check.Object,
		})
	}

	var results []bool
	for _, request := range requests {
		options := client.ClientCheckOptions{
			StoreId: &c.storeID,
		}

		data, err := c.fgaClient.Check(ctx).Body(request).Options(options).Execute()
		if err != nil {
			log.Printf("Warning: failed to check permission for %s %s %s: %v", 
				request.User, request.Relation, request.Object, err)
			results = append(results, false)
			continue
		}

		results = append(results, data.GetAllowed())
	}

	return results, nil
}

type CheckRequest struct {
	User     string
	Relation string
	Object   string
}

// Helper functions for common operations

func (c *Client) CanViewNotice(ctx context.Context, userID, noticeID string) (bool, error) {
	return c.Check(ctx, fmt.Sprintf("user:%s", userID), "can_view", fmt.Sprintf("notice:%s", noticeID))
}

func (c *Client) CanEditNotice(ctx context.Context, userID, noticeID string) (bool, error) {
	return c.Check(ctx, fmt.Sprintf("user:%s", userID), "can_edit", fmt.Sprintf("notice:%s", noticeID))
}

func (c *Client) CanDeleteNotice(ctx context.Context, userID, noticeID string) (bool, error) {
	return c.Check(ctx, fmt.Sprintf("user:%s", userID), "can_delete", fmt.Sprintf("notice:%s", noticeID))
}

func (c *Client) CanViewProject(ctx context.Context, userID, projectID string) (bool, error) {
	return c.Check(ctx, fmt.Sprintf("user:%s", userID), "can_view", fmt.Sprintf("project:%s", projectID))
}

func (c *Client) CanEditProject(ctx context.Context, userID, projectID string) (bool, error) {
	return c.Check(ctx, fmt.Sprintf("user:%s", userID), "can_edit", fmt.Sprintf("project:%s", projectID))
}

// Grant permissions

func (c *Client) MakeProjectEditor(ctx context.Context, userID, projectID string) error {
	return c.Write(ctx, fmt.Sprintf("user:%s", userID), "editor", fmt.Sprintf("project:%s", projectID))
}

func (c *Client) MakeProjectViewer(ctx context.Context, userID, projectID string) error {
	return c.Write(ctx, fmt.Sprintf("user:%s", userID), "viewer", fmt.Sprintf("project:%s", projectID))
}

func (c *Client) AssignNotice(ctx context.Context, userID, noticeID string) error {
	return c.Write(ctx, fmt.Sprintf("user:%s", userID), "assignee", fmt.Sprintf("notice:%s", noticeID))
}