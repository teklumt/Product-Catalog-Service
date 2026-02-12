package m_product

import (
	"cloud.google.com/go/spanner"
	"time"
)

const TableName = "products"

type Model struct{}

func New() *Model {
	return &Model{}
}

func (m *Model) InsertMut(data map[string]interface{}) *spanner.Mutation {
	return spanner.Insert(TableName, []string{
		ProductID, Name, Description, Category,
		BasePriceNumerator, BasePriceDenominator,
		DiscountPercent, DiscountStartDate, DiscountEndDate,
		Status, CreatedAt, UpdatedAt,
	}, []interface{}{
		data[ProductID], data[Name], data[Description], data[Category],
		data[BasePriceNumerator], data[BasePriceDenominator],
		data[DiscountPercent], data[DiscountStartDate], data[DiscountEndDate],
		data[Status], data[CreatedAt], data[UpdatedAt],
	})
}

func (m *Model) UpdateMut(id string, updates map[string]interface{}) *spanner.Mutation {
	cols := []string{ProductID}
	vals := []interface{}{id}

	for col, val := range updates {
		cols = append(cols, col)
		vals = append(vals, val)
	}

	return spanner.Update(TableName, cols, vals)
}

type Data struct {
	ProductID              string
	Name                   string
	Description            string
	Category               string
	BasePriceNumerator     int64
	BasePriceDenominator   int64
	DiscountPercent        *string
	DiscountStartDate      *time.Time
	DiscountEndDate        *time.Time
	Status                 string
	CreatedAt              time.Time
	UpdatedAt              time.Time
	ArchivedAt             *time.Time
}
