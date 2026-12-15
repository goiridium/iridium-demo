//go:generate go run github.com/goiridium/iridium/cmd/alias -group=resource -type=ReceiveStock

package receiving

import (
	"bytes"
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium-demo/database"
	"github.com/goiridium/iridium-demo/iridium/applog"
	"github.com/goiridium/iridium-demo/iridium/notify"
	"github.com/goiridium/iridium-demo/iridium/pages/receiving/preview"
	pagePreview "github.com/goiridium/iridium-demo/iridium/preview"
	"github.com/goiridium/iridium-demo/iridium/resources/deliveries"
	"github.com/goiridium/iridium-demo/uploads"
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/core/auth/user"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/network/wrapper"
	"gorm.io/gorm"
)

// ReceiveStock is the receiving form's model. Files holds the upload's ID.
type ReceiveStock struct {
	SupplierID uint
	Files      []string
	Notes      string
}

// uploadPath is the storage directory for delivery notes.
const uploadPath = "deliveries"

// NewReceivePage is an upload form with tables beneath it. Uploading a CSV
// parses it straight away; the preview table shows every line with its checks
// before anything is saved, and the history table updates after receiving.
func NewReceivePage() pages.IPanelPage {
	return PanelFormPage("receive", receiveForm()).
		Title("Receive stock").
		NavLabel("Receive stock").
		Description("Upload a supplier's delivery note. Check the preview, then receive it into stock.").
		NavGroup("Inventory").
		NavIcon(icons.PackagePlus).
		NavOrder(1).
		HeaderComponents(pagePreview.Button("receiving")).
		CustomRoutes(func(mux wrapper.IMux) {
			mux.HandleFunc("GET /sample.csv", sampleCSV)
		}).
		FooterColumns(map[string]int{"xs": 1}).
		FooterWidgets(
			preview.TableWidget("preview", preview.PreviewTable()).
				Label("Preview"),
			deliveries.TableWidget("history", deliveries.RecentDeliveriesTable()).
				Label("Recent deliveries"),
		).
		ContentSize(enum.PageSize12Xl)
}

func receiveForm() *ReceiveStockForm {
	return Form().
		ID("receive-stock").
		SubmitLabel("Receive into stock").
		DisableSuccessNotification().
		// Confirm only when some lines will be left out.
		RequiresConfirmationFn(func(ctx *ctxform.FormSubmit[ReceiveStock]) (bool, error) {
			d := draftFor(ctx)
			if d == nil {
				return false, nil
			}
			_, _, skipped, _ := d.Counts()
			return skipped > 0, nil
		}).
		ConfirmationTitle("Some lines will be skipped").
		ConfirmationMessageFn(func(ctx *ctxform.FormSubmit[ReceiveStock]) (string, error) {
			d := draftFor(ctx)
			if d == nil {
				return "", nil
			}
			ready, warnings, skipped, units := d.Counts()
			return fmt.Sprintf("%d lines can't be received and will be skipped.\nThe other %d lines (%d units) will be added to stock.", skipped, ready+warnings, units), nil
		}).
		SchemaColumns(map[string]int{"xs": 1, "lg": 3}).
		Schema(
			FormCard("delivery").
				Label("Delivery").
				ColumnSpan(map[string]int{"xs": 1, "lg": 2}).
				SchemaColumns(map[string]int{"xs": 1, "md": 2}).
				Schema(
					FormSelect("SupplierID").
						ColumnSpanFixed(1).
						Label("Supplier").
						Required().
						Searchable().
						PrefixIcon(icons.Factory).
						OptionsFn(func(ctx *ctxform.Field[ReceiveStock]) ([]collections.Pair[string, string], error) {
							return database.SupplierPairs(ctx.Request.Context()), nil
						}).
						// A link from a supplier's page preselects it.
						DefaultValueFn(func(ctx *ctxform.Field[ReceiveStock]) (string, error) {
							return ctx.Request.URL.Query().Get("supplier"), nil
						}).
						Live().
						// Changing supplier re-checks an uploaded file against its products.
						AfterStateUpdated(func(state string, ctx *ctxform.Field[ReceiveStock]) (string, error) {
							if userID, ok := database.UserID(ctx); ok {
								preview.ChangeSupplier(ctx.Request.Context(), userID, parseID(state))
								ctx.Trigger("refresh-table", nil)
							}
							return state, nil
						}),
					FormCustom("sample").
						ColumnSpanFixed(1).
						ReadOnly().
						ComponentFn(sampleLink),
					FormFileUpload("Files", uploads.Driver()).
						ColumnSpanFull().
						Label("Delivery note (CSV)").
						Description("Columns: sku, quantity, unit_cost. Up to 500 lines.").
						Path(uploadPath).
						Required().
						Draggable().
						AllowedExtensions([]string{".csv"}).
						MaxSizeBytes(uploads.MaxFileBytes).
						Live().
						// Parse as soon as the upload finishes, then refresh the preview table.
						AfterStateUpdatedAs(func(state []string, ctx *ctxform.Field[ReceiveStock]) ([]string, error) {
							userID, ok := database.UserID(ctx)
							if !ok {
								return state, nil
							}
							if len(state) == 0 {
								preview.Clear(userID)
								ctx.Trigger("refresh-table", nil)
								return state, nil
							}
							data, name, err := uploads.ReadDraft(state[0], uploadPath, ctx.State().Identity().DraftID)
							if err != nil {
								// A file already saved by an earlier submission keeps its preview.
								return state, nil
							}
							supplier, _ := ctx.Get("SupplierID")
							if _, err := preview.Store(ctx.Request.Context(), userID, state[0], name, data, parseID(supplier)); err != nil {
								preview.Clear(userID)
								ctx.Fail(err.Error())
							}
							ctx.Trigger("refresh-table", nil)
							return state, nil
						}),
					FormTextArea("Notes").
						ColumnSpanFull().
						Label("Notes").
						Placeholder("Packaging damage, missing items…"),
				),
			FormCustom("summary").
				ColumnSpan(map[string]int{"xs": 1, "lg": 1}).
				ReadOnly().
				ComponentFn(summary),
		).
		Action(receive).
		AfterAction(func(ctx *ctxform.FormSubmit[ReceiveStock]) error {
			if err := ctx.ClearState("Files"); err != nil {
				return err
			}
			ctx.Trigger("refresh-table", nil)
			return nil
		})
}

