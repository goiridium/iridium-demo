package database

import (
	"context"
	"fmt"
	"strings"

	"github.com/goiridium/iridium/core/collections"
)

// CategoryPairs lists every category as selectable options, prefixing nested
// categories with their parent so the dropdown reads naturally.
func CategoryPairs(ctx context.Context) []collections.Pair[string, string] {
	var categories []Category
	if err := DB.WithContext(ctx).
		Order("name asc").
		Find(&categories).Error; err != nil {
		return nil
	}
	byID := make(map[uint]Category, len(categories))
	for _, c := range categories {
		byID[c.ID] = c
	}
	pairs := make([]collections.Pair[string, string], 0, len(categories))
	for _, c := range categories {
		label := c.Name
		if c.ParentID != nil {
			if parent, ok := byID[*c.ParentID]; ok {
				label = parent.Name + " / " + c.Name
			}
		}
		pairs = append(pairs, collections.Pair[string, string]{Key: fmt.Sprint(c.ID), Value: label})
	}
	return pairs
}

// CustomerPairs lists every customer as selectable options.
func CustomerPairs(ctx context.Context) []collections.Pair[string, string] {
	var customers []Customer
	if err := DB.WithContext(ctx).
		Order("name asc").
		Find(&customers).Error; err != nil {
		return nil
	}
	pairs := make([]collections.Pair[string, string], 0, len(customers))
	for _, c := range customers {
		pairs = append(pairs, collections.Pair[string, string]{Key: fmt.Sprint(c.ID), Value: c.Name})
	}
	return pairs
}

// ProductPairs includes archived products so existing orders remain readable.
func ProductPairs(ctx context.Context) []collections.Pair[string, string] {
	var products []Product
	if err := DB.WithContext(ctx).
		Order("name asc").
		Find(&products).Error; err != nil {
		return nil
	}
	pairs := make([]collections.Pair[string, string], 0, len(products))
	for _, p := range products {
		pairs = append(pairs, collections.Pair[string, string]{Key: fmt.Sprint(p.ID), Value: p.Name})
	}
	return pairs
}

// CategoryName resolves a category's display name, or an empty string.
func CategoryName(ctx context.Context, id uint) string {
	if id == 0 {
		return ""
	}
	var c Category
	if err := DB.WithContext(ctx).
		First(&c, id).Error; err != nil {
		return ""
	}
	return c.Name
}

// CustomerName resolves a customer's display name, or an empty string.
func CustomerName(ctx context.Context, id uint) string {
	if id == 0 {
		return ""
	}
	var c Customer
	if err := DB.WithContext(ctx).
		First(&c, id).Error; err != nil {
		return ""
	}
	return c.Name
}

// Slugify produces a URL-safe slug for a category name.
func Slugify(name string) string {
	lower := strings.ToLower(strings.TrimSpace(name))
	var b strings.Builder
	lastDash := false
	for _, r := range lower {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			lastDash = false
			continue
		}
		if !lastDash {
			b.WriteByte('-')
			lastDash = true
		}
	}
	return strings.Trim(b.String(), "-")
}

// SupplierPairs lists every supplier as selectable options.
func SupplierPairs(ctx context.Context) []collections.Pair[string, string] {
	var suppliers []Supplier
	if err := DB.WithContext(ctx).
		Order("name asc").
		Find(&suppliers).Error; err != nil {
		return nil
	}
	pairs := make([]collections.Pair[string, string], 0, len(suppliers))
	for _, s := range suppliers {
		pairs = append(pairs, collections.Pair[string, string]{Key: fmt.Sprint(s.ID), Value: s.Name})
	}
	return pairs
}

// SupplierName resolves a supplier's display name, or an empty string.
func SupplierName(ctx context.Context, id uint) string {
	if id == 0 {
		return ""
	}
	var s Supplier
	if err := DB.WithContext(ctx).
		First(&s, id).Error; err != nil {
		return ""
	}
	return s.Name
}

// SuppliedProductIDs lists the products linked to a supplier.
func SuppliedProductIDs(ctx context.Context, supplierID uint) map[uint]bool {
	var ids []uint
	DB.WithContext(ctx).
		Table("supplier_products").
		Where("supplier_id = ?", supplierID).
		Pluck("product_id", &ids)
	linked := make(map[uint]bool, len(ids))
	for _, id := range ids {
		linked[id] = true
	}
	return linked
}
