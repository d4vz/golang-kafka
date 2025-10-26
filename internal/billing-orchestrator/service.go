package billingorchestrator

import (
	"context"
	"fmt"

	"github.com/d4vz/golang-kafka/internal/group"
	"github.com/d4vz/golang-kafka/internal/inventory"
	"github.com/google/uuid"
)

const (
	GroupCreatedTopic = "group.created"
)

type (
	Service struct {
		stockManager    StockManager
		groupRepository GroupRepository
		publisher       Publisher
	}

	StockManager interface {
		GetInventory(ctx context.Context, inventoryID string) (*inventory.Inventory, error)
	}

	GroupRepository interface {
		CreateGroup(ctx context.Context, group group.Group) error
	}

	Publisher interface {
		Publish(ctx context.Context, topic string, message any) error
	}

	ProcessSaleRequest struct {
		InventoryID string
	}
)

func NewService(stockManager StockManager, groupRepository GroupRepository, publisher Publisher) *Service {
	return &Service{stockManager: stockManager, groupRepository: groupRepository, publisher: publisher}
}

func (s *Service) ProcessSale(ctx context.Context, sale ProcessSaleRequest) error {
	inventory, err := s.stockManager.GetInventory(ctx, sale.InventoryID)

	if err != nil {
		return fmt.Errorf("get inventory: %w", err)
	}

	billingGroup := group.Group{
		ID:          uuid.New().String(),
		InventoryID: sale.InventoryID,
		SellerID:    inventory.SellerID,
		WarehouseID: inventory.WarehouseID,
		Process:     group.GroupProcessSale,
		Status:      group.GroupStatusPending,
	}

	billingGroup.AddTask(group.GroupTask{
		Status:   group.GroupTaskStatusPending,
		TaskType: group.GroupTaskTypeSIR,
	})

	billingGroup.AddTask(group.GroupTask{
		Status:   group.GroupTaskStatusPending,
		TaskType: group.GroupTaskTypeSale,
	})

	if err = s.groupRepository.CreateGroup(ctx, billingGroup); err != nil {
		return fmt.Errorf("create group: %w", err)
	}

	if err = s.publisher.Publish(ctx, GroupCreatedTopic, billingGroup); err != nil {
		return fmt.Errorf("publish group created: %w", err)
	}

	return nil
}
