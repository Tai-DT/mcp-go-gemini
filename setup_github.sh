#!/bin/bash

# GitHub setup script for MCP Go Gemini Server

set -e

echo "🐙 GitHub Setup Script for MCP Go Gemini Server"
echo "==============================================="

# Check if git is installed
if ! command -v git &> /dev/null; then
    echo "❌ Git is not installed. Please install git and try again."
    exit 1
fi

echo "✅ Git is available"

# Check if gh CLI is installed
if ! command -v gh &> /dev/null; then
    echo "⚠️  GitHub CLI (gh) is not installed."
    echo "📝 You can install it with: brew install gh"
    echo "🔗 Or visit: https://cli.github.com/"
    echo ""
    echo "📋 Manual steps after running this script:"
    echo "1. Create repository on GitHub: https://github.com/new"
    echo "2. git remote add origin https://github.com/USERNAME/mcp-go-gemini.git"
    echo "3. git push -u origin main"
    echo ""
    USE_GH_CLI=false
else
    echo "✅ GitHub CLI is available"
    USE_GH_CLI=true
fi

# Initialize git repository if not already initialized
if [ ! -d ".git" ]; then
    echo "🔧 Initializing Git repository..."
    git init
    git branch -M main
else
    echo "✅ Git repository already exists"
fi

# Add all files
echo "📁 Adding files to Git..."
git add .

# Check if there are changes to commit
if git diff --staged --quiet; then
    echo "⚠️  No changes to commit"
else
    # Commit changes
    echo "💾 Committing changes..."
    git commit -m "Initial commit: MCP Go Gemini Server

- Complete MCP server implementation with 7 AI-powered tools
- Integration with Google Gemini API
- Docker support with multi-stage builds
- Comprehensive documentation and examples
- CI/CD pipeline with GitHub Actions
- Cross-platform binary builds
- Production-ready architecture"
fi

# Create GitHub repository if gh CLI is available
if [ "$USE_GH_CLI" = true ]; then
    echo "🐙 Creating GitHub repository..."
    
    # Check if user is logged in
    if ! gh auth status &> /dev/null; then
        echo "🔐 Please log in to GitHub CLI first:"
        gh auth login
    fi
    
    # Create repository
    REPO_NAME="mcp-go-gemini"
    echo "Creating repository: $REPO_NAME"
    
    gh repo create $REPO_NAME \
        --description "🚀 A powerful MCP (Model Context Protocol) server built with Go, integrating Google Gemini AI for advanced text generation, code analysis, translation, and more." \
        --public \
        --source=. \
        --remote=origin \
        --push
    
    echo "✅ Repository created and pushed to GitHub!"
    echo "🔗 Repository URL: https://github.com/$(gh api user --jq .login)/$REPO_NAME"
    
    # Set up repository settings
    echo "⚙️  Setting up repository..."
    
    # Enable issues
    gh repo edit --enable-issues
    
    # Enable discussions
    gh repo edit --enable-discussions
    
    # Add topics
    gh repo edit --add-topic mcp
    gh repo edit --add-topic golang
    gh repo edit --add-topic gemini
    gh repo edit --add-topic ai
    gh repo edit --add-topic llm
    gh repo edit --add-topic model-context-protocol
    gh repo edit --add-topic text-generation
    gh repo edit --add-topic code-analysis
    
    echo "✅ Repository configured successfully!"
    
else
    echo "📋 Manual GitHub setup required:"
    echo "1. Go to https://github.com/new"
    echo "2. Repository name: mcp-go-gemini"
    echo "3. Description: A powerful MCP server built with Go, integrating Google Gemini AI"
    echo "4. Choose Public"
    echo "5. Don't initialize with README (we already have one)"
    echo "6. Create repository"
    echo "7. Run these commands:"
    echo "   git remote add origin https://github.com/USERNAME/mcp-go-gemini.git"
    echo "   git push -u origin main"
fi

echo ""
echo "🎉 Git setup completed!"
echo ""
echo "📝 Next steps:"
echo "1. ⭐ Star the repository if you find it useful"
echo "2. 🔧 Set up GitHub Secrets for CI/CD:"
echo "   - Go to repository Settings > Secrets and variables > Actions"
echo "   - Add GEMINI_API_KEY secret (for integration tests)"
echo "3. 🚀 Enable GitHub Actions in repository settings"
echo "4. 📖 Update README with your specific use cases"
echo "5. 🏷️  Create your first release tag"
echo ""
echo "🔐 Security reminder:"
echo "- Never commit real API keys to the repository"
echo "- Use GitHub Secrets for sensitive data"
echo "- Review .gitignore to ensure .env is excluded"
