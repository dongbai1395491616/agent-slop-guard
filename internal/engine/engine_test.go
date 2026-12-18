package engine

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/dongbai1395491616/agent-slop-guard/internal/model"
)

func TestPythonStructuralASTDuplicateCloneAcrossFiles(t *testing.T) {
	dir := t.TempDir()
	fnA := "" +
		"def compute_invoice_totals(records):\n" +
		"    subtotal = 0\n" +
		"    for entry in records:\n" +
		"        if entry.get('active'):\n" +
		"            price = entry.get('price', 0)\n" +
		"            qty = entry.get('qty', 1)\n" +
		"            subtotal += price * qty\n" +
		"    tax = round(subtotal * 0.13, 2)\n" +
		"    return {'subtotal': subtotal, 'tax': tax, 'total': subtotal + tax}\n"

	fnB := "" +
		"def calc_order_summary(rows):\n" +
		"    acc = 0\n" +
		"    for row in rows:\n" +
		"        if row.get('active'):\n" +
		"            p = row.get('price', 0)\n" +
		"            q = row.get('qty', 1)\n" +
		"            acc += p * q\n" +
		"    vat = round(acc * 0.13, 2)\n" +
		"    return {'subtotal': acc, 'tax': vat, 'total': acc + vat}\n"

	if err := os.WriteFile(filepath.Join(dir, "billing.py"), []byte(fnA), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "checkout.py"), []byte(fnB), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg := model.DefaultConfig()
	cfg.MinDupFuncLines = 8
	summary, err := ScanWorkspace(dir, ScanOptions{Config: cfg})
	if err != nil {
		t.Fatalf("ScanWorkspace error: %v", err)
	}

	var clones []model.Finding
	for _, f := range summary.Findings {
		if f.RuleID == "ASG008" {
			clones = append(clones, f)
		}
	}
	if len(clones) != 1 || clones[0].File != "checkout.py" {
		t.Fatalf("expected 1 ASG008 clone in checkout.py, got %+v", clones)
	}
}

func TestGoStructuralASTDuplicateCloneAcrossFiles(t *testing.T) {
	dir := t.TempDir()
	goA := `package demo

type Item struct {
	Active bool
	Price  float64
	Qty    float64
}

func ComputeInvoice(records []Item) float64 {
	subtotal := 0.0
	for _, entry := range records {
		if entry.Active {
			p := entry.Price
			q := entry.Qty
			subtotal += p * q
		}
	}
	tax := subtotal * 0.13
	return subtotal + tax
}
`
	goB := `package demo

func CalcOrderSummary(rows []Item) float64 {
	acc := 0.0
	for _, row := range rows {
		if row.Active {
			unit := row.Price
			cnt := row.Qty
			acc += unit * cnt
		}
	}
	vat := acc * 0.13
	return acc + vat
}
`
	if err := os.WriteFile(filepath.Join(dir, "billing.go"), []byte(goA), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "checkout.go"), []byte(goB), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg := model.DefaultConfig()
	cfg.MinDupFuncLines = 8
	summary, err := ScanWorkspace(dir, ScanOptions{Config: cfg})
	if err != nil {
		t.Fatalf("ScanWorkspace error: %v", err)
	}

	var clones []model.Finding
	for _, f := range summary.Findings {
		if f.RuleID == "ASG008" {
			clones = append(clones, f)
		}
	}
	if len(clones) != 1 || clones[0].File != "checkout.go" {
		t.Fatalf("expected 1 Go ASG008 clone in checkout.go, got %+v", clones)
	}
}
