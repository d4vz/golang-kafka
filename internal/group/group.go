package group

import (
	"time"

	"github.com/google/uuid"
)

type Group struct {
	ID          string
	InventoryID string
	SellerID    string
	WarehouseID string
	Process     GroupProcess
	Status      GroupStatus

	Tasks     []GroupTask
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (g *Group) AddTask(task GroupTask) string {
	newTask := GroupTask{
		ID:        uuid.New().String(),
		GroupID:   g.ID,
		InvoiceID: task.InvoiceID,
		Status:    task.Status,
		Error:     task.Error,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	g.Tasks = append(g.Tasks, newTask)
	return newTask.ID
}

type GroupProcess string

const (
	GroupProcessSale     GroupProcess = "sale"
	GroupProcessTransfer GroupProcess = "transfer"
)

type GroupStatus string

const (
	GroupStatusPending   GroupStatus = "pending"
	GroupStatusCompleted GroupStatus = "completed"
	GroupStatusFailed    GroupStatus = "failed"
)

type GroupTask struct {
	ID        string
	GroupID   string
	InvoiceID string
	Status    GroupTaskStatus
	TaskType  GroupTaskType
	Error     string

	CreatedAt time.Time
	UpdatedAt time.Time
}

type GroupTaskStatus string

const (
	GroupTaskStatusPending   GroupTaskStatus = "pending"
	GroupTaskStatusCompleted GroupTaskStatus = "completed"
	GroupTaskStatusFailed    GroupTaskStatus = "failed"
)

type GroupTaskType string

const (
	GroupTaskTypeSIR  GroupTaskType = "SYMBOLIC_INBOUND_RETURN"
	GroupTaskTypeSale GroupTaskType = "SALE"
)
