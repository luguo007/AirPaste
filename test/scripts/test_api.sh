#!/bin/bash
# AirPaste Backend Comprehensive Test Script
# 用法: ./test_api.sh
# 注意: 需要先启动服务

set -e

# ==================== 配置 ====================
BASE_URL="http://localhost:8080"
TEST_DIR="$(cd "$(dirname "$0")/.." && pwd)"
DATA_DIR="$TEST_DIR/data"
CACHE_DIR="$TEST_DIR/cache"
REPORTS_DIR="$TEST_DIR/reports"
LOGS_DIR="$TEST_DIR/logs"

# 颜色输出
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

# 统计
TOTAL=0
PASSED=0
FAILED=0
REPORT_FILE="$REPORTS_DIR/test_report_$(date +%Y%m%d_%H%M%S).md"

# ==================== 辅助函数 ====================
log_info()  { echo -e "${GREEN}[INFO]${NC} $1"; }
log_warn()  { echo -e "${YELLOW}[WARN]${NC} $1"; }
log_error() { echo -e "${RED}[FAIL]${NC} $1"; }
log_pass()  { echo -e "${GREEN}[PASS]${NC} $1"; }

init_report() {
    mkdir -p "$REPORTS_DIR"
    cat > "$REPORT_FILE" << EOF
# AirPaste 后端测试报告

**测试时间**: $(date '+%Y-%m-%d %H:%M:%S')
**测试环境**: $(uname -a)

## 测试结果汇总

| 用例ID | 描述 | 状态 | 响应码 | 备注 |
|--------|------|------|--------|------|
EOF
}

report_result() {
    local id=$1 desc=$2 status=$3 code=$4 note=$5
    echo "| $id | $desc | $status | $code | $note |" >> "$REPORT_FILE"
}

