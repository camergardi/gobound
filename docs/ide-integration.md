# IDE Integration Guide

gobound integrates with Go IDEs through the standard `go vet` toolchain and the `golang.org/x/tools/go/analysis` framework.

## Quick Start

After installing gobound:

```bash
go install github.com/gobound/gobound/cmd/gobound@latest
```

You can use it with `go vet`:

```bash
go vet -vettool=$(which gobound) ./...
```

## VS Code with gopls

VS Code with the official Go extension uses `gopls` which can run custom analyzers.

### Configuration

1. Open VS Code settings (`Cmd+,` on macOS, `Ctrl+,` on Windows/Linux)
2. Search for "go.lintTool"
3. Add gobound to your workspace settings `.vscode/settings.json`:

```json
{
    "go.lintTool": "golangci-lint",
    "go.lintFlags": [
        "--enable=gobound"
    ]
}
```

Alternatively, use gobound directly with go vet:

```json
{
    "go.vetOnSave": "workspace",
    "go.vetFlags": [
        "-vettool=/path/to/gobound"
    ]
}
```

### Manual Check

Run gobound from the VS Code terminal:

```bash
gobound ./...
```

## GoLand / JetBrains IDEs

### Using File Watchers

1. Go to **Preferences** > **Tools** > **File Watchers**
2. Click **+** to add a new watcher
3. Configure:
   - Name: `gobound`
   - File type: `Go`
   - Scope: `Project Files`
   - Program: `/path/to/gobound` (find with `which gobound`)
   - Arguments: `$FilePath$`
   - Output paths: (leave empty)
   - Working directory: `$ProjectFileDir$`

### Using External Tools

1. Go to **Preferences** > **Tools** > **External Tools**
2. Click **+** to add a new tool
3. Configure:
   - Name: `gobound check`
   - Program: `gobound`
   - Arguments: `./...`
   - Working directory: `$ProjectFileDir$`

Run via **Tools** > **External Tools** > **gobound check**.

## Neovim with nvim-lspconfig

### Using null-ls / none-ls

Add gobound as a diagnostics source with null-ls or none-ls:

```lua
local null_ls = require("null-ls")

null_ls.setup({
    sources = {
        null_ls.builtins.diagnostics.golangci_lint.with({
            extra_args = { "--enable=gobound" },
        }),
        -- Or use gobound directly:
        {
            name = "gobound",
            method = null_ls.methods.DIAGNOSTICS,
            filetypes = { "go" },
            generator = null_ls.generator({
                command = "gobound",
                args = { "-json", "$FILENAME" },
                to_stdin = false,
                from_stderr = false,
                format = "json",
                check_exit_code = function(code)
                    return code <= 1
                end,
                on_output = function(params)
                    -- Parse JSON output and return diagnostics
                    local diagnostics = {}
                    -- ... parse params.output
                    return diagnostics
                end,
            }),
        },
    },
})
```

### Manual Commands

Add a command to run gobound:

```lua
vim.api.nvim_create_user_command("Gobound", function()
    vim.cmd("!gobound ./...")
end, {})
```

## Emacs with lsp-mode

### Using flycheck

Add gobound as a flycheck checker:

```elisp
(flycheck-define-checker go-gobound
  "A Go constraint checker using gobound."
  :command ("gobound" source)
  :error-patterns
  ((error line-start (file-name) ":" line ":" column ": " (message) line-end))
  :modes go-mode)

(add-to-list 'flycheck-checkers 'go-gobound)
```

### Using compile-mode

Run gobound from Emacs:

```elisp
(defun gobound-check ()
  "Run gobound on the current project."
  (interactive)
  (compile "gobound ./..."))

(define-key go-mode-map (kbd "C-c C-g") 'gobound-check)
```

## CI/CD Integration

### GitHub Actions

```yaml
name: Gobound Check

on: [push, pull_request]

jobs:
  gobound:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: '1.21'

      - name: Install gobound
        run: go install github.com/gobound/gobound/cmd/gobound@latest

      - name: Run gobound
        run: gobound ./...
```

### GitLab CI

```yaml
gobound:
  image: golang:1.21
  script:
    - go install github.com/gobound/gobound/cmd/gobound@latest
    - gobound ./...
```

### Pre-commit Hook

Add to `.git/hooks/pre-commit`:

```bash
#!/bin/bash
gobound ./...
if [ $? -ne 0 ]; then
    echo "gobound found constraint violations"
    exit 1
fi
```

## JSON Output Format

For tooling integration, use `-json` flag:

```bash
gobound -json ./...
```

Output format (per package):

```json
{
  "package/path": {
    "gobound": [
      {
        "posn": "file.go:10:5",
        "message": "constraint violated: x > 0 (argument is -1)"
      }
    ]
  }
}
```

## Troubleshooting

### "gobound: command not found"

Ensure `$GOPATH/bin` is in your PATH:

```bash
export PATH=$PATH:$(go env GOPATH)/bin
```

### "analysis skipped due to errors"

This usually means the Go code has syntax errors. Fix compilation errors first.

### No output but expected violations

Check that:
1. Constraint comments use the correct format: `// requires:`, `// returns:`, `// assumes:`
2. Comments are directly above the function declaration
3. The file is syntactically valid Go code

### Too many "cannot prove" warnings

Add `// assumes:` comments to help the analyzer:

```go
func processConfig(cfg *Config) {
    if cfg == nil {
        return
    }
    // assumes: cfg != nil
    cfg.Validate() // No warning now
}
```
