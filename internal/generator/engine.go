package generator

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/almaz-go/letmecode/internal/parser"
)

// Generate processes the parsed schema against the provided template and outputs a file.
func Generate(schema *parser.Schema, templatePath string, outDir string) error {
	tmplBytes, err := os.ReadFile(templatePath)
	if err != nil {
		return fmt.Errorf("failed to read template: %w", err)
	}

	tmpl, err := template.New("codegen").Parse(string(tmplBytes))
	if err != nil {
		return fmt.Errorf("failed to parse template: %w", err)
	}

	if err := os.MkdirAll(outDir, 0755); err != nil {
		return err
	}

	// --- DYNAMIC NAMING MAGIC ---
	// Extract the base name (e.g., "repo.go.tmpl" -> "repo.go")
	baseTmplName := filepath.Base(templatePath)
	outExt := strings.TrimSuffix(baseTmplName, ".tmpl")
	
	// Construct the output filename (e.g., "user_repo.go")
	fileName := fmt.Sprintf("%s_%s", strings.ToLower(schema.Entity), outExt)
	outPath := filepath.Join(outDir, fileName)

	outFile, err := os.Create(outPath)
	if err != nil {
		return err
	}
	defer outFile.Close()

	if err := tmpl.Execute(outFile, schema); err != nil {
		return fmt.Errorf("failed to execute template: %w", err)
	}

	fmt.Printf("✅ Successfully generated: %s\n", outPath)
	return nil
}
