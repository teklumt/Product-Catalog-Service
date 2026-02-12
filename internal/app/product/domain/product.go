package domain

import (
	"strings"
	"time"
)

type Product struct {
	id          string
	name        string
	description string
	category    string
	basePrice   *Money
	discount    *Discount
	status      ProductStatus
	createdAt   time.Time
	updatedAt   time.Time
	changes     *ChangeTracker
	events      []DomainEvent
}

func NewProduct(id, name, description, category string, basePrice *Money, now time.Time) (*Product, error) {
	if strings.TrimSpace(name) == "" {
		return nil, ErrInvalidProductName
	}
	if strings.TrimSpace(category) == "" {
		return nil, ErrInvalidCategory
	}
	if basePrice.Numerator() <= 0 {
		return nil, ErrInvalidPrice
	}

	p := &Product{
		id:          id,
		name:        name,
		description: description,
		category:    category,
		basePrice:   basePrice,
		status:      ProductStatusInactive,
		createdAt:   now,
		updatedAt:   now,
		changes:     NewChangeTracker(),
		events:      []DomainEvent{},
	}

	p.events = append(p.events, &ProductCreatedEvent{
		ProductID: p.id,
		Name:      p.name,
		Category:  p.category,
		BasePrice: p.basePrice,
		CreatedAt: now,
	})

	return p, nil
}

func LoadProduct(id, name, description, category string, basePrice *Money, discount *Discount, status ProductStatus, createdAt, updatedAt time.Time) *Product {
	return &Product{
		id:          id,
		name:        name,
		description: description,
		category:    category,
		basePrice:   basePrice,
		discount:    discount,
		status:      status,
		createdAt:   createdAt,
		updatedAt:   updatedAt,
		changes:     NewChangeTracker(),
		events:      []DomainEvent{},
	}
}

func (p *Product) ID() string                 { return p.id }
func (p *Product) Name() string               { return p.name }
func (p *Product) Description() string        { return p.description }
func (p *Product) Category() string           { return p.category }
func (p *Product) BasePrice() *Money          { return p.basePrice }
func (p *Product) Discount() *Discount        { return p.discount }
func (p *Product) Status() ProductStatus      { return p.status }
func (p *Product) CreatedAt() time.Time       { return p.createdAt }
func (p *Product) UpdatedAt() time.Time       { return p.updatedAt }
func (p *Product) Changes() *ChangeTracker    { return p.changes }
func (p *Product) DomainEvents() []DomainEvent { return p.events }

func (p *Product) UpdateDetails(name, description, category *string, now time.Time) error {
	fields := make(map[string]interface{})

	if name != nil && *name != p.name {
		if strings.TrimSpace(*name) == "" {
			return ErrInvalidProductName
		}
		p.name = *name
		p.changes.MarkDirty(FieldName)
		fields["name"] = *name
	}

	if description != nil && *description != p.description {
		p.description = *description
		p.changes.MarkDirty(FieldDescription)
		fields["description"] = *description
	}

	if category != nil && *category != p.category {
		if strings.TrimSpace(*category) == "" {
			return ErrInvalidCategory
		}
		p.category = *category
		p.changes.MarkDirty(FieldCategory)
		fields["category"] = *category
	}

	if len(fields) > 0 {
		p.updatedAt = now
		p.events = append(p.events, &ProductUpdatedEvent{
			ProductID: p.id,
			Fields:    fields,
			UpdatedAt: now,
		})
	}

	return nil
}

func (p *Product) Activate(now time.Time) error {
	if p.status == ProductStatusActive {
		return ErrProductAlreadyActive
	}

	p.status = ProductStatusActive
	p.updatedAt = now
	p.changes.MarkDirty(FieldStatus)

	p.events = append(p.events, &ProductActivatedEvent{
		ProductID:   p.id,
		ActivatedAt: now,
	})

	return nil
}

func (p *Product) Deactivate(now time.Time) error {
	if p.status == ProductStatusInactive {
		return ErrProductAlreadyInactive
	}

	p.status = ProductStatusInactive
	p.updatedAt = now
	p.changes.MarkDirty(FieldStatus)

	p.events = append(p.events, &ProductDeactivatedEvent{
		ProductID:     p.id,
		DeactivatedAt: now,
	})

	return nil
}

func (p *Product) ApplyDiscount(discount *Discount, now time.Time) error {
	if p.status != ProductStatusActive {
		return ErrProductNotActive
	}

	if !discount.IsValidAt(now) {
		return ErrInvalidDiscountPeriod
	}

	p.discount = discount
	p.updatedAt = now
	p.changes.MarkDirty(FieldDiscount)

	p.events = append(p.events, &DiscountAppliedEvent{
		ProductID: p.id,
		Discount:  discount,
		AppliedAt: now,
	})

	return nil
}

func (p *Product) RemoveDiscount(now time.Time) error {
	if p.discount == nil {
		return nil
	}

	p.discount = nil
	p.updatedAt = now
	p.changes.MarkDirty(FieldDiscount)

	p.events = append(p.events, &DiscountRemovedEvent{
		ProductID: p.id,
		RemovedAt: now,
	})

	return nil
}
