# LLM Analysis - OpenShift e2e Test Failure Analysis Tool

An intelligent Go-based CLI tool that uses Large Language Models (Google Gemini) to analyze OpenShift e2e test failures and provide actionable insights for DevOps teams.

## 🚀 Features

- **AI-Powered Analysis**: Uses Google Gemini 2.5 Pro for intelligent failure analysis
- **Multi-Type Analysis**: Supports provisioning, infrastructure, test, cleanup, and upgrade failure analysis
- **Tool Integration**: LLM can access artifacts and metadata through function calling
- **Structured Output**: Consistent JSON/text output with confidence scores and recommendations
- **Concurrent Processing**: Efficient parallel processing of CI artifacts
- **Template System**: Extensible YAML-based prompt templates
- **Client-Server Architecture**: Conversational server with context-aware analysis
- **Conversation Context**: Maintain discussion context across multiple interactions
- **Production Ready**: Comprehensive error handling, logging, and testing

## 🏗️ Architecture

```
┌─────────────┐    ┌──────────────┐    ┌─────────────────┐
│ CLI (main)  │───▶│ Analysis     │───▶│ Data Aggregator │
│             │    │ Engine       │    │                 │
└─────────────┘    └──────────────┘    └─────────────────┘
                           │                      │
                           ▼                      ▼
                   ┌──────────────┐    ┌─────────────────┐
                   │ Prompt Store │    │ CI Artifacts    │
                   │              │    │ (logs, junit)   │
                   └──────────────┘    └─────────────────┘
                           │
                           ▼
                   ┌──────────────┐    ┌─────────────────┐
                   │ LLM Client   │───▶│ Google Gemini   │
                   │ (Gemini)     │    │ API             │
                   └──────────────┘    └─────────────────┘
                           │
                           ▼
                   ┌──────────────┐
                   │ Tools System │
                   │ (Artifacts)  │
                   └──────────────┘
```

## 📦 Components

### Core Components

- **`main.go`**: CLI interface with comprehensive flag parsing
- **`analysisengine/`**: Central orchestrator for the analysis workflow
- **`aggregator/`**: CI artifact collection and test result parsing
- **`llm/`**: LLM client interface and Gemini implementation
- **`prompts/`**: Template-based prompt management system
- **`llm/tools/`**: Function calling tools for LLM interaction

### Analysis Types

| Type | Description | Use Case |
|------|-------------|----------|
| `provisioning` | Cluster creation/setup failures | OCM provisioning issues |
| `infrastructure` | Infrastructure-related problems | Network, storage, compute issues |
| `test` | Test execution failures | Default for most test failures |
| `cleanup` | Teardown/cleanup failures | Resource cleanup issues |
| `upgrade` | Cluster upgrade failures | Version upgrade problems |

## 🛠️ Installation & Usage

### Prerequisites

- Go 1.21+
- Google Gemini API key

### Environment Setup

```bash
export GEMINI_API_KEY="your-gemini-api-key"
```

### Build

```bash
# Build all components
./build.sh

# Or build individually
go build -o bin/llmanalysis main.go          # Original CLI
go build -o bin/llm-server cmd/server/main.go   # Server
go build -o bin/llm-client cmd/client/main.go   # Client
```

### Usage Examples

#### Original CLI Mode (Single Analysis)

```bash
# Analyze provisioning failures
./bin/llmanalysis --analysis-type=provisioning --artifacts-dir=/path/to/ci_artifacts

# Analyze test failures with verbose output
./bin/llmanalysis --analysis-type=test --artifacts-dir=/path/to/ci_artifacts --verbose

# Get JSON output for integration
./bin/llmanalysis --analysis-type=upgrade --artifacts-dir=/path/to/ci_artifacts --output-format=json
```

#### Client-Server Mode (Conversational Analysis)

