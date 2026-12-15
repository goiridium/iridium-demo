//go:generate go run github.com/goiridium/iridium/cmd/alias -group=resource -type=Line

package preview

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
	"sync"

	"github.com/goiridium/iridium-demo/database"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	badgeConfig "github.com/goiridium/iridium/core/table/column/columns/config"
)

// Line is one row of an uploaded delivery note, checked against the catalogue.
type Line struct {
	ID        uint
	SKU       string
	ProductID uint
	Product   string
	Quantity  int
	UnitCost  float64
	Stock     int
	Status    string // ready, warning or skipped
	Note      string
}

const (
	Ready   = "ready"
	Warning = "warning"
	Skipped = "skipped"
)

// MaxLines bounds a delivery note so a large file can't stall the worker.
const MaxLines = 500

// Draft is a user's parsed upload, waiting to be received.
type Draft struct {
	FileID     string
	FileName   string
	SupplierID uint
	Lines      []Line
	raw        [][]string
}

// Counts summarises a draft's lines.
func (d *Draft) Counts() (ready, warnings, skipped, units int) {
	for _, l := range d.Lines {
		switch l.Status {
		case Skipped:
			skipped++
			continue
		case Warning:
			warnings++
		default:
			ready++
		}
		units += l.Quantity
	}
	return
}

// The preview lives on the server, keyed by user: the table's own refresh
// requests carry only table state, so the upload field parses the file and the
// table reads the result here. Two tabs of one user share a preview.
var (
	mu     sync.Mutex
	drafts = map[uint]*Draft{}
)

// For returns a copy of the user's draft, or nil.
func For(userID uint) *Draft {
	mu.Lock()
	defer mu.Unlock()
	d := drafts[userID]
	if d == nil {
		return nil
	}
	cp := *d
	cp.Lines = append([]Line(nil), d.Lines...)
	return &cp
}

// Clear drops the user's draft.
func Clear(userID uint) {
	mu.Lock()
	defer mu.Unlock()
	delete(drafts, userID)
}

// Store parses a delivery note and keeps it as the user's draft.
func Store(ctx context.Context, userID uint, fileID, fileName string, data []byte, supplierID uint) (*Draft, error) {
	raw, err := parse(data)
	if err != nil {
		return nil, err
	}
	d := &Draft{FileID: fileID, FileName: fileName, SupplierID: supplierID, raw: raw}
	d.Lines = check(ctx, raw, supplierID)
	mu.Lock()
	drafts[userID] = d
	mu.Unlock()
	return For(userID), nil
}

// ChangeSupplier re-checks the user's draft against another supplier.
func ChangeSupplier(ctx context.Context, userID, supplierID uint) {
	mu.Lock()
	d := drafts[userID]
	mu.Unlock()
	if d == nil {
		return
	}
	lines := check(ctx, d.raw, supplierID)
	mu.Lock()
	if drafts[userID] == d {
		d.SupplierID, d.Lines = supplierID, lines
	}
	mu.Unlock()
}

// parse reads sku, quantity and unit_cost columns in any order.
func parse(data []byte) ([][]string, error) {
	r := csv.NewReader(strings.NewReader(strings.TrimPrefix(string(data), "\ufeff")))
	r.FieldsPerRecord = -1
	r.TrimLeadingSpace = true
	header, err := r.Read()
	if err != nil {
		return nil, errors.New("the file is empty or isn't a CSV")
	}
	index := map[string]int{}
	for i, h := range header {
		index[strings.ToLower(strings.TrimSpace(h))] = i
	}
	cols := []string{"sku", "quantity", "unit_cost"}
	for _, c := range cols {
		if _, ok := index[c]; !ok {
			return nil, fmt.Errorf("the header needs sku, quantity and unit_cost columns (missing %s)", c)
		}
	}
	var rows [][]string
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("line %d: %v", len(rows)+2, err)
		}
		if len(rows) == MaxLines {
			return nil, fmt.Errorf("a delivery note can have at most %d lines", MaxLines)
		}
		row := make([]string, len(cols))
		for i, c := range cols {
			if j := index[c]; j < len(rec) {
				row[i] = strings.TrimSpace(rec[j])
			}
		}
		if strings.Join(row, "") != "" {
			rows = append(rows, row)
		}
	}
	if len(rows) == 0 {
		return nil, errors.New("the file has a header but no lines")
	}
	return rows, nil
}

