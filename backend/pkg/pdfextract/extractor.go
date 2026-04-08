// Package pdfextract provides Go-native PDF text extraction.
// It uses pdfcpu for PDF validation and page count, and extracts raw
// content streams for text — which works well for text-based PDFs.
package pdfextract

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	pdfapi "github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

// ExtractionResult holds everything pulled from a PDF
type ExtractionResult struct {
	Text      string
	PageCount int
	Metadata  map[string]string
	Sections  []ExtractedSection
}

// ExtractedSection is a best-effort section detected inside the PDF
type ExtractedSection struct {
	SectionID string
	Title     string
	Content   string
	StartPage int
}

// Extractor is the interface for PDF extraction
type Extractor interface {
	Extract(ctx context.Context, r io.Reader) (*ExtractionResult, error)
	SupportedTypes() []string
}

// sectionRe detects common regulatory section headers in extracted text
var sectionRe = regexp.MustCompile(`(?m)^(\d+\.\d+(?:\.\d+)*)\s+(.{3,80})$`)

// pdfTextStripRe removes PDF content-stream operators leaving printable text tokens
var pdfTextStripRe = regexp.MustCompile(`\(([^)]*)\)\s*Tj|\(([^)]*)\)\s*TJ|\[([^\]]*)\]\s*TJ`)

// PDFCPUExtractor implements Extractor using the pdfcpu library
type PDFCPUExtractor struct{}

// New returns a new PDFCPUExtractor
func New() *PDFCPUExtractor { return &PDFCPUExtractor{} }

func (*PDFCPUExtractor) SupportedTypes() []string { return []string{"application/pdf"} }

// Extract reads a PDF from r and returns extracted text and best-effort sections
func (*PDFCPUExtractor) Extract(_ context.Context, r io.Reader) (*ExtractionResult, error) {
	// Buffer the input so we have a ReadSeeker
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("PDF read failed: %w", err)
	}
	rs := bytes.NewReader(data)

	conf := model.NewDefaultConfiguration()
	conf.ValidationMode = model.ValidationRelaxed

	// Write to a temp file for pdfcpu operations
	tmp, err := os.CreateTemp("", "pdfextract-*.pdf")
	if err != nil {
		return nil, fmt.Errorf("PDF extract: create temp file: %w", err)
	}
	defer os.Remove(tmp.Name())

	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return nil, fmt.Errorf("PDF extract: write temp file: %w", err)
	}
	tmp.Close()

	// Get page count via Validate (which also reads metadata)
	outDir, err := os.MkdirTemp("", "pdfextract-out-*")
	if err != nil {
		return nil, fmt.Errorf("PDF extract: create output dir: %w", err)
	}
	defer os.RemoveAll(outDir)

	// Use ReadSeeker path to get page info
	ctx, err := pdfapi.ReadContext(rs, conf)
	if err != nil {
		// Fall back: return empty result with basic info
		return &ExtractionResult{
			Text:      "",
			PageCount: 0,
			Metadata:  map[string]string{"error": err.Error()},
		}, nil
	}

	pageCount := ctx.PageCount

	// Extract content streams to temp directory
	if err := pdfapi.ExtractContent(bytes.NewReader(data), outDir, "page", nil, conf); err != nil {
		// Not fatal — content extraction is best-effort
		// Return what we have with no text
		return &ExtractionResult{
			PageCount: pageCount,
			Metadata:  map[string]string{},
		}, nil
	}

	// Read extracted content files and strip PDF operators
	var textParts []string
	entries, _ := os.ReadDir(outDir)
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(outDir, e.Name()))
		if err != nil {
			continue
		}
		textParts = append(textParts, extractTextFromContentStream(string(raw)))
	}

	fullText := strings.Join(textParts, "\n")
	sections := detectSections(fullText)

	return &ExtractionResult{
		Text:      fullText,
		PageCount: pageCount,
		Metadata:  map[string]string{},
		Sections:  sections,
	}, nil
}

// extractTextFromContentStream strips PDF content-stream operators and returns
// the human-readable text tokens.
func extractTextFromContentStream(cs string) string {
	matches := pdfTextStripRe.FindAllStringSubmatch(cs, -1)
	var parts []string
	for _, m := range matches {
		for _, sub := range m[1:] {
			if sub != "" {
				parts = append(parts, sub)
			}
		}
	}
	if len(parts) == 0 {
		// Fallback: strip non-printable bytes and hope for the best
		return sanitize(cs)
	}
	return strings.Join(parts, " ")
}

func sanitize(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= 32 && r < 127 {
			b.WriteRune(r)
		} else if r == '\n' || r == '\r' || r == '\t' {
			b.WriteRune(' ')
		}
	}
	return strings.TrimSpace(b.String())
}

// detectSections does a best-effort scan for section headers
func detectSections(text string) []ExtractedSection {
	matches := sectionRe.FindAllStringSubmatchIndex(text, -1)
	if len(matches) == 0 {
		return nil
	}

	var sections []ExtractedSection
	for i, m := range matches {
		id := text[m[2]:m[3]]
		title := strings.TrimSpace(text[m[4]:m[5]])

		var content string
		start := m[1]
		if i+1 < len(matches) {
			content = strings.TrimSpace(text[start:matches[i+1][0]])
		} else {
			end := len(text)
			if end-start > 10000 {
				end = start + 10000
			}
			content = strings.TrimSpace(text[start:end])
		}

		sections = append(sections, ExtractedSection{
			SectionID: id,
			Title:     title,
			Content:   content,
		})
	}
	return sections
}
