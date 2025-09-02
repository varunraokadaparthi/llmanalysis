package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"llmanalysis/analysisengine"
)

// Config holds configuration for the analysis engine CLI
type Config struct {
	// Analysis configuration
	AnalysisType   string // provisioning, infrastructure, test, cleanup, upgrade
	ArtifactsDir   string // Directory containing CI artifacts
	PromptTemplate string // Specific prompt template to use
	OutputFormat   string // json, text, structured

	// LLM configuration
	APIKey      string   // Gemini API key
	Model       string   // LLM model to use
	Temperature *float32 // Model temperature (0.0-1.0)
	MaxTokens   *int     // Maximum output tokens

	// Engine configuration
	EnableTools bool   // Enable tool usage
	LogLevel    string // debug, info, warn, error
	DryRun      bool   // Don't actually call LLM, just prepare
	Verbose     bool   // Verbose output
}

func main() {
	// Parse configuration
	config := parseFlags()

	// Show help if requested
	if len(os.Args) > 1 && (os.Args[1] == "-h" || os.Args[1] == "--help") {
		printUsage()
		os.Exit(0)
	}

	// Validate configuration
	if config.ArtifactsDir == "" {
		fmt.Fprintf(os.Stderr, "Error: artifacts-dir is required\n")
		os.Exit(1)
	}

	ctx := context.Background()

	// Convert to analysisengine.Config
	engineConfig := &analysisengine.Config{
		AnalysisType:   config.AnalysisType,
		ArtifactsDir:   config.ArtifactsDir,
		PromptTemplate: config.PromptTemplate,
		OutputFormat:   config.OutputFormat,
		APIKey:         config.APIKey,
		Model:          config.Model,
		Temperature:    config.Temperature,
		MaxTokens:      config.MaxTokens,
		EnableTools:    config.EnableTools,
		LogLevel:       config.LogLevel,
		DryRun:         config.DryRun,
		Verbose:        config.Verbose,
	}

	// Create and run analysis engine
	engine, err := analysisengine.New(ctx, engineConfig)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to create engine: %v\n", err)
		os.Exit(1)
	}

	result, err := engine.Run(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Analysis failed: %v\n", err)
		os.Exit(1)
	}

	// Output results
	switch config.OutputFormat {
	case "json":
		output, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			fmt.Fprintf(os.Stderr, "Failed to format output: %v\n", err)
			os.Exit(1)
		}
		fmt.Println(string(output))
	default:
		fmt.Print(result.Content)
	}
}

// parseFlags parses command line flags and returns engine configuration
func parseFlags() *Config {
	config := &Config{}

	flag.StringVar(&config.AnalysisType, "analysis-type", "provisioning",
		"Type of analysis (provisioning, infrastructure, test, cleanup, upgrade)")
	flag.StringVar(&config.ArtifactsDir, "artifacts-dir", "ci_artifacts",
		"Directory containing CI artifacts (required)")
	flag.StringVar(&config.PromptTemplate, "prompt-template", "",
		"Specific prompt template to use (optional, auto-selected based on analysis type)")
	flag.StringVar(&config.OutputFormat, "output-format", "text",
		"Output format (json, text)")

	flag.StringVar(&config.APIKey, "api-key", os.Getenv("GEMINI_API_KEY"),
		"Gemini API key (can also be set via GEMINI_API_KEY environment variable)")
	flag.StringVar(&config.Model, "model", "gemini-1.5-pro",
		"LLM model to use")

	var temperature float64 = 0.2
	flag.Float64Var(&temperature, "temperature", 0.2,
		"Model temperature (0.0-1.0)")

	var maxTokens int = 8192
	flag.IntVar(&maxTokens, "max-tokens", 8192,
		"Maximum output tokens")

	flag.BoolVar(&config.EnableTools, "enable-tools", true,
		"Enable tool usage for enhanced analysis")
	flag.StringVar(&config.LogLevel, "log-level", "info",
		"Log level (debug, info, warn, error)")
	flag.BoolVar(&config.DryRun, "dry-run", false,
		"Don't actually call LLM, just prepare the prompt")
	flag.BoolVar(&config.Verbose, "verbose", false,
		"Verbose output")

	flag.Parse()

	// Convert to float32 after flag parsing
	tempFloat32 := float32(temperature)
	config.Temperature = &tempFloat32
	config.MaxTokens = &maxTokens

	return config
}

func printUsage() {
	fmt.Printf(`osde2e-analysis - OpenShift e2e Test Failure Analysis Tool

This tool analyzes OpenShift e2e test failures using Large Language Models (LLMs)
to provide intelligent insights and recommendations.

USAGE:
    %s [flags]

EXAMPLES:
    # Analyze provisioning failures
    %s --analysis-type=provisioning --artifacts-dir=/path/to/artifacts

    # Analyze test failures with verbose output
    %s --analysis-type=test --artifacts-dir=/path/to/artifacts --verbose

    # Analyze upgrade failures with JSON output
    %s --analysis-type=upgrade --artifacts-dir=/path/to/artifacts --output-format=json

FLAGS:
`, os.Args[0], os.Args[0], os.Args[0], os.Args[0])

	flag.PrintDefaults()

	fmt.Printf(`
ANALYSIS TYPES:
    provisioning    - Analyze cluster provisioning/creation failures
    infrastructure  - Analyze infrastructure-related failures
    test           - Analyze test execution failures (default for most cases)
    cleanup        - Analyze cleanup/teardown failures
    upgrade        - Analyze cluster upgrade failures

ARTIFACTS DIRECTORY:
    The artifacts directory should contain CI job artifacts including:
    - Build logs (test_output.log)
    - Test results (junit XML files)
    - Cluster state information
    - Any other relevant logs and configuration files

ENVIRONMENT VARIABLES:
    GEMINI_API_KEY  - Gemini API key (required if not provided via --api-key)

AUTHORS:
    OpenShift Dedicated SRE Team
`)
}
