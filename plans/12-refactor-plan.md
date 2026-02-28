# 12 - Repository Hygiene

## Priority: MEDIUM (repo cleanliness)
## Depends on: Nothing (can be done at any point)
## Estimated effort: Small

This plan covers miscellaneous cleanup items that don't affect functionality but improve repo quality.

---

## Task A: Fix `go.mod` Go version

### Problem

`go.mod` specifies `go 1.25.0` which does not exist. The latest stable Go release should be used.

### Change

**File: `go.mod`**

Change line 3 from:
```
go 1.25.0
```
to:
```
go 1.24.0
```

(Use whatever the latest stable Go version is at time of implementation. As of early 2026, Go 1.24 is the latest.)

---

## Task B: Remove committed binaries and add .gitignore

### Problem

The repo root contains two compiled binaries: `goltclib` and `main`. These should not be committed.

### Changes

1. Remove the binaries:
   ```bash
   rm -f goltclib main
   ```

2. Create `.gitignore`:

   **File: `.gitignore`** (new file)
   ```
   # Compiled binaries
   *.exe
   *.exe~
   *.dll
   *.so
   *.dylib
   /goltclib
   /main

   # Test binaries
   *.test

   # Output of go coverage
   *.out
   *.prof

   # IDE files
   .idea/
   .vscode/
   *.swp
   *.swo
   *~

   # OS files
   .DS_Store
   Thumbs.db
   ```

3. Stage the removal:
   ```bash
   git rm --cached goltclib main 2>/dev/null || true
   ```

---

## Task C: Fix integration test subtest names

### Problem

`internal/decoder/integration_test.go:103`:
```go
t.Run(string(rune(rate)), func(t *testing.T) {
```

`rate` is a `float64` like 24.0 or 29.97. `rune(24)` is a non-printable control character. Test output will show garbled subtest names.

### Change

**File: `internal/decoder/integration_test.go`**

Replace line 103:
```go
t.Run(string(rune(rate)), func(t *testing.T) {
```
with:
```go
t.Run(fmt.Sprintf("%.2ffps", rate), func(t *testing.T) {
```

Add `"fmt"` to the import block if not already present.

---

## Task D: Remove empty `internal/network/` directory

### Problem

`internal/network/` exists but contains no files.

### Change

```bash
rm -rf internal/network/
```

If git tracks the directory via a `.gitkeep` or similar, remove that too.

---

## Task E: Clean up `plan-fixes.md`

### Problem

`plan-fixes.md` documents issues that are now being addressed by this refactor series. Many items are now resolved or superseded.

### Change

Add a note at the top of the file:
```markdown
> **Status**: Most items in this plan have been superseded by the refactor
> plan series in `.opencode/plans/`. See those files for current status.
```

Do not delete the file -- it has useful historical context.

---

## Verification

```bash
go build ./...
go test ./... -v -race
go vet ./...

# Verify binaries are not present
ls -la goltclib main 2>&1 | grep "No such file" && echo "OK: binaries removed"

# Verify subtest names are readable
go test ./internal/decoder/ -run TestIntegration -v 2>&1 | grep "fps"
```
