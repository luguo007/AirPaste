#!/usr/bin/env bash
# gate_v1_2_full.sh — AirPaste v1.2 全量门禁脚本

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

echo "======================================"
echo "AirPaste v1.2 Full Gate"
echo "======================================"
echo ""

# 后端门禁
echo "--- Backend Gate ---"
bash "$SCRIPT_DIR/gate_v1_2_backend.sh"
echo ""

# 前端门禁
echo "--- Frontend Gate ---"
bash "$SCRIPT_DIR/gate_v1_2_frontend.sh"
echo ""

# 文档完整性检查
echo "--- Docs Gate ---"
DOC_FILES=(
  "$PROJECT_ROOT/docs/v1.2/baseline_snapshot.md"
  "$PROJECT_ROOT/docs/v1.2/api_schema.md"
  "$PROJECT_ROOT/docs/v1.2/data_model_changes.md"
  "$PROJECT_ROOT/docs/v1.2/regression_matrix.md"
)
for f in "${DOC_FILES[@]}"; do
  if [ -s "$f" ]; then
    echo "  [OK] $(basename $f)"
  else
    echo "  [FAIL] Missing or empty: $f"
    exit 1
  fi
done

echo ""
echo "======================================"
echo "All Gates Passed!"
echo "======================================"
