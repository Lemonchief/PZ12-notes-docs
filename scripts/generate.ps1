$ErrorActionPreference='Stop'
Push-Location (Split-Path $PSScriptRoot -Parent)
try {
 go run github.com/swaggo/swag/cmd/swag@v1.16.6 init -g cmd/api/main.go -o docs
 if ($LASTEXITCODE -ne 0) { throw 'swag generation failed' }
 go run ./cmd/doccheck
 if ($LASTEXITCODE -ne 0) { throw 'OpenAPI validation failed' }
} finally { Pop-Location }
