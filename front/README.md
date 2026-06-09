# 简历优化 Agent 前端 MVP

Vue 3 + TypeScript + Vite + Pinia + Vue Router + Element Plus 实现的简历优化 Agent 工具型前端。

## 启动

```bash
npm install
npm run dev
```

默认开发地址：

```text
http://localhost:5173
```

## 环境变量

复制 `.env.example` 为 `.env` 后按后端地址调整：

```env
VITE_API_BASE_URL=http://localhost:8080
```

## API 对接

前端优先调用任务模式：

```text
POST /api/v1/analysis/start
GET  /api/v1/analysis/{taskId}/stream
GET  /api/v1/analysis/{taskId}
```

如果任务模式不可用，会降级调用：

```text
POST /api/v1/analysis/run
```

开发环境下如果后端未启动或接口不可用，会使用本地 mock 数据，保证页面可展示和交互可验证。

## 第二阶段页面

```text
/editor    结构化简历编辑器
/diff      优化前后对比
/versions  版本管理
/ats       ATS 检测
/templates 模板选择
/preview   简历预览与导出
```

第二阶段接口已封装：

```text
GET  /api/v1/resumes/{resumeId}
GET  /api/v1/resumes/{resumeId}/versions
GET  /api/v1/resume-versions/{versionId}
POST /api/v1/resumes/{resumeId}/versions
PUT  /api/v1/resume-versions/{versionId}
POST /api/v1/resume-versions/{versionId}/duplicate
POST /api/v1/resume-versions/{versionId}/set-current
POST /api/v1/analysis/{taskId}/adopt
```

如果这些接口暂不可用，开发环境会使用浏览器 localStorage mock 数据。

第三阶段接口已封装：

```text
POST /api/v1/ats/check
GET  /api/v1/ats/checks/{checkId}
GET  /api/v1/resume-templates
GET  /api/v1/resume-templates/{templateId}
POST /api/v1/resume-versions/{versionId}/apply-template
GET  /api/v1/resume-versions/{versionId}/preview?templateId=xxx
POST /api/v1/exports
GET  /api/v1/exports/{exportId}
GET  /api/v1/exports/{exportId}/download
GET  /api/v1/resume-versions/{versionId}/exports
```

开发环境下第三阶段也会自动降级到 mock，导出会生成浏览器可下载的 mock 文件。

## 构建

```bash
npm run build
```
