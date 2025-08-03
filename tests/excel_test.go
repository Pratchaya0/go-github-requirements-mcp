package tests

import (
	"testing"

	"github.com/Pratchaya0/go-github-requirements-mcp/internal/excel"
)

func TestExcelProcessor(t *testing.T) {
	processor := excel.NewProcessor(50*1024*1024, "/tmp")

	// Test with sample file
	requirements, err := processor.ProcessFile("../testdata/sample_requirements.xlsx")
	if err != nil {
		t.Fatalf("Failed to process file: %v", err)
	}

	if len(requirements) == 0 {
		t.Fatal("No requirements parsed")
	}

	// Validate first requirement
	req := requirements[0]
	if req.ID == "" || req.Title == "" || req.Description == "" {
		t.Fatal("Missing required fields in parsed requirement")
	}
}
