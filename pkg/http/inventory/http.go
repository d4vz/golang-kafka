package inventory

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/d4vz/golang-kafka/internal/inventory"
)

type InventoryHTTPClient struct {
	client http.Client
	url    string
}

func NewInventoryHTTPClient(url string) *InventoryHTTPClient {
	return &InventoryHTTPClient{
		client: http.Client{},
		url:    url,
	}
}

func (c *InventoryHTTPClient) GetInventory(ctx context.Context, inventoryID string) (*inventory.Inventory, error) {
	url := fmt.Sprintf("%s/inventories/%s", c.url, inventoryID)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to get inventory: %s", resp.Status)
	}

	var inventory inventory.Inventory
	if err := json.NewDecoder(resp.Body).Decode(&inventory); err != nil {
		return nil, err
	}
	return &inventory, nil
}
