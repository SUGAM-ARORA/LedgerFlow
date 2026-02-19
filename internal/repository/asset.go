package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/dino-ventures/ledgerflow/internal/domain"
	"github.com/google/uuid"
)

// AssetRepository handles asset data access
type AssetRepository struct {
	db *sql.DB
}

// NewAssetRepository creates a new asset repository
func NewAssetRepository(db *sql.DB) *AssetRepository {
	return &AssetRepository{db: db}
}

// Create saves a new asset to the database
func (r *AssetRepository) Create(ctx context.Context, code, name, description string) (*domain.Asset, error) {
	asset := &domain.Asset{
		ID:          uuid.New().String(),
		Code:        code,
		Name:        name,
		Description: description,
	}

	query := `
	INSERT INTO assets (id, code, name, description, created_at)
	VALUES ($1, $2, $3, $4, CURRENT_TIMESTAMP)
	RETURNING created_at
	`

	err := r.db.QueryRowContext(ctx, query, asset.ID, code, name, description).Scan(&asset.CreatedAt)
	if err != nil {
		return nil, domain.NewCustomError(domain.ErrDatabaseError, "failed to create asset", err)
	}

	return asset, nil
}

// GetByID retrieves an asset by its ID
func (r *AssetRepository) GetByID(ctx context.Context, id string) (*domain.Asset, error) {
	query := `SELECT id, code, name, description, created_at FROM assets WHERE id = $1`

	asset := &domain.Asset{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(&asset.ID, &asset.Code, &asset.Name, &asset.Description, &asset.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, domain.NewCustomError(domain.ErrAssetNotFound, fmt.Sprintf("asset not found: %s", id), nil)
	}
	if err != nil {
		return nil, domain.NewCustomError(domain.ErrDatabaseError, "failed to retrieve asset", err)
	}

	return asset, nil
}

// GetByCode retrieves an asset by its code
func (r *AssetRepository) GetByCode(ctx context.Context, code string) (*domain.Asset, error) {
	query := `SELECT id, code, name, description, created_at FROM assets WHERE code = $1`

	asset := &domain.Asset{}
	err := r.db.QueryRowContext(ctx, query, code).Scan(&asset.ID, &asset.Code, &asset.Name, &asset.Description, &asset.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, domain.NewCustomError(domain.ErrAssetNotFound, fmt.Sprintf("asset not found: %s", code), nil)
	}
	if err != nil {
		return nil, domain.NewCustomError(domain.ErrDatabaseError, "failed to retrieve asset", err)
	}

	return asset, nil
}

// List retrieves all assets
func (r *AssetRepository) List(ctx context.Context) ([]domain.Asset, error) {
	query := `SELECT id, code, name, description, created_at FROM assets ORDER BY created_at DESC`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, domain.NewCustomError(domain.ErrDatabaseError, "failed to list assets", err)
	}
	defer rows.Close()

	var assets []domain.Asset
	for rows.Next() {
		var asset domain.Asset
		if err := rows.Scan(&asset.ID, &asset.Code, &asset.Name, &asset.Description, &asset.CreatedAt); err != nil {
			return nil, domain.NewCustomError(domain.ErrDatabaseError, "failed to scan asset", err)
		}
		assets = append(assets, asset)
	}

	return assets, nil
}
