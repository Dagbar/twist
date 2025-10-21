# Windows Installation and Usage Guide

This guide covers installing and running Twist on Windows.

## Prerequisites

### Required Software

1. **Go** (version 1.19 or later)
   - Download from: https://go.dev/dl/
   - During installation, ensure "Add to PATH" is checked
   - Verify installation: `go version`

2. **Git** (optional but recommended)
   - Download from: https://git-scm.com/download/win
   - Includes Git Bash which provides make and other Unix tools

3. **Windows Terminal** (recommended)
   - Install from Microsoft Store or: https://aka.ms/terminal
   - Provides the best TUI experience on Windows

### Optional Software

- **Make** - If using Git for Windows, make is included with Git Bash
- **Visual Studio Code** - For code editing if you want to contribute

## Building Twist on Windows

### Method 1: Using Git Bash (Recommended)

If you have Git for Windows installed:

```bash
# Clone the repository
git clone https://github.com/yourusername/twist.git
cd twist

# Build using make
make build-windows

# Or build directly
go build -o bin/twist.exe .
```

### Method 2: Using PowerShell or Command Prompt

```powershell
# Clone the repository (if you have git)
git clone https://github.com/yourusername/twist.git
cd twist

# Build
go build -o bin\twist.exe .
```

### Method 3: Cross-compile from Linux/macOS

If you're building on a Linux or macOS system for Windows:

```bash
make build-windows
```

This will create `bin/twist.exe` that can be copied to Windows.

## Running Twist on Windows

### Basic Usage

```cmd
# Run without a script
.\bin\twist.exe

# Run with a script
.\bin\twist.exe login.ts
```

### Recommended Terminal Settings

For the best experience with Twist on Windows:

1. **Use Windows Terminal**
   - Modern, feature-rich terminal
   - Excellent Unicode and color support
   - GPU-accelerated rendering

2. **PowerShell Configuration**
   - PowerShell 7+ recommended over Windows PowerShell 5.1
   - Download from: https://github.com/PowerShell/PowerShell/releases

3. **ConEmu as Alternative**
   - Download from: https://conemu.github.io/
   - Configure for 256-color support

## Windows-Specific Differences

### Signal Handling

On Windows, Twist uses a simplified signal handler that supports:
- **Ctrl+C** (SIGINT) - Gracefully terminates the application
- **SIGTERM** - System shutdown/termination signals

Note: Windows does not support Unix signals like SIGSEGV, SIGABRT, etc. These are handled differently by the Windows runtime.

### File Paths

Windows uses backslashes (`\`) for file paths, but Go accepts forward slashes (`/`) in most cases:

```cmd
# Both work
.\bin\twist.exe
./bin/twist.exe
```

### Terminal Compatibility

**Supported:**
- Windows Terminal
- PowerShell (all versions)
- ConEmu
- Git Bash
- WSL (Windows Subsystem for Linux)

**Limited Support:**
- Command Prompt (cmd.exe) - May have rendering issues
- Older terminal emulators

## Troubleshooting

### Issue: "twist.exe is not recognized"

**Solution:** Make sure you're in the correct directory or add the binary to your PATH:

```powershell
# Add to PATH temporarily (current session only)
$env:Path += ";$(Get-Location)\bin"

# Now you can run
twist.exe
```

### Issue: Display issues or garbled output

**Solutions:**
1. Use Windows Terminal instead of cmd.exe
2. Ensure your terminal is set to UTF-8 encoding:
   ```powershell
   [Console]::OutputEncoding = [System.Text.Encoding]::UTF8
   ```
3. Try a different terminal emulator (PowerShell, ConEmu)

### Issue: Colors not displaying correctly

**Solution:** Enable 256-color support in your terminal:
- Windows Terminal: Enabled by default
- PowerShell: Use PowerShell 7+
- ConEmu: Enable in Settings → Features → Colors → TrueMod support

### Issue: Application crashes on Ctrl+C

This should not happen with the Windows-compatible signal handling. If it does:
1. Check you're using the latest build
2. Report the issue with the crash log from `twist_debug.log`

## Building from Source (Advanced)

### Setting up Development Environment

1. Install Go (see Prerequisites)
2. Clone the repository
3. Install dependencies:
   ```bash
   go mod download
   ```

### Running Tests

```bash
# Using make (in Git Bash)
make test

# Using Go directly
go test ./...
```

### Building with Debug Symbols

```bash
# Git Bash
make build-debug

# PowerShell
go build -gcflags="all=-N -l" -o bin/twist-debug.exe .
```

## Performance Notes

- First run may take longer while Go initializes the SQLite database
- Debug logging writes to `twist_debug.log` in the current directory
- Consider using an SSD for better database performance

## Getting Help

- Check the main [README.md](../README.md) for general usage
- Review [FAQ section](../README.md#faq) for common issues
- Report Windows-specific issues with the "windows" label on GitHub

## Known Limitations

1. No support for legacy cmd.exe features
2. Signal handling is simplified compared to Unix (by design)
3. Some terminal emulators may have rendering quirks

## Future Windows Features

Planned improvements for Windows support:
- [ ] Windows installer package
- [ ] Improved cmd.exe compatibility
- [ ] Windows-specific performance optimizations
- [ ] Better integration with Windows Terminal features