```bash
# 1. Start the server
./bin/llm-server --port=8080

# 2. Start new analysis conversation (in another terminal)
./bin/llm-client --server=http://localhost:8080 \
                 --artifacts-dir=/path/to/ci_artifacts \
                 --analysis-type=test
# Returns: Conversation ID: abc-123-def

# 3. Continue the conversation with follow-up questions
./bin/llm-client --server=http://localhost:8080 \
                 --conversation-id=abc-123-def \
                 --message="Can you explain the root cause in more detail?"

# 4. Ask specific questions about the failure
./bin/llm-client --server=http://localhost:8080 \
                 --conversation-id=abc-123-def \
                 --message="What specific log files should I examine?"

# 5. Check server health
./bin/llm-client --server=http://localhost:8080 --health
```

### Command Line Options

#### Original CLI Options

| Flag | Description | Default |
|------|-------------|---------|
| `--analysis-type` | Type of analysis (provisioning, infrastructure, test, cleanup, upgrade) | `provisioning` |
| `--artifacts-dir` | Directory containing CI artifacts (required) | `ci_artifacts` |
| `--output-format` | Output format (json, text) | `text` |
| `--api-key` | Gemini API key | `$GEMINI_API_KEY` |
| `--model` | LLM model to use | `gemini-1.5-pro` |
| `--temperature` | Model temperature (0.0-1.0) | `0.2` |
| `--max-tokens` | Maximum output tokens | `8192` |
| `--enable-tools` | Enable tool usage | `true` |
| `--verbose` | Verbose output | `false` |
| `--dry-run` | Don't call LLM, just prepare | `false` |

#### Server Options

| Flag | Description | Default |
|------|-------------|---------|
| `--port` | Port to listen on | `8080` |
| `--api-key` | Gemini API key | `$GEMINI_API_KEY` |
| `--model` | LLM model to use | `gemini-1.5-pro` |

#### Client Options

| Flag | Description | Default |
|------|-------------|---------|
| `--server` | Server URL | `http://localhost:8080` |
| `--conversation-id` | Existing conversation ID | - |
| `--message` | Message to send | - |
| `--artifacts-dir` | CI artifacts directory (new conversations) | - |
| `--analysis-type` | Analysis type (new conversations) | `test` |
| `--temperature` | Model temperature | `0.2` |
| `--max-tokens` | Maximum tokens | `8192` |
| `--health` | Check server health | `false` |
| `--info` | Get conversation info | `false` |

## 📁 Artifacts Directory Structure

The tool expects CI artifacts in the following structure:

```
ci_artifacts/
├── build-log.txt                 # Build/test execution logs
├── install/
│   └── junit_install.xml         # Installation test results
├── upgrade/
│   └── junit_upgrade.xml         # Upgrade test results
├── must-gather/
│   └── gather.log                # Cluster state information
└── cluster-logs/
    └── *.log                     # Various cluster component logs
```

## 🔧 Tools System

The LLM can use the following tools during analysis:

### Available Tools

| Tool | Function | Description |
|------|----------|-------------|
| `read_artifacts` | Access collected data | Read metadata, test results, failed tests, or specific files |
| `get_current_time` | Get timestamp | Returns current time in RFC3339 format |
| `add_numbers` | Basic arithmetic | Demo tool for testing function calling |

### Tool Usage Example

```json
{
  "name": "read_artifacts",
  "parameters": {
    "artifact_type": "failed_tests"
  }
}
```

## 🌐 REST API

The server exposes a REST API for programmatic access:

### Endpoints

#### Start New Conversation
```http
POST /api/v1/conversations
Content-Type: application/json

{
  "artifacts_dir": "/path/to/ci_artifacts",
  "analysis_type": "test",
  "config": {
    "temperature": 0.2,
    "max_tokens": 8192,
    "enable_tools": true
  }
}
```

**Response:**
```json
{
  "conversation_id": "uuid-string",
  "initial_analysis": "Analysis content...",
  "status": "completed"
}
```

#### Send Message
```http
POST /api/v1/conversations/{conversation_id}/messages
Content-Type: application/json

{
  "message": "Can you explain the root cause in more detail?"
}
```

**Response:**
```json
{
  "response": "Detailed explanation...",
  "status": "completed"
}
```

#### Get Conversation Info
```http
GET /api/v1/conversations/{conversation_id}
```

**Response:**
```json
{
  "conversation_id": "uuid-string",
  "created_at": "2024-01-15T10:00:00Z",
  "last_accessed": "2024-01-15T10:05:00Z",
  "message_count": 3,
  "status": "active"
}
```

