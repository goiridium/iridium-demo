package products

import (
	"fmt"
	"strconv"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium-demo/database"
	"github.com/goiridium/iridium-demo/iridium/notify"
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/bootstrap/batch"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/context/ctxtable"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/core/table"
	"github.com/goiridium/iridium/core/table/column/columns"
	badgeConfig "github.com/goiridium/iridium/core/table/column/columns/config"
	"gorm.io/gorm"
)

// Suppliers and products are a many-to-many relationship through the
// supplier_products join table. The supplier page manages it with a table of
// linked products: link more from a modal, unlink from a row. The product page
// shows the other side.

// LinkProducts is the modal form's model: the products to attach.
type LinkProducts struct {
	ProductIDs []uint
}

func init() {
	batch.RegisterUserType[LinkProducts]()
}

// SuppliedProductsTable lists the products linked to the supplier in the route.
func SuppliedProductsTable() *ProductTable {
	return Table().
		DriverFn(func(ctx *ctxdriver.TableResolve) (driver.IDriver[database.Product], error) {
			supplierID := ctx.Param("supplier")
			return gormdriver.NewWithDB[database.Product](database.DB).
				WithGlobalQuery(func(q *gorm.DB) *gorm.DB {
					return q.Where("products.id IN (SELECT product_id FROM supplier_products WHERE supplier_id = ?)", supplierID)
				}), nil
		}).
		PerPage(5, 10, 25).
		EmptyMessage("No products linked yet. Use Link products, or receive a delivery from this supplier.").
		ClickURLFn(func(ctx *ctxdriver.TableRow[database.Product]) (string, error) {
			return fmt.Sprintf("/admin/products/%d/view", ctx.Model.ID), nil
		}).
		Columns(
			TextColumn("SKU").
				Searchable().
				Sortable(),
			TextColumn("Name").
				Searchable().
				Sortable(),
			stockBadge(),
			TextColumn("Cost").
				Label("Unit cost").
				Sortable().
				StateFn(func(_ string, ctx *ctxdriver.TableCell[database.Product]) (string, error) {
					return fmt.Sprintf("$%.2f", ctx.Model.Cost), nil
				}),
		).
		HeaderActions(
			HeaderAction("link-products").
				Label("Link products").
				Icon(icons.Link).
				ModalTitle("Link products").
				ModalDescription("Choose the products this supplier can provide.").
				ModalSubmitLabel("Link").
				ModalForm(linkProductsForm()),
		).
		RowActions(
			RowAction("unlink").
				Label("").
				Tooltip("Unlink: this supplier no longer provides the product. The product stays in the catalogue.").
				Ghost().
				Attributes(templ.Attributes{"aria-label": "Unlink product"}).
				Icon(icons.Unlink).
				RequiresConfirmation().
				ConfirmationTitle("Unlink this product?").
				ConfirmationMessage("The product stays in the catalogue. Only the link to this supplier is removed.").
				Callback(func(ctx *ctxtable.TableRowAction[database.Product]) error {
					supplier, err := routeSupplier(ctx.Param("supplier"))
					if err != nil {
						return err
					}
					if err := database.DB.Model(&supplier).
						Association("Products").
						Delete(ctx.Model); err != nil {
						return err
					}
					ctx.RefreshTable()
					notification.New(fmt.Sprintf("Unlinked %s from %s", ctx.Model.Name, supplier.Name)).
						Success().
						Send(ctx)
					database.LogActivity(ctx.Request.Context(), database.ActorName(ctx), "stock", fmt.Sprintf("Unlinked %s from %s", ctx.Model.Name, supplier.Name), fmt.Sprintf("/admin/suppliers/%d/view", supplier.ID))
					return nil
				}),
		)
}

func linkProductsForm() *form.FormDefinitionResolvable[LinkProducts] {
	return form.New[LinkProducts](nil).
		Schema(
			fields.NewSelect[LinkProducts]("ProductIDs").
				Label("Products").
				Multiple().
				Searchable().
				Required().
				// Only products not yet linked are offered, so the options change with the relationship.
				OptionsFn(func(ctx *ctxform.Field[LinkProducts]) ([]collections.Pair[string, string], error) {
					id, _ := strconv.ParseUint(ctx.Param("supplier"), 10, 32)
					linked := database.SuppliedProductIDs(ctx.Request.Context(), uint(id))
					var products []database.Product
					database.DB.WithContext(ctx.Request.Context()).
						Order("name").
						Find(&products)
					pairs := make([]collections.Pair[string, string], 0, len(products))
					for _, p := range products {
						if !linked[p.ID] {
							pairs = append(pairs, collections.Pair[string, string]{Key: fmt.Sprint(p.ID), Value: p.SKU + " · " + p.Name})
						}
					}
					return pairs, nil
				}),
		).
		Action(func(ctx *ctxform.FormSubmit[LinkProducts]) error {
			model, err := ctx.FormModel()
			if err != nil {
				return err
			}
			supplier, err := routeSupplier(ctx.Param("supplier"))
			if err != nil {
				return err
			}
			var products []database.Product
			if err := database.DB.WithContext(ctx.Request.Context()).
				Find(&products, model.ProductIDs).Error; err != nil {
				return err
			}
			if err := database.DB.Model(&supplier).
				Association("Products").
				Append(&products); err != nil {
				return err
			}
			ctx.Trigger("refresh-table", nil)
			notification.New(fmt.Sprintf("Linked %d products to %s", len(products), supplier.Name)).
				Success().
				Send(ctx)
			database.LogActivity(ctx.Request.Context(), database.ActorName(ctx), "stock", fmt.Sprintf("Linked %d products to %s", len(products), supplier.Name), fmt.Sprintf("/admin/suppliers/%d/view", supplier.ID))
			return nil
		})
}

