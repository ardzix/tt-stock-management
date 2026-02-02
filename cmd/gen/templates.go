package gen_cmd

import (
	"fmt"
	"path/filepath"

	"github.com/spf13/cobra"
	"github.com/xuri/excelize/v2"
)

var TemplatesCMD = &cobra.Command{
	Use:   "templates",
	Short: "Generate XLSX import templates (SKU+FacilitySKU, Stock Adjustment)",
	Long:  `Writes template_import_sku_facility_sku.xlsx and template_import_stock_adjustment.xlsx to the project root.`,
	RunE:  runGenerateTemplates,
}

func init() {}

func runGenerateTemplates(cmd *cobra.Command, args []string) error {
	// Default to current directory; caller can run from project root
	outDir := "."
	if len(args) > 0 {
		outDir = args[0]
	}

	if err := writeSKUFacilitySKUTemplate(outDir); err != nil {
		return fmt.Errorf("SKU+FacilitySKU template: %w", err)
	}
	if err := writeStockAdjustmentTemplate(outDir); err != nil {
		return fmt.Errorf("Stock Adjustment template: %w", err)
	}
	fmt.Println("Templates written:")
	fmt.Println("  -", filepath.Join(outDir, "template_import_sku_facility_sku.xlsx"))
	fmt.Println("  -", filepath.Join(outDir, "template_import_stock_adjustment.xlsx"))
	return nil
}

func writeSKUFacilitySKUTemplate(outDir string) error {
	f := excelize.NewFile()
	sheet := "Sheet1"
	headers := []string{"sku_code", "sku_name", "sku_unit", "sku_description", "facility_code", "low_stock_threshold", "high_stock_threshold", "facility_sku_description"}
	for col, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(col+1, 1)
		_ = f.SetCellValue(sheet, cell, h)
	}
	// Sample row
	sample := []string{"SKU-TEST-001", "Product Test 01", "KG", "Description for Product Test 01", "WH-001", "10", "100", "Facility SKU Description"}
	for col, v := range sample {
		cell, _ := excelize.CoordinatesToCellName(col+1, 2)
		_ = f.SetCellValue(sheet, cell, v)
	}
	path := filepath.Join(outDir, "template_import_sku_facility_sku.xlsx")
	return f.SaveAs(path)
}

func writeStockAdjustmentTemplate(outDir string) error {
	f := excelize.NewFile()
	sheet := "Sheet1"
	headers := []string{"facility_code", "sku_code", "qty", "uom", "note", "reference_no"}
	for col, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(col+1, 1)
		_ = f.SetCellValue(sheet, cell, h)
	}
	sample := []string{"WH-001", "SKU-TEST-001", "40", "KG", "Stock adjustment test", "REF-001"}
	for col, v := range sample {
		cell, _ := excelize.CoordinatesToCellName(col+1, 2)
		_ = f.SetCellValue(sheet, cell, v)
	}
	path := filepath.Join(outDir, "template_import_stock_adjustment.xlsx")
	return f.SaveAs(path)
}