#### Health Check
```http
GET /api/v1/health
```

**Response:**
```json
{
  "status": "ok",
  "uptime": "2h30m",
  "active_conversations": 5
}
```

## 📝 Prompt Templates

Templates are stored in `prompts/templates/` as YAML files:

```yaml
id: "test-default"
system_prompt: |
  You are an expert test engineer analyzing failed test executions...
user_prompt: |
  Analyze this test failure:
  **Test Information:**
  - Test Suite: {{.TestSuite}}
  - Error Message: {{.ErrorMessage}}
  ...
```

### Template Variables

Templates support Go template syntax with variables like:
- `{{.Provider}}` - Cloud provider
- `{{.ClusterVersion}}` - OpenShift version
- `{{.ErrorMessage}}` - Primary error message
- `{{.Artifacts}}` - Available artifact files

## 📊 Output Format

### JSON Output Structure

```json
{
  "status": "completed",
  "content": "Analysis content...",
  "metadata": {
    "analysis_type": "test",
    "prompt_template": "test-default",
    "artifacts_examined": 15
  }
}
```

### Analysis Response Schema

```json
{
  "root_cause": "Specific description of what failed",
  "confidence_score": 0.85,
  "recommendations": [
    "Specific actionable recommendation 1",
    "Specific actionable recommendation 2"
  ]
}
```

## 🧪 Testing

### Run Tests

```bash
# Unit tests
go test ./...

# Integration tests (requires GEMINI_API_KEY)
GEMINI_API_KEY=your-key go test ./...

# Specific package tests
go test ./aggregator -v
go test ./llm -v
```

### Test Coverage

The project includes comprehensive tests for:
- ✅ Artifact collection and parsing
- ✅ JUnit XML processing
- ✅ LLM client integration
- ✅ Tool function calling
- ✅ Template rendering
- ✅ End-to-end workflows

## 🔍 Development

### Adding New Analysis Types

1. Create a new template in `prompts/templates/`
2. Add the type to the switch statement in `engine.go`
3. Update documentation and tests

### Adding New Tools

1. Implement the `tool` interface in `llm/tools/`
2. Register the tool in `init()` function
3. Add comprehensive tests

### Project Structure

```
llmanalysis/
├── main.go                      # Original CLI entry point
├── go.mod                       # Go module definition
├── build.sh                     # Build script
├── cmd/                         # Command entry points
│   ├── server/
│   │   └── main.go              # Server entry point
│   └── client/
│       └── main.go              # Client entry point
├── api/                         # API types
│   └── types.go                 # Request/response types
├── server/                      # Server implementation
│   ├── server.go                # HTTP server
│   └── conversation.go          # Conversation management
├── client/                      # Client implementation
│   └── client.go                # HTTP client
├── aggregator/                  # Data collection
│   ├── aggregator.go
│   └── aggregator_test.go
├── analysisengine/              # Core orchestration
│   └── engine.go
├── llm/                         # LLM integration
│   ├── interface.go             # LLM client interface
│   ├── config.go                # Configuration types
│   ├── gemini.go                # Gemini implementation
│   ├── gemini_test.go
│   └── tools/                   # Function calling tools
│       ├── tools.go             # Registry and handler
│       ├── read_artifacts.go    # Artifact access tool
│       ├── current_time.go      # Time tool
│       └── add_numbers.go       # Demo tool
├── prompts/                     # Prompt management
│   ├── prompts.go               # Template engine
│   ├── prompts_test.go
│   └── templates/               # YAML templates
│       ├── provisioning-default.yaml
│       ├── infrastructure-default.yaml
│       ├── test-default.yaml
│       ├── cleanup-default.yaml
│       └── upgrade-default.yaml
└── README.md                    # This file
```

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Add tests for new functionality
4. Ensure all tests pass
5. Submit a pull request

## 📄 License

This project is part of the OpenShift Dedicated SRE toolchain.

## 🙋‍♂️ Support

For questions or issues:
- Check existing issues in the repository
- Review the test cases for usage examples
- Consult the OpenShift Dedicated SRE team documentation

---