// check matches each line to a product and flags anything unusual.
func check(ctx context.Context, raw [][]string, supplierID uint) []Line {
	var products []database.Product
	database.DB.WithContext(ctx).
		Find(&products)
	bySKU := make(map[string]database.Product, len(products))
	for _, p := range products {
		bySKU[strings.ToUpper(p.SKU)] = p
	}
	linked := database.SuppliedProductIDs(ctx, supplierID)
	supplier := database.SupplierName(ctx, supplierID)
	seen := map[uint]bool{}
	lines := make([]Line, 0, len(raw))
	for i, row := range raw {
		line := Line{ID: uint(i + 1), SKU: strings.ToUpper(row[0]), Status: Ready}
		quantity, qErr := strconv.Atoi(row[1])
		cost, cErr := strconv.ParseFloat(row[2], 64)
		line.Quantity, line.UnitCost = quantity, math.Round(cost*100)/100
		p, known := bySKU[line.SKU]
		var notes []string
		switch {
		case !known:
			line.Status, notes = Skipped, append(notes, "Unknown SKU")
		case qErr != nil || quantity < 1 || quantity > 10000:
			line.Status, notes = Skipped, append(notes, "Quantity must be 1 to 10,000")
		case cErr != nil || cost < 0 || math.IsNaN(cost) || math.IsInf(cost, 0):
			line.Status, notes = Skipped, append(notes, "Invalid unit cost")
		case seen[p.ID]:
			line.Status, notes = Skipped, append(notes, "Duplicate of an earlier line")
		}
		if known {
			line.ProductID, line.Product, line.Stock = p.ID, p.Name, p.Stock
		}
		if line.Status != Skipped {
			seen[p.ID] = true
			if p.Cost > 0 && math.Abs(cost-p.Cost)/p.Cost > 0.1 {
				line.Status = Warning
				notes = append(notes, fmt.Sprintf("Cost %+.0f%% vs $%.2f", (cost-p.Cost)/p.Cost*100, p.Cost))
			}
			if p.Status == "archived" {
				line.Status = Warning
				notes = append(notes, "Product is archived")
			}
			if supplierID != 0 && !linked[p.ID] {
				notes = append(notes, "New for "+supplier+": will be linked")
			}
		}
		line.Note = strings.Join(notes, " · ")
		lines = append(lines, line)
	}
	return lines
}

// PreviewTable previews the signed-in user's draft. A slice driver serves the parsed
// lines, so the preview has search, sorting and filters without a database table.
func PreviewTable() *LineTable {
	return newTable().
		ID("receiving-preview").
		DriverFn(func(ctx *ctxdriver.TableResolve) (driver.IDriver[Line], error) {
			var lines []Line
			if id, ok := database.UserID(ctx); ok {
				if d := For(id); d != nil {
					lines = d.Lines
				}
			}
			return slicedriver.New(&lines, &sync.RWMutex{}).
				WithFilter("Status", func(l *Line, f driver.Filter) bool {
					return f.Get() == "" || l.Status == f.Get()
				}), nil
		})
}

func newTable() *LineTable {
	return Table().
		PerPage(10, 25, 50).
		EmptyMessage("Upload a delivery note to preview its lines here.").
		Columns(
			TextColumn("ID").
				Label("#"),
			TextColumn("SKU").
				Searchable().
				Sortable(),
			TextColumn("Product").
				Searchable().
				Sortable().
				StateFn(func(v string, ctx *ctxdriver.TableCell[Line]) (string, error) {
					if v == "" {
						return "—", nil
					}
					return v, nil
				}),
			TextColumn("Quantity").
				Label("Qty").
				Sortable(),
			TextColumn("UnitCost").
				Label("Unit cost").
				Sortable().
				StateFn(func(_ string, ctx *ctxdriver.TableCell[Line]) (string, error) {
					return fmt.Sprintf("$%.2f", ctx.Model.UnitCost), nil
				}),
			TextColumn("Stock").
				Label("Stock after").
				StateFn(func(_ string, ctx *ctxdriver.TableCell[Line]) (string, error) {
					if ctx.Model.Status == Skipped {
						return fmt.Sprint(ctx.Model.Stock), nil
					}
					return fmt.Sprintf("%d → %d", ctx.Model.Stock, ctx.Model.Stock+ctx.Model.Quantity), nil
				}),
			BadgeColumn("Status").
				StateFn(func(v string, _ *ctxdriver.TableCell[Line]) (string, error) {
					return map[string]string{Ready: "Ready", Warning: "Check", Skipped: "Skipped"}[v], nil
				}).
				VariantFn(func(ctx *ctxdriver.TableCell[Line]) (badgeConfig.BadgeVariant, error) {
					switch ctx.Model.Status {
					case Skipped:
						return badgeConfig.BadgeDestructive, nil
					case Warning:
						return badgeConfig.BadgeSecondary, nil
					default:
						return badgeConfig.BadgePrimary, nil
					}
				}),
			TextColumn("Note"),
		).
		Filters(
			TabFilter("Status").
				AboveTable().
				Tabs([]Pair{
					{Key: Ready, Value: "Ready"},
					{Key: Warning, Value: "Check"},
					{Key: Skipped, Value: "Skipped"},
				}),
		)
}
