package mysql

import (
	"context"
	"database/sql"

	"github.com/d4vz/golang-kafka/internal/group"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) CreateGroup(ctx context.Context, group group.Group) error {
	query := `
		INSERT INTO groups (id, inventory_id, seller_id, warehouse_id, process, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.ExecContext(ctx, query, group.ID, group.InventoryID, group.SellerID, group.WarehouseID, group.Process, group.Status, group.CreatedAt, group.UpdatedAt)
	return err
}
