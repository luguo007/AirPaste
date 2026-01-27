# AirPaste 开发工具配置文档

本文档记录了 AirPaste 项目所需的所有开发工具及其配置状态。

## 📅 配置日期
2026-01-27

---

## ✅ 已安装工具

### 1. LSP (Language Server Protocol)

#### Go 后端开发
- **工具**: gopls
- **版本**: v0.21.0
- **安装路径**: `$(go env GOPATH)/bin/gopls`
- **状态**: ✅ 已安装并验证
- **用途**: Go 代码补全、跳转定义、类型检查、格式化

#### 前端开发
- **TypeScript**: tsc v5.9.3
- **TypeScript Language Server**: v5.1.3
- **HTML Language Server**: vscode-langservers-extracted
- **CSS Language Server**: vscode-langservers-extracted
- **TailwindCSS Language Server**: @tailwindcss/language-server
- **状态**: ✅ 已安装并验证
- **用途**: React + TypeScript 开发、类型检查、智能提示、TailwindCSS 类名补全

---

### 2. MCP (Model Context Protocol) 工具

#### Playwright
- **状态**: ✅ 已可用
- **用途**:
  - 端到端测试前端功能
  - 测试文本复制粘贴流程
  - 测试图片上传下载
  - 测试大文件分片上传
  - WebSocket 连接测试

#### Context7
- **状态**: ✅ 已可用
- **用途**:
  - 查询 Go 标准库文档
  - 查询 React 文档
  - 查询 Vite 文档
  - 快速查找 API 用法和最佳实践

---

### 3. SKILLS (自定义技能)

#### go-project-scaffold
- **路径**: `.trae/skills/go-project-scaffold/SKILL.md`
- **状态**: ✅ 已创建
- **用途**:
  - 生成 Go 项目结构
  - 创建符合 AirPaste 规范的包结构
  - 生成核心接口定义
  - 生成模型结构体
  - 初始化 go.mod

#### react-component-generator
- **路径**: `.trae/skills/react-component-generator/SKILL.md`
- **状态**: ✅ 已创建
- **用途**:
  - 生成 React + TypeScript 组件
  - 生成组件 Props 接口
  - 提供 API 集成模式
  - 生成错误处理和加载状态代码
  - 支持 CSS/Tailwind 样式

---

## 📊 环境信息

### Go 环境
- **Go 版本**: 1.22.2
- **GOPROXY**: https://goproxy.cn,direct
- **GOPATH**: `$(go env GOPATH)`

### Node.js 环境
- **Node.js 版本**: v22.22.0
- **npm 版本**: 10.9.4

### Docker 环境
- **Docker 版本**: 28.2.2
- **Docker Compose 版本**: 1.29.2
- **状态**: ✅ 已安装并启动
- **用途**: 容器化部署、本地开发环境

### 代码质量工具
- **golangci-lint**: 最新版本
- **安装路径**: `$(go env GOPATH)/bin/golangci-lint`
- **状态**: ✅ 已安装
- **用途**: Go 代码综合检查、静态分析

---

## 🎯 工具使用指南

### LSP 使用
LSP 工具会自动在编辑器中提供以下功能：
- 代码补全
- 语法检查
- 类型提示
- 跳转定义
- 重构支持

### MCP 使用
MCP 工具通过对话方式调用：
- **Playwright**: "使用 Playwright 测试..."
- **Context7**: "查询 React 文档..."

### SKILLS 使用
SKILLS 会在特定场景下自动触发：
- **go-project-scaffold**: 初始化项目、创建新包时
- **react-component-generator**: 创建 UI 组件时

---

## 🔧 配置文件

### Go 配置
```bash
# GOPROXY 已配置为国内镜像
export GOPROXY=https://goproxy.cn,direct

# GOPATH/bin 已添加到 PATH
export PATH=$PATH:$(go env GOPATH)/bin
```

### TypeScript 配置
TypeScript 和相关 LSP 已全局安装，无需额外配置。

---

## 📝 已安装的可选工具

### Docker
- **版本**: 28.2.2
- **Docker Compose**: 1.29.2
- **状态**: ✅ 已安装并启动
- **用途**:
  - 容器化部署 AirPaste 服务
  - 本地开发环境搭建
  - 数据卷管理

### TailwindCSS Language Server
- **包名**: @tailwindcss/language-server
- **状态**: ✅ 已安装
- **用途**: TailwindCSS 类名补全、智能提示

### golangci-lint
- **版本**: 最新版本
- **安装路径**: `$(go env GOPATH)/bin/golangci-lint`
- **状态**: ✅ 已安装
- **用途**:
  - Go 代码综合检查
  - 静态分析
  - 代码规范检查
  - 性能优化建议

---

## ✨ 快速开始

### Go 开发
```bash
# 初始化 Go 模块
go mod init github.com/yourusername/airpaste

# 使用 gopls 进行开发（编辑器自动支持）

# 运行代码检查
golangci-lint run
```

### 前端开发
```bash
# 创建 Vite + React + TypeScript 项目
npm create vite@latest web -- --template react-ts

# 开发服务器
npm run dev
```

### Docker 开发
```bash
# 构建镜像
docker build -t airpaste .

# 运行容器
docker run -p 8080:8080 -v $(pwd)/data:/data airpaste

# 使用 Docker Compose
docker-compose up -d
```

### 使用 SKILLS
直接在对话中说明需求，相应的 SKILL 会自动触发。

---

## 🚨 重要提醒

1. **Go 版本**: 项目要求 Go 1.21+，当前安装 1.22.2 ✓
2. **内存管理**: 开发时必须遵守 AirPaste 的内存限制规则
3. **流式传输**: 大文件必须使用流式 I/O，禁止整体读入内存
4. **TTL 机制**: 所有对象必须实现 TTL 和自动清理

---

## 📞 获取帮助

如需帮助，可以：
- 使用 Context7 查询相关文档
- 使用 Playwright 进行测试
- 使用 SKILLS 快速生成代码

---

**配置完成！所有开发工具（必需 + 可选）已全部就绪。**