func draftFor(ctx interface{ User() (user.IUser, bool) }) *preview.Draft {
	userID, ok := database.UserID(ctx)
	if !ok {
		return nil
	}
	return preview.For(userID)
}

// receive adds every line that passed its checks to stock, links new products
// to the supplier and records the delivery, all in one transaction.
func receive(ctx *ctxform.FormSubmit[ReceiveStock]) error {
	model, err := ctx.FormModel()
	if err != nil {
		return err
	}
	iu, _ := ctx.User()
	userID, _ := database.UserID(ctx)
	d := draftFor(ctx)
	if d == nil || len(model.Files) == 0 || d.FileID != model.Files[0] {
		return ctx.Halt("Upload the delivery note again; its preview has expired.")
	}
	ready, warnings, skipped, units := d.Counts()
	if ready+warnings == 0 {
		return ctx.Halt("None of the lines can be received. Check the preview for the reasons.")
	}
	var supplier database.Supplier
	if err := database.DB.WithContext(ctx.Request.Context()).
		First(&supplier, model.SupplierID).Error; err != nil {
		return ctx.Halt("Choose a supplier.")
	}
	delivery := database.Delivery{
		Reference:  fmt.Sprintf("DLV-%s", time.Now().Format("0102-150405")),
		SupplierID: supplier.ID,
		FileName:   d.FileName,
		ReceivedBy: database.ActorName(ctx),
		Notes:      model.Notes,
		Skipped:    skipped,
	}
	err = database.DB.WithContext(ctx.Request.Context()).
		Transaction(func(tx *gorm.DB) error {
			var link []database.Product
			for _, line := range d.Lines {
				if line.Status == preview.Skipped {
					continue
				}
				var p database.Product
				if err := tx.First(&p, line.ProductID).Error; err != nil {
					return err
				}
				if err := tx.Model(&p).
					Updates(map[string]any{"stock": gorm.Expr("stock + ?", line.Quantity), "cost": line.UnitCost}).Error; err != nil {
					return err
				}
				link = append(link, p)
				delivery.Lines = append(delivery.Lines, database.DeliveryLine{ProductID: p.ID, SKU: p.SKU, Name: p.Name, Quantity: line.Quantity, UnitCost: line.UnitCost})
				delivery.Units += line.Quantity
				delivery.Value += float64(line.Quantity) * line.UnitCost
			}
			delivery.Value = math.Round(delivery.Value*100) / 100
			if err := tx.Model(&supplier).
				Association("Products").
				Append(&link); err != nil {
				return err
			}
			return tx.Create(&delivery).Error
		})
	if err != nil {
		return err
	}
	// The note's contents now live on the delivery, so the upload isn't kept.
	_ = uploads.Driver().
		Delete(ctx.Request.Context(), d.FileID, uploadPath)
	preview.Clear(userID)
	notify.StockChanged(ctx.Request.Context())
	if skipped > 0 {
		applog.Write(applog.StoreFile, "WARN", fmt.Sprintf("Skipped %d lines of %s", skipped, d.FileName), "delivery", delivery.Reference, "supplier", supplier.Name)
	}

	n := notification.New(fmt.Sprintf("Received %d units from %s", units, supplier.Name)).
		Description(fmt.Sprintf("%s · %d lines added to stock, %d skipped.", delivery.Reference, ready+warnings, skipped)).
		Success()
	n.Send(ctx)
	_ = n.Persist(ctx.Request.Context(), iu)
	database.LogActivity(ctx.Request.Context(), delivery.ReceivedBy, "stock", fmt.Sprintf("Received %s from %s: %d units", delivery.Reference, supplier.Name, units), fmt.Sprintf("/admin/deliveries/%d/view", delivery.ID))
	return nil
}

