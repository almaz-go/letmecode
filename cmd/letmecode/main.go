package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/almaz-go/letmecode/internal/generator"
	"github.com/almaz-go/letmecode/internal/parser"
)

func main() {
	var schemaFile string
	var outDir string
	var templateFile string

	// --- Command 1: Generate ---
	var generateCmd = &cobra.Command{
		Use:   "generate",
		Short: "Generates code or text from a YAML schema and a Go template",
		Run: func(cmd *cobra.Command, args []string) {
			schema, err := parser.ParseSchema(schemaFile)
			if err != nil {
				fmt.Printf("❌ Error parsing schema: %v\n", err)
				os.Exit(1)
			}

			fmt.Printf("🚀 Starting generation for entity: %s...\n", schema.Entity)

			err = generator.Generate(schema, templateFile, outDir)
			if err != nil {
				fmt.Printf("❌ Code generation failed: %v\n", err)
				os.Exit(1)
			}
		},
	}

	generateCmd.Flags().StringVarP(&schemaFile, "file", "f", "", "Path to the YAML schema file (required)")
	generateCmd.Flags().StringVarP(&outDir, "out", "o", "./generated", "Output directory")
	generateCmd.Flags().StringVarP(&templateFile, "template", "t", "", "Path to the .tmpl file (required)")
	generateCmd.MarkFlagRequired("file")
	generateCmd.MarkFlagRequired("template")

	// --- Command 2: Init ---
	var initCmd = &cobra.Command{
		Use:   "init",
		Short: "Creates a boilerplate schema.yaml in the current directory",
		Run: func(cmd *cobra.Command, args []string) {
			content := `entity: ExampleEntity
fields:
  - name: ID
    type: string
  - name: CreatedAt
    type: time.Time
`
			err := os.WriteFile("schema.yaml", []byte(content), 0644)
			if err != nil {
				fmt.Printf("❌ Failed to create schema.yaml: %v\n", err)
				os.Exit(1)
			}
			fmt.Println("✅ Successfully created schema.yaml! You can now edit it.")
		},
	}

	// Register all commands
	var rootCmd = &cobra.Command{Use: "letmecode"}
	rootCmd.AddCommand(generateCmd, initCmd)

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
