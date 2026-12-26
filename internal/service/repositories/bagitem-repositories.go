package repositories

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/neh333/KaininAPIV2/internal/model"
	"gorm.io/gorm"
)

type BagItemKey struct {
	BagID            int64
	ProductVariantID int64
}

type BagItemReadRepository struct {
	*ReadRepository[model.BagItem]
}

func NewBagItemReadRepository(db *gorm.DB) *BagItemReadRepository {
	return &BagItemReadRepository{ReadRepository: NewReadRepository[model.BagItem](db)}
}

func (r *BagItemReadRepository) GetByBagID(ctx context.Context, bagID int64) ([]model.BagItem, error) {
	items := make([]model.BagItem, 0)
	err := r.db.WithContext(ctx).Where("BagID = ?", bagID).Find(&items).Error
	return items, err
}

// optionJoins adds the option names of the variation aliased as v.
const optionJoins = `LEFT JOIN ProductOptions po ON po.ProductOptionID = v.ProductOptionID
LEFT JOIN OptionValues ov ON ov.OptionValueID = po.OptionValueID
LEFT JOIN OptionTypes ot ON ot.OptionTypeID = ov.OptionTypeID`

func (r *BagItemReadRepository) ListLines(ctx context.Context, bagID int64) ([]model.BagLine, error) {
	lines := make([]model.BagLine, 0)
	err := r.db.WithContext(ctx).Raw(
		`SELECT i.ProductVariantID, i.Quantity, p.ProductID, ISNULL(p.Name, '') AS ProductName,
ISNULL(p.image_uri, '') AS ImageURI, ISNULL(ot.OptionTypeName, '') AS OptionType,
ISNULL(ov.OptionValueName, '') AS OptionValue, v.Price
FROM BagItems i
JOIN ProductVariations v ON v.ProductVariationID = i.ProductVariantID
JOIN Products p ON p.ProductID = v.ProductID
`+optionJoins+`
WHERE i.BagID = ?
ORDER BY p.Name, i.ProductVariantID`,
		bagID,
	).Scan(&lines).Error
	return lines, err
}

func (r *BagItemReadRepository) GetByIDScoped(ctx context.Context, id any, scope QueryScope) (model.BagItem, error) {
	query, key, err := bagItemQueryByKey(ctx, r.db, id, scope)
	if err != nil {
		return model.BagItem{}, err
	}
	var item model.BagItem
	err = query.Where("BagID = ? AND ProductVariantID = ?", key.BagID, key.ProductVariantID).First(&item).Error
	return item, err
}

type BagItemWriteRepository struct {
	*WriteRepository[model.BagItem]
}

func NewBagItemWriteRepository(db *gorm.DB) *BagItemWriteRepository {
	return &BagItemWriteRepository{WriteRepository: NewWriteRepository[model.BagItem](db)}
}

func (r *BagItemWriteRepository) AddQuantity(ctx context.Context, item *model.BagItem) error {
	return r.db.WithContext(ctx).Exec(
		`MERGE [dbo].[BagItems] WITH (HOLDLOCK) AS target
USING (VALUES (?, ?, ?)) AS source ([BagID], [ProductVariantID], [Quantity])
ON target.[BagID] = source.[BagID] AND target.[ProductVariantID] = source.[ProductVariantID]
WHEN MATCHED THEN UPDATE SET target.[Quantity] = target.[Quantity] + source.[Quantity]
WHEN NOT MATCHED THEN INSERT ([BagID], [ProductVariantID], [Quantity])
VALUES (source.[BagID], source.[ProductVariantID], source.[Quantity]);`,
		item.BagID, item.ProductVariantID, item.Quantity,
	).Error
}

func (r *BagItemWriteRepository) DeleteItem(
	ctx context.Context,
	bagID int64,
	productVariantID int64,
) error {
	return r.db.WithContext(ctx).
		Where("BagID = ? AND ProductVariantID = ?", bagID, productVariantID).
		Delete(&model.BagItem{}).
		Error
}

func (r *BagItemWriteRepository) RemoveQuantity(
	ctx context.Context,
	bagID int64,
	productVariantID int64,
	amount int64,
) (bool, error) {
	found := false
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var currentQuantity int64
		err := tx.Raw(
			`SELECT [Quantity] FROM [dbo].[BagItems] WITH (UPDLOCK, ROWLOCK)
WHERE [BagID] = ? AND [ProductVariantID] = ?`,
			bagID, productVariantID,
		).Row().Scan(&currentQuantity)
		if err == sql.ErrNoRows {
			return nil
		}
		if err != nil {
			return fmt.Errorf("read bag item quantity: %w", err)
		}
		found = true
		if currentQuantity <= amount {
			return tx.Exec(
				"DELETE FROM [dbo].[BagItems] WHERE [BagID] = ? AND [ProductVariantID] = ?",
				bagID, productVariantID,
			).Error
		}
		return tx.Exec(
			"UPDATE [dbo].[BagItems] SET [Quantity] = [Quantity] - ? WHERE [BagID] = ? AND [ProductVariantID] = ?",
			amount, bagID, productVariantID,
		).Error
	})
	if err != nil {
		return false, fmt.Errorf("remove quantity from bag item: %w", err)
	}
	return found, nil
}

func (r *BagItemWriteRepository) UpdateFieldsScoped(
	ctx context.Context,
	id any,
	fields map[string]any,
	scope QueryScope,
) (int, error) {
	query, key, err := bagItemQueryByKey(ctx, r.db, id, scope)
	if err != nil {
		return 0, err
	}
	result := query.
		Where("BagID = ? AND ProductVariantID = ?", key.BagID, key.ProductVariantID).
		Updates(fields)
	return int(result.RowsAffected), result.Error
}

func (r *BagItemWriteRepository) DeleteScoped(ctx context.Context, id any, scope QueryScope) (int, error) {
	query, key, err := bagItemQueryByKey(ctx, r.db, id, scope)
	if err != nil {
		return 0, err
	}
	result := query.
		Where("BagID = ? AND ProductVariantID = ?", key.BagID, key.ProductVariantID).
		Delete(&model.BagItem{})
	return int(result.RowsAffected), result.Error
}

func bagItemQueryByKey(
	ctx context.Context,
	db *gorm.DB,
	id any,
	scope QueryScope,
) (*gorm.DB, BagItemKey, error) {
	key, ok := id.(BagItemKey)
	if !ok {
		return nil, BagItemKey{}, fmt.Errorf("invalid bag item key type %T", id)
	}
	query := db.WithContext(ctx).Model(&model.BagItem{})
	if scope != nil {
		query = scope(query)
	}
	return query, key, nil
}
