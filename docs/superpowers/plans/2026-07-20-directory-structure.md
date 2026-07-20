# Directory Structure Adjustment Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Move `config` / `model` / `service` / `utils` under `internal/`, and add a gitignored `tmp/` for local logs and case files, without changing business behavior.

**Architecture:** Keep `main.go` and `cmd/` at repo root (Cobra CLI entry). Relocate private packages with `git mv`, then rewrite import paths to `exchange-rate-gather/internal/...`. `tmp/` is a local scratch directory preserved in git only via `.gitkeep`.

**Tech Stack:** Go modules (`exchange-rate-gather`), Cobra CLI, git.

## Global Constraints

- Do not change exchange-rate field semantics, DB schema, or gather/query logic.
- Do not move `cmd/` into `internal/`.
- Do not commit `wisselkoersen202607.xml` or any files under `tmp/` except `.gitkeep`.
- Prefer `git mv` so history is preserved.
- Verification gate for each structural task: `go build ./...` must succeed after import updates.

## File map

| Path | Responsibility after change |
|------|-----------------------------|
| `main.go` | Unchanged entry; still imports `exchange-rate-gather/cmd` |
| `cmd/root.go`, `cmd/query.go` | CLI only; imports switch to `internal/config`, `internal/service` |
| `internal/config/` | Config + DB connector (moved from `config/`) |
| `internal/model/` | Domain + SQL strings (moved from `model/`) |
| `internal/service/` | Gather orchestration (moved from `service/`) |
| `internal/service/gather/` | API/web gatherers (moved from `service/gather/`) |
| `internal/utils/` | HTTP/XML/number helpers (moved from `utils/`) |
| `tmp/.gitkeep` | Keeps empty `tmp/` in git |
| `.gitignore` | Ignore `tmp/*`, keep `!tmp/.gitkeep` |

---

### Task 1: Add `tmp/` placeholder and gitignore rule

**Files:**
- Create: `tmp/.gitkeep`
- Modify: `.gitignore`

**Interfaces:**
- Consumes: none
- Produces: tracked empty `tmp/`; local contents ignored

- [ ] **Step 1: Create `tmp/.gitkeep`**

```bash
mkdir -p tmp
touch tmp/.gitkeep
```

- [ ] **Step 2: Update `.gitignore`**

Replace the existing `/tmp/` line with:

```gitignore
# Local scratch (logs, case XML, etc.)
tmp/*
!tmp/.gitkeep
```

Keep all other existing `.gitignore` entries unchanged.

- [ ] **Step 3: Verify ignore behavior**

```bash
echo 'scratch' > tmp/test-ignore.txt
git check-ignore -v tmp/test-ignore.txt tmp/.gitkeep
rm tmp/test-ignore.txt
```

Expected: `tmp/test-ignore.txt` is ignored; `tmp/.gitkeep` is **not** ignored (no output line for `.gitkeep`, or status shows it as untracked/addable).

- [ ] **Step 4: Commit**

```bash
git add tmp/.gitkeep .gitignore
git commit -m "$(cat <<'EOF'
chore: add tmp/ scratch dir with gitkeep

Local logs and case files land under tmp/ without polluting the repo.
EOF
)"
```

---

### Task 2: `git mv` packages into `internal/`

**Files:**
- Move: `config/` → `internal/config/`
- Move: `model/` → `internal/model/`
- Move: `service/` → `internal/service/` (includes `gather/`)
- Move: `utils/` → `internal/utils/`

**Interfaces:**
- Consumes: Task 1 complete (optional ordering; can run independently)
- Produces: packages live under `internal/`; build will fail until Task 3 updates imports

- [ ] **Step 1: Create `internal/` and move packages**

```bash
mkdir -p internal
git mv config internal/config
git mv model internal/model
git mv service internal/service
git mv utils internal/utils
```

- [ ] **Step 2: Confirm tree**

```bash
find internal -type f -name '*.go' | sort
git status
```

Expected: Go files under `internal/config`, `internal/model`, `internal/service`, `internal/service/gather`, `internal/utils`; old top-level dirs gone from the index.

- [ ] **Step 3: Commit the moves only**

```bash
git add -A
git status
git commit -m "$(cat <<'EOF'
refactor: move packages under internal/

Keep cmd and main at root; relocate config/model/service/utils for Go layout.
EOF
)"
```

