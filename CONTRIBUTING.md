# Contributing to PrintReactor

Thank you for your interest in contributing!

## How to Contribute

### Reporting Bugs
- Use GitHub Issues
- Include OS version, app version, and steps to reproduce
- Attach logs if possible

### Feature Requests
- Open a GitHub Issue with [Feature Request] tag
- Describe use case and expected behavior

### Pull Requests
1. Fork the repository
2. Create feature branch (`git checkout -b feature/amazing-feature`)
3. Make your changes
4. Test thoroughly
5. Commit with clear messages
6. Push to your fork
7. Open Pull Request

## Development Setup

```bash
# Install dependencies
go mod download
cd frontend && pnpm install

# Run in dev mode
wails dev

# Build
wails build
```

## Code Style
- Go: Follow standard `gofmt` formatting
- Write clear comments for complex logic

## Testing
- Test on your target platform
- Verify printing on multiple printer types
- Check document conversion with various formats

## License
By contributing, you agree that your contributions will be licensed under AGPL v3.