func routeSupplier(raw string) (database.Supplier, error) {
	var supplier database.Supplier
	id, err := strconv.ParseUint(raw, 10, 32)
	if err != nil {
		return supplier, fmt.Errorf("invalid supplier")
	}
	return supplier, database.DB.First(&supplier, id).Error
}

// ProductSuppliersTable is the other side of the relationship: the suppliers
// of the product in the route. It is a Supplier table built from Iridium's
// generic builders, since this package's aliases are bound to Product.
func ProductSuppliersTable() *table.TableDefinition[database.Supplier] {
	return table.New[database.Supplier](nil).
		DriverFn(func(ctx *ctxdriver.TableResolve) (driver.IDriver[database.Supplier], error) {
			productID := ctx.Param("product")
			return gormdriver.NewWithDB[database.Supplier](database.DB).
				WithGlobalQuery(func(q *gorm.DB) *gorm.DB {
					return q.Where("suppliers.id IN (SELECT supplier_id FROM supplier_products WHERE product_id = ?)", productID)
				}), nil
		}).
		PerPage(5, 10).
		EmptyMessage("No supplier provides this product yet.").
		ClickURLFn(func(ctx *ctxdriver.TableRow[database.Supplier]) (string, error) {
			return fmt.Sprintf("/admin/suppliers/%d/view", ctx.Model.ID), nil
		}).
		Columns(
			columns.NewText[database.Supplier]("Name").
				Label("Supplier"),
			columns.NewText[database.Supplier]("Country"),
			columns.NewBadge[database.Supplier]("LeadTimeDays").
				Label("Lead time").
				StateFn(func(_ string, ctx *ctxdriver.TableCell[database.Supplier]) (string, error) {
					return fmt.Sprintf("%d days", ctx.Model.LeadTimeDays), nil
				}).
				VariantFn(func(ctx *ctxdriver.TableCell[database.Supplier]) (badgeConfig.BadgeVariant, error) {
					if ctx.Model.Preferred {
						return badgeConfig.BadgePrimary, nil
					}
					return badgeConfig.BadgeSecondary, nil
				}),
		)
}

func stockBadge() *columns.BadgeColumnResolvable[database.Product] {
	return BadgeColumn("Stock").
		Label("Stock").
		Sortable().
		VariantFn(func(ctx *ctxdriver.TableCell[database.Product]) (badgeConfig.BadgeVariant, error) {
			if ctx.Model.Stock < database.LowStockThreshold {
				return badgeConfig.BadgeDestructive, nil
			}
			return badgeConfig.BadgeOutline, nil
		}).
		StateFn(func(value string, ctx *ctxdriver.TableCell[database.Product]) (string, error) {
			if ctx.Model.Stock < database.LowStockThreshold {
				return fmt.Sprintf("Low · %d", ctx.Model.Stock), nil
			}
			return fmt.Sprint(ctx.Model.Stock), nil
		})
}

// LowStockTable lists active products below the reorder point, lowest first.
// It is Live, so receiving or restocking updates it everywhere.
func LowStockTable() *ProductTable {
	return Table(gormdriver.NewWithDB[database.Product](database.DB).
		WithGlobalQuery(func(q *gorm.DB) *gorm.DB {
			return q.Where("status = ? AND stock < ?", "active", database.LowStockThreshold).
				Order("stock ASC")
		})).
		ID(notify.StockFEID+"-low").
		Live().
		PerPage(5, 10).
		EmptyMessage("Everything is above its reorder point.").
		ClickURLFn(func(ctx *ctxdriver.TableRow[database.Product]) (string, error) {
			return fmt.Sprintf("/admin/products/%d/view", ctx.Model.ID), nil
		}).
		Columns(
			TextColumn("SKU"),
			TextColumn("Name"),
			stockBadge(),
		)
}