// summary is a live callout beside the form. It re-renders with every live
// update, so it follows the upload and the supplier choice.
func summary(field *ctxform.Field[ReceiveStock]) (templ.Component, error) {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		d := draftFor(field)
		if d == nil {
			_, err := io.WriteString(w, `<div class="demo-callout"><p class="demo-eyebrow">HOW IT WORKS</p><p>Download the sample note, then upload it. Each line is matched to a product by SKU and checked before anything changes.</p><ul><li><b>Ready</b> lines are added to stock.</li><li><b>Check</b> lines are received, but look unusual.</li><li><b>Skipped</b> lines can't be received.</li></ul></div>`)
			return err
		}
		ready, warnings, skipped, units := d.Counts()
		tone := "demo-callout-ok"
		headline := fmt.Sprintf("%d units ready to receive", units)
		if skipped > 0 {
			tone = "demo-callout-warn"
			headline = fmt.Sprintf("%d of %d lines will be skipped", skipped, len(d.Lines))
		}
		if ready+warnings == 0 {
			tone = "demo-callout-bad"
			headline = "Nothing in this file can be received"
		}
		_, err := fmt.Fprintf(w, `<div class="demo-callout %s" role="status"><p class="demo-eyebrow">%s</p><strong>%s</strong><dl><div><dt>Ready</dt><dd>%d</dd></div><div><dt>Check</dt><dd>%d</dd></div><div><dt>Skipped</dt><dd>%d</dd></div></dl><p>%s</p></div>`,
			tone, templ.EscapeString(d.FileName), templ.EscapeString(headline), ready, warnings, skipped, warningText(d))
		return err
	}), nil
}

func warningText(d *preview.Draft) string {
	if d.SupplierID == 0 {
		return "Choose the supplier to check which products are new for them."
	}
	var newLinks int
	for _, l := range d.Lines {
		if l.Status != preview.Skipped && strings.Contains(l.Note, "will be linked") {
			newLinks++
		}
	}
	switch newLinks {
	case 0:
	case 1:
		return "1 product isn't linked to this supplier yet. Receiving links it."
	default:
		return fmt.Sprintf("%d products aren't linked to this supplier yet. Receiving links them.", newLinks)
	}
	return "Every product is already linked to this supplier."
}

// sampleLink offers a delivery note for the chosen supplier, so the link
// changes as the supplier does.
func sampleLink(field *ctxform.Field[ReceiveStock]) (templ.Component, error) {
	return templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
		supplier, _ := field.Get("SupplierID")
		href := "/admin/receive/sample.csv"
		label := "Download a sample note"
		if id := parseID(supplier); id != 0 {
			href += "?supplier=" + strconv.FormatUint(uint64(id), 10)
			label = "Download a sample for " + database.SupplierName(field.Request.Context(), id)
		}
		_, err := fmt.Fprintf(w, `<div class="demo-sample"><span>No delivery note to hand?</span><a href="%s" download>%s</a></div>`, templ.EscapeString(href), templ.EscapeString(label))
		return err
	}), nil
}

// sampleCSV writes a delivery note that exercises every check: ready lines, a
// cost change, a product new to the supplier, an unknown SKU and a bad quantity.
func sampleCSV(w http.ResponseWriter, r *http.Request) {
	supplierID := parseID(r.URL.Query().Get("supplier"))
	var products []database.Product
	query := database.DB.WithContext(r.Context()).
		Where("status = ?", "active").
		Order("stock asc")
	if supplierID != 0 {
		query = query.Where("id IN (SELECT product_id FROM supplier_products WHERE supplier_id = ?)", supplierID)
	}
	query.Limit(4).
		Find(&products)
	var other database.Product
	database.DB.WithContext(r.Context()).
		Where("status = ? AND id NOT IN (SELECT product_id FROM supplier_products WHERE supplier_id = ?)", "active", supplierID).
		Order("id desc").
		First(&other)

	var buf bytes.Buffer
	out := csv.NewWriter(&buf)
	out.Write([]string{"sku", "quantity", "unit_cost"})
	for i, p := range products {
		cost := p.Cost
		if i == 1 {
			cost = math.Round(p.Cost*1.18*100) / 100
		}
		out.Write([]string{p.SKU, strconv.Itoa(10 + 5*i), strconv.FormatFloat(cost, 'f', 2, 64)})
	}
	if other.ID != 0 {
		out.Write([]string{other.SKU, "12", strconv.FormatFloat(other.Cost, 'f', 2, 64)})
	}
	out.Write([]string{"XYZ-999", "5", "9.99"})
	if len(products) > 0 {
		out.Write([]string{products[0].SKU, "0", "1.00"})
	}
	out.Flush()
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="delivery-note.csv"`)
	w.Header().Set("Cache-Control", "no-store")
	w.Write(buf.Bytes())
}

func parseID(value string) uint {
	id, _ := strconv.ParseUint(value, 10, 32)
	return uint(id)
}
