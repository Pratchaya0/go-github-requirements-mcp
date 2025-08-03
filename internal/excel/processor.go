// internal/excel/processor.go
package excel

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Pratchaya0/go-github-requirements-mcp/pkg/models"
	"github.com/xuri/excelize/v2"
)

type Processor struct {
	maxFileSize int64
	tempDir     string
}

func NewProcessor(maxFileSize int64, tempDir string) *Processor {
	return &Processor{
		maxFileSize: maxFileSize,
		tempDir:     tempDir,
	}
}

func (p *Processor) ProcessFile(filePath string) ([]models.Requirement, error) {
	// Step 1: Validate file
	if err := p.validateFile(filePath); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	// Step 2: Open Excel file
	f, err := excelize.OpenFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open Excel file: %w", err)
	}
	defer f.Close()

	// Step 3: Parse requirements
	return p.parseRequirements(f)
}

func (p *Processor) validateFile(filePath string) error {
	// Check file size
	info, err := os.Stat(filePath)
	if err != nil {
		return err
	}

	if info.Size() > p.maxFileSize {
		return fmt.Errorf("file size exceeds limit: %d bytes", info.Size())
	}

	// Check extension
	ext := strings.ToLower(filepath.Ext(filePath))
	if ext != ".xlsx" {
		return fmt.Errorf("only XLSX files allowed, got: %s", ext)
	}

	return nil
}

func (p *Processor) parseRequirements(f *excelize.File) ([]models.Requirement, error) {
	sheetName := f.GetSheetList()[0]

	// Get all rows
	rows, err := f.GetRows(sheetName)
	if err != nil || len(rows) < 2 {
		return nil, fmt.Errorf("invalid sheet structure")
	}

	// Detect column mapping from headers
	columnMap := p.detectColumns(rows[0])

	var requirements []models.Requirement

	// Process data rows (skip header)
	for i := 1; i < len(rows); i++ {
		if req := p.parseRow(rows[i], columnMap); req != nil {
			requirements = append(requirements, *req)
		}
	}

	return requirements, nil
}

func (p *Processor) detectColumns(headers []string) map[string]int {
	columnMap := make(map[string]int)

	for i, header := range headers {
		normalized := strings.ToLower(strings.TrimSpace(header))
		switch {
		case strings.Contains(normalized, "id"):
			columnMap["id"] = i
		case strings.Contains(normalized, "title") || strings.Contains(normalized, "name"):
			columnMap["title"] = i
		case strings.Contains(normalized, "description"):
			columnMap["description"] = i
		case strings.Contains(normalized, "priority"):
			columnMap["priority"] = i
		case strings.Contains(normalized, "assignee"):
			columnMap["assignee"] = i
		case strings.Contains(normalized, "points"):
			columnMap["story_points"] = i
		}
	}

	return columnMap
}

func (p *Processor) parseRow(row []string, columnMap map[string]int) *models.Requirement {
	req := &models.Requirement{
		Metadata: make(map[string]string),
	}

	// Extract required fields
	if idx, ok := columnMap["id"]; ok && idx < len(row) {
		req.ID = strings.TrimSpace(row[idx])
	}

	if idx, ok := columnMap["title"]; ok && idx < len(row) {
		req.Title = strings.TrimSpace(row[idx])
	}

	if idx, ok := columnMap["description"]; ok && idx < len(row) {
		req.Description = strings.TrimSpace(row[idx])
	}

	if idx, ok := columnMap["priority"]; ok && idx < len(row) {
		req.Priority = strings.TrimSpace(row[idx])
	}

	// Skip if missing required fields
	if req.ID == "" || req.Title == "" || req.Description == "" {
		return nil
	}

	// Set default priority if not specified
	if req.Priority == "" {
		req.Priority = "Medium"
	}

	return req
}
