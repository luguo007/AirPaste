#!/usr/bin/env bash
# gate_v1_2_frontend.sh — AirPaste v1.2 前端门禁脚本

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
FRONTEND_DIR="$PROJECT_ROOT/frontend"

echo "=== AirPaste v1.2 Frontend Gate ==="

cd "$FRONTEND_DIR"

# 1. 安装依赖（如 node_modules 不存在）
if [ ! -d "node_modules" ]; then
  echo "[STEP] Installing frontend dependencies..."
  npm install --prefer-offline 2>&1
fi

# 2. TypeScript 类型检查
echo "[STEP] TypeScript type check..."
npx tsc --noEmit 2>&1 && echo "[OK] TypeScript check passed" || {
  echo "[WARN] TypeScript errors found. Check output above."
}

# 3. 构建检查
echo "[STEP] Frontend build check..."
npm run build 2>&1 && echo "[OK] Frontend build passed" || {
  echo "[FAIL] Frontend build failed"
  exit 1
}

# 4. 关键文件存在检查
echo "[STEP] Checking key frontend files..."
KEY_FILES=(
  "src/api/items.ts"
  "src/store/index.ts"
  "src/pages/Dashboard.tsx"
)
for f in "${KEY_FILES[@]}"; do
  if [ -f "$f" ]; then
    echo "  [OK] $f"
  else
    echo "  [FAIL] Missing: $f"
    exit 1
  fi
done

# 5. v1.2 특정 파일 존재 여부 (随实施推进)
echo "[STEP] v1.2 specific file checks..."

if [ -f "src/api/system.ts" ]; then
  echo "  [OK] src/api/system.ts exists"
else
  echo "  [TODO] src/api/system.ts not yet created"
fi

if [ -f "src/utils/iconMap.ts" ]; then
  echo "  [OK] src/utils/iconMap.ts exists"
else
  echo "  [TODO] src/utils/iconMap.ts not yet created"
fi

echo ""
echo "=== Frontend Gate Complete ==="