Note: After this commit, `go build ./...` is expected to **fail** until Task 3. That is intentional; do not “fix” by reverting the moves.

---

### Task 3: Rewrite import paths

**Files:**
- Modify: `cmd/root.go`
- Modify: `cmd/query.go`
- Modify: `internal/service/exchange_rate_service.go`
- Modify: `internal/service/gather/gather_api.go`
- Modify: `internal/service/gather/gather_web.go`

**Interfaces:**
- Consumes: packages at `internal/{config,model,service,utils}`
- Produces: all imports resolve; `main.go` still uses `exchange-rate-gather/cmd`

- [ ] **Step 1: Update `cmd/root.go` imports**

```go
import (
	"exchange-rate-gather/internal/config"
	"exchange-rate-gather/internal/service"
	"fmt"
	"os"
	"time"

	_ "github.com/go-sql-driver/mysql"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)
```

- [ ] **Step 2: Update `cmd/query.go` imports**

```go
import (
	"exchange-rate-gather/internal/service"
	// ... keep existing stdlib / other imports unchanged
)
```

Replace only `"exchange-rate-gather/service"` → `"exchange-rate-gather/internal/service"`.

- [ ] **Step 3: Update `internal/service/exchange_rate_service.go` imports**

```go
import (
	"exchange-rate-gather/internal/config"
	"exchange-rate-gather/internal/model"
	"exchange-rate-gather/internal/service/gather"
	"log"
	"strings"
	"time"
)
```

- [ ] **Step 4: Update gather packages**

In both `internal/service/gather/gather_api.go` and `internal/service/gather/gather_web.go`:

```go
import (
	"exchange-rate-gather/internal/config"
	"exchange-rate-gather/internal/model"
	"exchange-rate-gather/internal/utils"
	// ... keep other imports unchanged
)
```

- [ ] **Step 5: Grep for stale imports**

```bash
rg 'exchange-rate-gather/(config|model|service|utils)("' -g '*.go' || true
rg '"exchange-rate-gather/(config|model|service|utils)' -g '*.go'
```

Expected: no matches that lack the `internal/` segment (aside from comments/docs if any). Every Go import should use `exchange-rate-gather/internal/...`.

- [ ] **Step 6: Build**

```bash
go build ./...
```

Expected: exit 0, no errors.

- [ ] **Step 7: Commit**

```bash
git add cmd/root.go cmd/query.go internal/service/exchange_rate_service.go internal/service/gather/gather_api.go internal/service/gather/gather_web.go
git commit -m "$(cat <<'EOF'
refactor: point imports at internal packages

Restore build after moving config/model/service/utils under internal/.
EOF
)"
```

---

### Task 4: Final verification

**Files:**
- Verify only (no code changes unless build fails)

**Interfaces:**
- Consumes: Tasks 1–3 complete
- Produces: confirmed green build; working tree clean of accidental case commits

- [ ] **Step 1: Full build**

```bash
go build -o /dev/null .
go build ./...
```

Expected: both succeed.

- [ ] **Step 2: Sanity-check paths**

```bash
test -f tmp/.gitkeep
test -d internal/config
test -d internal/model
test -d internal/service/gather
test -d internal/utils
test ! -d config
test ! -d model
test ! -e utils/http_util.go
```

Expected: all `test` commands exit 0.

- [ ] **Step 3: Ensure sample XML is not staged**

```bash
git status
```

Expected: `wisselkoersen202607.xml` may appear as untracked at repo root (or under `tmp/` if moved manually) but must **not** be staged or committed. `tmp/` contents other than `.gitkeep` must not appear as staged files.

- [ ] **Step 4: No extra commit unless fixes were needed**

If Step 1–3 required fixes, commit those fixes with a message like `fix: restore build after internal move`. Otherwise stop; plan complete.

---

## Spec coverage checklist

| Spec requirement | Task |
|------------------|------|
| Move config/model/service/utils → internal/ | Task 2 |
| Keep main.go + cmd at root | Task 2–3 (untouched layout) |
| Update imports to internal/... | Task 3 |
| Add tmp/ + .gitkeep | Task 1 |
| gitignore tmp/* except .gitkeep | Task 1 |
| Do not commit case XML | Task 4 Step 3 |
| No business logic / schema changes | Global Constraints + all tasks |
| Verify with go build | Task 3 Step 6, Task 4 Step 1 |