finalize_report() {
    cat >> "$REPORT_FILE" << EOF

## 统计

- **总计**: $TOTAL
- **通过**: $PASSED
- **失败**: $FAILED
- **通过率**: $(echo "scale=2; $PASSED * 100 / $TOTAL" | bc)%

## 发现的问题

EOF
    if [ ${#ISSUES[@]} -gt 0 ]; then
        for issue in "${ISSUES[@]}"; do
            echo "- $issue" >> "$REPORT_FILE"
        done
    else
        echo "无" >> "$REPORT_FILE"
    fi
    
    log_info "测试报告已生成: $REPORT_FILE"
}

# 测试用例执行器
test_case() {
    local id=$1
    local desc=$2
    local method=$3
    local url=$4
    local data=$5
    local expect_code=$6
    local expect_body=$7
    
    TOTAL=$((TOTAL + 1))
    
    local response
    local http_code
    local body
    
    if [ "$method" = "GET" ]; then
        response=$(curl -s -w "\n%{http_code}" "$BASE_URL$url" 2>&1)
    elif [ "$method" = "POST" ]; then
        response=$(curl -s -w "\n%{http_code}" -X POST -H "Content-Type: application/json" -d "$data" "$BASE_URL$url" 2>&1)
    elif [ "$method" = "DELETE" ]; then
        response=$(curl -s -w "\n%{http_code}" -X DELETE "$BASE_URL$url" 2>&1)
    fi
    
    http_code=$(echo "$response" | tail -n1)
    body=$(echo "$response" | sed '$d')
    
    local status="PASS"
    local note=""
    
    if [ "$http_code" != "$expect_code" ]; then
        status="FAIL"
        note="期望 $expect_code, 实际 $http_code"
        FAILED=$((FAILED + 1))
        log_error "$id: $desc - $note"
        ISSUES+=("$id: $note")
    elif [ -n "$expect_body" ] && ! echo "$body" | grep -q "$expect_body"; then
        status="FAIL"
        note="响应体不匹配"
        FAILED=$((FAILED + 1))
        log_error "$id: $desc - $note"
        ISSUES+=("$id: 响应体不包含 '$expect_body'")
    else
        PASSED=$((PASSED + 1))
        log_pass "$id: $desc"
    fi
    
    report_result "$id" "$desc" "$status" "$http_code" "$note"
    
    # 返回响应体供后续使用
    echo "$body"
}

# 检查服务是否运行
check_server() {
    log_info "检查服务状态..."
    if ! curl -s "$BASE_URL/" > /dev/null 2>&1; then
        log_error "服务未运行，请先启动服务"
        exit 1
    fi
    log_pass "服务运行正常"
}

# ==================== 测试用例 ====================
declare -a ISSUES=()

# 1. 基础健康检查
test_health() {
    log_info "========== 1. 基础健康检查 =========="
    test_case "HC-01" "GET /" "GET" "/" "" "200" "AirPaste Server"
}

# 2. 文本条目 API 测试
test_text_api() {
    log_info "========== 2. 文本条目 API 测试 =========="
    
    # TXT-01: 创建文本条目
    local result=$(test_case "TXT-01" "创建文本条目" "POST" "/api/items" '{"content":"Hello AirPaste"}' "201" "id")
    ITEM_ID=$(echo "$result" | grep -o '"id":"[^"]*"' | head -1 | cut -d'"' -f4)
    log_info "创建的条目 ID: $ITEM_ID"
    
    # TXT-02: 空内容
    test_case "TXT-02" "创建空内容" "POST" "/api/items" '{"content":""}' "400" "content is required"
    
    # TXT-03: 自定义 TTL
    test_case "TXT-03" "自定义 TTL" "POST" "/api/items" '{"content":"Test TTL","ttl":"1h"}' "201" "expires_at"
    
    # TXT-04: 无效 TTL
    test_case "TXT-04" "无效 TTL 格式" "POST" "/api/items" '{"content":"Test","ttl":"invalid"}' "400" "invalid TTL"
    
    # TXT-05: 获取列表
    test_case "TXT-05" "获取条目列表" "GET" "/api/items" "" "200" ""
    
    # TXT-06: 删除条目
    if [ -n "$ITEM_ID" ]; then
        test_case "TXT-06" "删除条目" "DELETE" "/api/items/$ITEM_ID" "" "204" ""
    fi
    
    # TXT-07: 删除不存在
    test_case "TXT-07" "删除不存在条目" "DELETE" "/api/items/nonexistent_id" "" "404" ""
}

# 3. 文件上传测试
test_upload() {
    log_info "========== 3. 文件上传测试 =========="
    
    # 获取测试文件大小
    local file_size=$(stat -c%s "$DATA_DIR/medium.bin")
    
    # UP-01: 初始化上传
    local init_result=$(curl -s -X POST -H "Content-Type: application/json" \
        -d "{\"filename\":\"medium.bin\",\"size\":$file_size,\"mime_type\":\"application/octet-stream\"}" \
        "$BASE_URL/api/upload/init")
    
    local http_code=$(curl -s -o /dev/null -w "%{http_code}" -X POST -H "Content-Type: application/json" \
        -d "{\"filename\":\"medium.bin\",\"size\":$file_size,\"mime_type\":\"application/octet-stream\"}" \
        "$BASE_URL/api/upload/init")
    
    TOTAL=$((TOTAL + 1))
    if [ "$http_code" = "201" ]; then
        PASSED=$((PASSED + 1))
        log_pass "UP-01: 初始化上传"
        report_result "UP-01" "初始化上传" "PASS" "$http_code" ""
    else
        FAILED=$((FAILED + 1))
        log_error "UP-01: 初始化上传失败"
        report_result "UP-01" "初始化上传" "FAIL" "$http_code" ""
    fi
    
    UPLOAD_ID=$(echo "$init_result" | grep -o '"upload_id":"[^"]*"' | cut -d'"' -f4)
    CHUNK_SIZE=$(echo "$init_result" | grep -o '"chunk_size":[0-9]*' | cut -d':' -f2)
    CHUNK_COUNT=$(echo "$init_result" | grep -o '"chunk_count":[0-9]*' | cut -d':' -f2)
    
    log_info "Upload ID: $UPLOAD_ID, Chunk Size: $CHUNK_SIZE, Chunk Count: $CHUNK_COUNT"
    
    # UP-02: 缺少 filename
    test_case "UP-02" "InitUpload 缺少 filename" "POST" "/api/upload/init" '{"size":1000}' "400" "filename is required"
    
    # UP-03: size <= 0
    test_case "UP-03" "InitUpload size<=0" "POST" "/api/upload/init" '{"filename":"test.bin","size":0}' "400" "size must be positive"
    
    # 上传分片 (UP-04, UP-05)
    if [ -n "$UPLOAD_ID" ] && [ -n "$CHUNK_SIZE" ]; then
        log_info "开始上传分片..."
        local success=true
        
        for ((i=0; i<CHUNK_COUNT; i++)); do
            local offset=$((i * CHUNK_SIZE))
            local chunk_file="/tmp/chunk_$i"
            
            # 提取分片
            dd if="$DATA_DIR/medium.bin" of="$chunk_file" bs=1 skip=$offset count=$CHUNK_SIZE 2>/dev/null || \
            dd if="$DATA_DIR/medium.bin" of="$chunk_file" bs=$CHUNK_SIZE skip=$i count=1 2>/dev/null
            
            # 上传分片
            local chunk_code=$(curl -s -o /dev/null -w "%{http_code}" \
                -X POST \
                --data-binary @"$chunk_file" \
                "$BASE_URL/api/upload/chunk?upload_id=$UPLOAD_ID&index=$i")
            
            rm -f "$chunk_file"
            
            if [ "$chunk_code" != "204" ]; then
                success=false
                log_error "分片 $i 上传失败: $chunk_code"
                break
            fi
        done
        
        TOTAL=$((TOTAL + 1))
        if $success; then
            PASSED=$((PASSED + 1))
            log_pass "UP-04: 上传所有分片成功"
            report_result "UP-04" "上传分片" "PASS" "204" ""
        else
            FAILED=$((FAILED + 1))
            report_result "UP-04" "上传分片" "FAIL" "" "分片上传失败"
        fi
        
        # UP-06: 重复上传分片
        local dup_code=$(curl -s -o /dev/null -w "%{http_code}" \
            -X POST \
            -d "test" \
            "$BASE_URL/api/upload/chunk?upload_id=$UPLOAD_ID&index=0")
        
        TOTAL=$((TOTAL + 1))
        if [ "$dup_code" = "409" ]; then
            PASSED=$((PASSED + 1))
            log_pass "UP-06: 重复分片返回 409"
            report_result "UP-06" "重复上传分片" "PASS" "409" ""
        else
            FAILED=$((FAILED + 1))
            log_error "UP-06: 期望 409, 实际 $dup_code"
            report_result "UP-06" "重复上传分片" "FAIL" "$dup_code" ""
        fi
        
        # UP-07: 无效分片索引
        local invalid_code=$(curl -s -o /dev/null -w "%{http_code}" \
            -X POST \
            -d "test" \
            "$BASE_URL/api/upload/chunk?upload_id=$UPLOAD_ID&index=999")
        
        TOTAL=$((TOTAL + 1))
        if [ "$invalid_code" = "400" ]; then
            PASSED=$((PASSED + 1))
            log_pass "UP-07: 无效索引返回 400"
            report_result "UP-07" "无效分片索引" "PASS" "400" ""
        else
            FAILED=$((FAILED + 1))
            log_error "UP-07: 期望 400, 实际 $invalid_code"
            report_result "UP-07" "无效分片索引" "FAIL" "$invalid_code" ""
        fi
        
        # UP-05: 完成上传
        local complete_result=$(curl -s -X POST -H "Content-Type: application/json" \
            -d "{\"upload_id\":\"$UPLOAD_ID\"}" \
            "$BASE_URL/api/upload/complete")
        local complete_code=$(curl -s -o /dev/null -w "%{http_code}" -X POST -H "Content-Type: application/json" \
            -d "{\"upload_id\":\"$UPLOAD_ID\"}" \
            "$BASE_URL/api/upload/complete")
        
        TOTAL=$((TOTAL + 1))
        if [ "$complete_code" = "201" ]; then
            PASSED=$((PASSED + 1))
            log_pass "UP-05: 完成上传"
            report_result "UP-05" "Complete 上传" "PASS" "201" ""
            FILE_ITEM_ID=$(echo "$complete_result" | grep -o '"id":"[^"]*"' | cut -d'"' -f4)
            log_info "文件条目 ID: $FILE_ITEM_ID"
        else
            FAILED=$((FAILED + 1))
            log_error "UP-05: 完成上传失败"
            report_result "UP-05" "Complete 上传" "FAIL" "$complete_code" ""
        fi
    fi
}

# 4. 文件下载测试
test_download() {
    log_info "========== 4. 文件下载测试 =========="
    
    if [ -n "$FILE_ITEM_ID" ]; then
        # DL-01: 正常下载
        local dl_code=$(curl -s -o /dev/null -w "%{http_code}" "$BASE_URL/api/files/$FILE_ITEM_ID/download")
        TOTAL=$((TOTAL + 1))
        if [ "$dl_code" = "200" ]; then
            PASSED=$((PASSED + 1))
            log_pass "DL-01: 正常下载"
            report_result "DL-01" "正常下载" "PASS" "200" ""
        else
            FAILED=$((FAILED + 1))
            log_error "DL-01: 下载失败 $dl_code"
            report_result "DL-01" "正常下载" "FAIL" "$dl_code" ""
        fi
    else
        log_warn "跳过下载测试: 无文件条目"
    fi
    
    # DL-02: 下载不存在
    test_case "DL-02" "下载不存在文件" "GET" "/api/files/nonexistent/download" "" "404" ""
    
    # DL-03: 下载非文件类型
    # 先创建一个文本条目
    local text_result=$(curl -s -X POST -H "Content-Type: application/json" \
        -d '{"content":"This is text, not file"}' \
        "$BASE_URL/api/items")
    local text_id=$(echo "$text_result" | grep -o '"id":"[^"]*"' | cut -d'"' -f4)
    
    if [ -n "$text_id" ]; then
        test_case "DL-03" "下载非文件类型" "GET" "/api/files/$text_id/download" "" "400" "not a file"
    fi
}

# 5. 取消上传测试
test_abort_upload() {
    log_info "========== 5. 取消上传测试 =========="
    
    local file_size=$(stat -c%s "$DATA_DIR/medium.bin")
    
    # 初始化新上传
    local init_result=$(curl -s -X POST -H "Content-Type: application/json" \
        -d "{\"filename\":\"abort_test.bin\",\"size\":$file_size,\"mime_type\":\"application/octet-stream\"}" \
        "$BASE_URL/api/upload/init")
    
    local abort_upload_id=$(echo "$init_result" | grep -o '"upload_id":"[^"]*"' | cut -d'"' -f4)
    
    if [ -n "$abort_upload_id" ]; then
        # 上传部分分片
        dd if="$DATA_DIR/medium.bin" of="/tmp/partial_chunk" bs=1M count=1 2>/dev/null
        curl -s -X POST --data-binary @"/tmp/partial_chunk" \
            "$BASE_URL/api/upload/chunk?upload_id=$abort_upload_id&index=0" > /dev/null
        rm -f "/tmp/partial_chunk"
        
        # UP-08: 取消上传
        local abort_code=$(curl -s -o /dev/null -w "%{http_code}" -X POST -H "Content-Type: application/json" \
            -d "{\"upload_id\":\"$abort_upload_id\"}" \
            "$BASE_URL/api/upload/abort")
        
        TOTAL=$((TOTAL + 1))
        if [ "$abort_code" = "204" ]; then
            PASSED=$((PASSED + 1))
            log_pass "UP-08: 取消上传成功"
            report_result "UP-08" "取消上传" "PASS" "204" ""
        else
            FAILED=$((FAILED + 1))
            log_error "UP-08: 取消上传失败 $abort_code"
            report_result "UP-08" "取消上传" "FAIL" "$abort_code" ""
        fi
    fi
}

# 6. 并发限制测试
test_concurrent_limit() {
    log_info "========== 6. 并发上传限制测试 =========="
    
    local file_size=1000000
    
    # 先初始化多个上传会话 (假设 MAX_UPLOADS=2)
    local uploads=()
    for i in 1 2 3; do
        local result=$(curl -s -X POST -H "Content-Type: application/json" \
            -d "{\"filename\":\"concurrent_$i.bin\",\"size\":$file_size,\"mime_type\":\"application/octet-stream\"}" \
            "$BASE_URL/api/upload/init")
        local code=$(curl -s -o /dev/null -w "%{http_code}" -X POST -H "Content-Type: application/json" \
            -d "{\"filename\":\"concurrent_$i.bin\",\"size\":$file_size,\"mime_type\":\"application/octet-stream\"}" \
            "$BASE_URL/api/upload/init")
        
        if [ "$code" = "429" ]; then
            TOTAL=$((TOTAL + 1))
            PASSED=$((PASSED + 1))
            log_pass "UP-09: 并发上传限制生效 (第 $i 个请求被拒绝)"
            report_result "UP-09" "并发上传限制" "PASS" "429" ""
            break
        elif [ "$code" = "201" ]; then
            local id=$(echo "$result" | grep -o '"upload_id":"[^"]*"' | cut -d'"' -f4)
            uploads+=("$id")
        fi
    done
    
    # 清理
    for id in "${uploads[@]}"; do
        curl -s -X POST -H "Content-Type: application/json" \
            -d "{\"upload_id\":\"$id\"}" \
            "$BASE_URL/api/upload/abort" > /dev/null
    done
}

# 7. 资源验证测试
test_resources() {
    log_info "========== 7. 资源验证测试 =========="
    
    # 获取服务 PID
    local pid=$(pgrep -f "airpaste" | head -1)
    
    if [ -z "$pid" ]; then
        log_warn "无法获取服务 PID, 跳过资源测试"
        return
    fi
    
    # R-01: 大文件上传内存趋势
    log_info "R-01: 大文件上传内存趋势测试"
    local mem_before=$(grep VmRSS /proc/$pid/status 2>/dev/null | awk '{print $2}')
    log_info "上传前内存 RSS: ${mem_before}KB"
    
    local file_size=$(stat -c%s "$DATA_DIR/large.bin")
    
    # 初始化大文件上传
    local large_init=$(curl -s -X POST -H "Content-Type: application/json" \
        -d "{\"filename\":\"large.bin\",\"size\":$file_size,\"mime_type\":\"application/octet-stream\"}" \
        "$BASE_URL/api/upload/init")
    
    local large_upload_id=$(echo "$large_init" | grep -o '"upload_id":"[^"]*"' | cut -d'"' -f4)
    local large_chunk_size=$(echo "$large_init" | grep -o '"chunk_size":[0-9]*' | cut -d':' -f2)
    local large_chunk_count=$(echo "$large_init" | grep -o '"chunk_count":[0-9]*' | cut -d':' -f2)
    
    if [ -n "$large_upload_id" ]; then
        log_info "大文件上传 ID: $large_upload_id, 分片数: $large_chunk_count"
        
        # 上传所有分片
        for ((i=0; i<large_chunk_count; i++)); do
            dd if="$DATA_DIR/large.bin" of="/tmp/large_chunk" bs=$large_chunk_size skip=$i count=1 2>/dev/null
            curl -s -X POST --data-binary @"/tmp/large_chunk" \
                "$BASE_URL/api/upload/chunk?upload_id=$large_upload_id&index=$i" > /dev/null
            
            # 每 5 个分片检查一次内存
            if [ $((i % 5)) -eq 0 ]; then
                local mem_current=$(grep VmRSS /proc/$pid/status 2>/dev/null | awk '{print $2}')
                log_info "分片 $i/$large_chunk_count, 当前内存: ${mem_current}KB"
            fi
        done
        rm -f "/tmp/large_chunk"
        
        # 完成上传
        curl -s -X POST -H "Content-Type: application/json" \
            -d "{\"upload_id\":\"$large_upload_id\"}" \
            "$BASE_URL/api/upload/complete" > /dev/null
        
        local mem_after=$(grep VmRSS /proc/$pid/status 2>/dev/null | awk '{print $2}')
        log_info "上传后内存 RSS: ${mem_after}KB"
        
        # 计算内存增长
        local mem_diff=$((mem_after - mem_before))
        local file_size_kb=$((file_size / 1024))
        
        TOTAL=$((TOTAL + 1))
        if [ $mem_diff -lt $((file_size_kb / 2)) ]; then
            PASSED=$((PASSED + 1))
            log_pass "R-01: 内存增长 ${mem_diff}KB (文件 ${file_size_kb}KB), 符合流式处理预期"
            report_result "R-01" "大文件内存趋势" "PASS" "-" "增长 ${mem_diff}KB"
        else
            FAILED=$((FAILED + 1))
            log_error "R-01: 内存增长 ${mem_diff}KB 超过预期"
            report_result "R-01" "大文件内存趋势" "FAIL" "-" "增长过大"
            ISSUES+=("R-01: 大文件上传内存增长过大 (${mem_diff}KB)")
        fi
    fi
    
    # R-02: AbortUpload 磁盘回收
    log_info "R-02: AbortUpload 磁盘回收测试"
    local disk_before=$(du -sb "$CACHE_DIR" 2>/dev/null | awk '{print $1}')
    
    # 初始化上传
    local abort_init=$(curl -s -X POST -H "Content-Type: application/json" \
        -d '{"filename":"abort_disk_test.bin","size":10485760,"mime_type":"application/octet-stream"}' \
        "$BASE_URL/api/upload/init")
    local abort_id=$(echo "$abort_init" | grep -o '"upload_id":"[^"]*"' | cut -d'"' -f4)
    
    if [ -n "$abort_id" ]; then
        # 上传一些分片
        dd if=/dev/urandom of="/tmp/abort_chunk" bs=1M count=1 2>/dev/null
        curl -s -X POST --data-binary @"/tmp/abort_chunk" \
            "$BASE_URL/api/upload/chunk?upload_id=$abort_id&index=0" > /dev/null
        rm -f "/tmp/abort_chunk"
        
        local disk_during=$(du -sb "$CACHE_DIR" 2>/dev/null | awk '{print $1}')
        
        # 取消上传
        curl -s -X POST -H "Content-Type: application/json" \
            -d "{\"upload_id\":\"$abort_id\"}" \
            "$BASE_URL/api/upload/abort" > /dev/null
        
        sleep 1
        local disk_after=$(du -sb "$CACHE_DIR" 2>/dev/null | awk '{print $1}')
        
        TOTAL=$((TOTAL + 1))
        if [ "$disk_after" -le "$disk_before" ] || [ $((disk_after - disk_before)) -lt 1048576 ]; then
            PASSED=$((PASSED + 1))
            log_pass "R-02: 磁盘已回收 (前:${disk_before} 中:${disk_during} 后:${disk_after})"
            report_result "R-02" "AbortUpload 磁盘回收" "PASS" "-" "已回收"
        else
            FAILED=$((FAILED + 1))
            log_error "R-02: 磁盘未完全回收"
            report_result "R-02" "AbortUpload 磁盘回收" "FAIL" "-" "未回收"
            ISSUES+=("R-02: 磁盘未完全回收")
        fi
    fi
}

# 8. WebSocket 测试
test_websocket() {
    log_info "========== 8. WebSocket 测试 =========="
    
    # 检查 websocat 是否可用
    if ! command -v websocat &> /dev/null; then
        log_warn "websocat 未安装, 跳过 WebSocket 测试"
        log_info "可通过 cargo install websocat 或下载预编译版本安装"
        return
    fi
    
    # WS-01: 建立连接
    log_info "WS-01: 测试 WebSocket 连接"
    
    # 启动 websocat 后台监听
    timeout 5 websocat -t ws://localhost:8080/api/ws > /tmp/ws_output.txt 2>&1 &
    local ws_pid=$!
    sleep 1
    
    if kill -0 $ws_pid 2>/dev/null; then
        TOTAL=$((TOTAL + 1))
        PASSED=$((PASSED + 1))
        log_pass "WS-01: WebSocket 连接成功"
        report_result "WS-01" "WebSocket 连接" "PASS" "-" ""
        
        # WS-02: 创建条目时收到事件
        log_info "WS-02: 测试创建事件推送"
        curl -s -X POST -H "Content-Type: application/json" \
            -d '{"content":"WebSocket Test"}' \
            "$BASE_URL/api/items" > /dev/null
        
        sleep 2
        kill $ws_pid 2>/dev/null || true
        wait $ws_pid 2>/dev/null || true
        
        TOTAL=$((TOTAL + 1))
        if grep -q "item_created" /tmp/ws_output.txt 2>/dev/null; then
            PASSED=$((PASSED + 1))
            log_pass "WS-02: 收到 item_created 事件"
            report_result "WS-02" "创建事件推送" "PASS" "-" ""
        else
            FAILED=$((FAILED + 1))
            log_error "WS-02: 未收到 item_created 事件"
            report_result "WS-02" "创建事件推送" "FAIL" "-" ""
            ISSUES+=("WS-02: WebSocket 未推送创建事件")
        fi
    else
        TOTAL=$((TOTAL + 1))
        FAILED=$((FAILED + 1))
        log_error "WS-01: WebSocket 连接失败"
        report_result "WS-01" "WebSocket 连接" "FAIL" "-" ""
        ISSUES+=("WS-01: WebSocket 连接失败")
    fi
    
    rm -f /tmp/ws_output.txt
}

# 9. 边界条件测试
test_edge_cases() {
    log_info "========== 9. 边界条件测试 =========="
    
    # ERR-01: 无效 JSON
    local invalid_json_code=$(curl -s -o /dev/null -w "%{http_code}" \
        -X POST -H "Content-Type: application/json" \
        -d 'invalid json' \
        "$BASE_URL/api/items")
    
    TOTAL=$((TOTAL + 1))
    if [ "$invalid_json_code" = "400" ]; then
        PASSED=$((PASSED + 1))
        log_pass "ERR-01: 无效 JSON 返回 400"
        report_result "ERR-01" "无效 JSON" "PASS" "400" ""
    else
        FAILED=$((FAILED + 1))
        log_error "ERR-01: 期望 400, 实际 $invalid_json_code"
        report_result "ERR-01" "无效 JSON" "FAIL" "$invalid_json_code" ""
    fi
    
    # ERR-02: 错误 HTTP 方法
    local wrong_method_code=$(curl -s -o /dev/null -w "%{http_code}" \
        -X PUT \
        "$BASE_URL/api/items")
    
    TOTAL=$((TOTAL + 1))
    if [ "$wrong_method_code" = "405" ] || [ "$wrong_method_code" = "404" ]; then
        PASSED=$((PASSED + 1))
        log_pass "ERR-02: 错误方法返回 $wrong_method_code"
        report_result "ERR-02" "错误 HTTP 方法" "PASS" "$wrong_method_code" ""
    else
        FAILED=$((FAILED + 1))
        log_error "ERR-02: 期望 405/404, 实际 $wrong_method_code"
        report_result "ERR-02" "错误 HTTP 方法" "FAIL" "$wrong_method_code" ""
    fi
}

# ==================== 主函数 ====================
main() {
    echo "======================================"
    echo "  AirPaste 后端测试套件"
    echo "======================================"
    echo
    
    init_report
    check_server
    
    test_health
    test_text_api
    test_upload
    test_download
    test_abort_upload
    test_concurrent_limit
    test_resources
    test_websocket
    test_edge_cases
    
    finalize_report
    
    echo
    echo "======================================"
    echo "  测试完成"
    echo "  总计: $TOTAL | 通过: $PASSED | 失败: $FAILED"
    echo "======================================"
    
    if [ $FAILED -gt 0 ]; then
        exit 1
    fi
}

main "$@"
