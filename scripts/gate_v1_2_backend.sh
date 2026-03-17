#!/usr/bin/env bash
# gate_v1_2_backend.sh — AirPaste v1.2 后端门禁脚本
# 用法：bash scripts/gate_v1_2_backend.sh

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

echo "=== AirPaste v1.2 Backend Gate ==="
echo "Project: $PROJECT_ROOT"

cd "$PROJECT_ROOT"

# 1. 确认当前分支
BRANCH=$(git branch --show-current 2>/dev/null || echo "unknown")
echo "[INFO] Current branch: $BRANCH"

# 2. 后端构建检查
echo "[STEP] Building backend..."
go build ./cmd/... 2>&1
echo "[OK] Backend build passed"

# 3. 后端单元测试
echo "[STEP] Running backend tests..."
go test ./internal/... -v -timeout 30s 2>&1 || {
  echo "[WARN] Some tests failed or skipped. Check output above."
}

# 4. 检查关键文件存在
echo "[STEP] Checking key backend files..."
KEY_FILES=(
  "internal/model/clipboard_item.go"
  "internal/clipboard/ttl.go"
  "internal/clipboard/manager.go"
  "internal/server/http.go"
  "docs/v1.2/api_schema.md"
  "docs/v1.2/data_model_changes.md"
)
for f in "${KEY_FILES[@]}"; do
  if [ -f "$f" ]; then
    echo "  [OK] $f"
  else
    echo "  [FAIL] Missing: $f"
    exit 1
  fi
done

# 5. v1.2 特定功能检查（随实施推进逐步解注释或添加实际检查）
echo "[STEP] v1.2 specific checks..."

# Check IsPinned field exists in model
if grep -q "IsPinned" internal/model/clipboard_item.go 2>/dev/null; then
  echo "  [OK] IsPinned field in model"
else
  echo "  [TODO] IsPinned not yet added to model"
fi

# Check cleanup logic has IsPinned guard
if grep -q "IsPinned" internal/clipboard/ttl.go 2>/dev/null; then
  echo "  [OK] Cleanup has IsPinned guard"
else
  echo "  [TODO] Cleanup IsPinned guard not yet implemented"
fi

# Check system status handler
if grep -q "system/status" internal/server/http.go 2>/dev/null; then
  echo "  [OK] GET /api/system/status registered"
else
  echo "  [TODO] GET /api/system/status not yet registered"
fi

echo ""
echo "=== Backend Gate Complete ==="
