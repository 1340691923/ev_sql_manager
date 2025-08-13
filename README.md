# SQL Manager - ElasticView插件

## 📖 项目简介

SQL Manager 是一个基于 ElasticView 平台的 MySQL 数据库管理插件，为开发者和管理员提供直观、高效的 SQL 数据库管理工具。支持可视化查询构建、表结构管理、数据导出等功能。

## ✨ 主要功能

### 🔍 SQL 面板管理
- **数据库树形结构**：直观展示数据库、表、字段层级关系
- **右键菜单操作**：支持导出表结构、表数据、编辑表结构等
- **SQL 编辑器**：集成 Monaco Editor，支持语法高亮和智能提示
- **查询结果展示**：表格化展示查询结果，支持分页和排序

### 🎯 可视化查询构建
- **智能查询构建器**：通过图形化界面构建复杂的 SQL 查询
- **条件筛选**：支持多种操作符（等于、大于、小于、包含、模糊查询等）
- **字段选择**：支持选择特定字段，避免 SELECT * 查询
- **多标签页**：支持同时打开多个查询标签页
- **实时预览**：查询语句实时预览和语法验证

### 📊 数据管理
- **表结构管理**：创建、修改、删除表结构
- **数据操作**：增删改查、批量操作、数据导入导出
- **表操作**：重命名、删除、清空表
- **复制功能**：复制表结构、表数据、字段信息

## 🛠️ 技术栈

### 后端
- **Go 1.20+**：高性能后端服务
- **Gin**：轻量级 Web 框架
- **MySQL Driver**：官方 MySQL Go 驱动
- **Eve Plugin SDK**：ElasticView 插件开发SDK

### 前端
- **Vue 3**：渐进式 JavaScript 框架
- **Element Plus**：Vue 3 组件库
- **Monaco Editor**：代码编辑器
- **TypeScript**：类型安全的 JavaScript

## 📦 安装要求

### 环境要求
- **Go 版本**：>= 1.20
- **Node 版本**：>= 20.14.0
- **ElasticView**：已启动基座程序
- **MySQL**：目标数据库服务器


### 开发工具安装
```bash
# 安装 ElasticView 插件开发工具
go install github.com/1340691923/eve-plugin-sdk-go/cmd/ev_plugin_cli@v0.0.20

# 安装 pnpm
npm install -g pnpm
```

## 🚀 快速开始

### 1. 下载依赖

```bash
# 检查项目依赖和环境（项目根目录运行）
ev_plugin_cli doctor 

# 使用 ev_plugin_cli 下载项目依赖
ev_plugin_cli install

# 或者手动安装依赖
# 后端：go mod tidy
# 前端：cd frontend && pnpm install
```

### 2. 开发模式运行

```bash
ev_plugin_cli dev
```

### 3. 构建插件
```bash
# 使用 ev_plugin_cli 构建插件包（自动构建前端和后端）
ev_plugin_cli build

```


## 📁 项目结构

```
ev_sql_manager/
├── backend/                 # 后端项目目录
│   ├── api/                # 控制器层
│   ├── dto/                # 数据传输对象
│   ├── my_error/           # 自定义异常处理
│   ├── response/           # 响应处理
│   └── router/             # 路由定义
├── frontend/               # 前端项目目录
│   ├── src/
│   │   ├── api/            # API 接口
│   │   ├── components/     # Vue 组件
│   │   ├── views/          # 页面视图
│   │   └── utils/          # 工具函数
│   └── package.json
├── main.go                 # 主程序入口
├── plugin.json             # 插件配置
└── README.md
```

## ⚙️ 配置说明

### plugin.json 配置
```json
{
  "developer": "官方插件开发者",
  "version": "0.0.1",
  "plugin_name": "SQL小助手",
  "plugin_alias": "ev_sql_manager",
  "frontend_debug": true,
  "frontend_dev_port": 7001,
  "frontend_routes": [
    {
      "path": "sql-panel",
      "name": "sql-panel",
      "meta": {
        "title": "SQL面板",
        "icon": "el-icon-document"
      }
    },
    {
      "path": "sql-query",
      "name": "sql-query",
      "meta": {
        "title": "可视化查询",
        "icon": "el-icon-search"
      }
    },
    {
      "path": "mysql-metrics",
      "name": "mysql-metrics",
      "meta": {
        "title": "MySQL监控",
        "icon": "el-icon-monitor"
      }
    }
  ]
}
```

## 📝 使用说明

### SQL 面板使用
1. **数据库浏览**：在左侧树形结构中浏览数据库和表
2. **右键菜单**：
   - 导出表结构：生成 CREATE TABLE 语句
   - 导出表数据：生成 INSERT 语句
   - 编辑表结构：修改表字段、索引等
   - 复制功能：复制表名、字段名等
3. **SQL 执行**：在编辑器中编写 SQL 语句并执行
4. **结果查看**：在下方查看查询结果

### 可视化查询使用
1. **选择数据源**：在左侧树形结构中选择数据库和表
2. **构建查询**：
   - 选择字段：在"字段"标签页中选择需要的字段
   - 设置条件：在"条件"标签页中添加筛选条件
   - 支持多种操作符：等于、包含、模糊查询、时间范围等
3. **执行查询**：点击执行按钮查看结果
4. **多标签页**：支持同时打开多个查询标签页

## 🔍 功能特性详解

### 右键菜单功能
- **数据库节点**：复制数据库名、新增表结构
- **表节点**：导出表结构/数据、编辑表结构、重命名、删除、清空、复制表结构
- **字段节点**：复制字段名、复制完整字段名

### 查询构建器
- **智能字段识别**：根据字段类型自动推荐合适的操作符
- **条件组合**：支持 AND/OR 逻辑组合
- **实时预览**：SQL 语句实时生成和预览
- **字段选择**：支持多选字段，避免 SELECT *

### 数据导出
- **表结构导出**：生成完整的 CREATE TABLE 语句
- **表数据导出**：生成 INSERT 语句或 CSV 格式
- **查询结果导出**：支持 CSV 格式导出

## 📄 许可证

本项目采用 MIT 许可证

## 🙏 致谢

- [ElasticView](https://github.com/1340691923/ElasticView) - 提供优秀的插件开发平台
- [MySQL](https://www.mysql.com/) - 强大的关系型数据库
- [Vue.js](https://vuejs.org/) - 渐进式 JavaScript 框架
- [Element Plus](https://element-plus.org/) - Vue 3 组件库

## 📞 联系方式

如有问题或建议，请通过以下方式联系：

- 微信：qq1340691923

---

⭐ 如果这个项目对您有帮助，请给我们一个Star！ 