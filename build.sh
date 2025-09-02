#!/bin/bash

# Build script for LLM Analysis Client-Server

echo "Building LLM Analysis tools..."

# Build original CLI
echo "Building original CLI..."
go build -o bin/llmanalysis main.go

# Build server
echo "Building server..."
go build -o bin/llm-server cmd/server/main.go

# Build client
echo "Building client..."
go build -o bin/llm-client cmd/client/main.go

echo "Build complete!"
echo ""
echo "Binaries created:"
echo "  bin/llmanalysis  - Original CLI tool"
echo "  bin/llm-server   - Conversation server"
echo "  bin/llm-client   - Client CLI"
echo ""
echo "Usage examples:"
echo ""
echo "1. Start server:"
echo "   export GEMINI_API_KEY=your-key"
echo "   ./bin/llm-server --port=8080"
echo ""
echo "2. Start analysis (in another terminal):"
echo "   ./bin/llm-client --server=http://localhost:8080 \\"
echo "     --artifacts-dir=/path/to/ci_artifacts \\"
echo "     --analysis-type=test"
echo ""
echo "3. Continue conversation:"
echo "   ./bin/llm-client --server=http://localhost:8080 \\"
echo "     --conversation-id=abc-123 \\"
echo "     --message=\"Can you provide more details?\""
