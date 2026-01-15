# PrintReactor Architecture

## Overview
PrintReactor uses a layered architecture with Go backend and Svelte frontend.

## Components

### Backend (Go)
- **printer/**: Printing engine with multi-method fallback
- **converter/**: Document-to-PDF conversion
- **queue/**: Print job queue management
- **config/**: Application configuration

### Frontend (Svelte)
- **components/**: UI components
- **pages/**: Application pages
- **i18n/**: Internationalization

## Printing Strategy
1. Try Shell Print (best compatibility)
2. Fallback to RAW mode (fastest)
3. Fallback to PowerShell (most reliable)

## Conversion Pipeline
File → Detect Type → Select Converter → Convert to PDF → Print PDF
