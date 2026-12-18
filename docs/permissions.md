# ECMDB-PLUGINS 全局权限大盘与元数据字典

> 本文档由 `permgen` 基于全仓 AST 静态分析自动生成。请勿手动修改。
>
> 💡 **联动包含机制**：当为角色分配某项操作权限时，系统将**自动附带拥有**其“联动包含”中的权限，无需管理员手动重复勾选（例如：勾选“修改用户”会自动附带拥有“用户详情”权限）。

- **受控业务模块数**: 1
- **受控权限点总数**: 16


## 模块: 插件中心/SSH 插件 (`ssh`)

- **所属服务**: `cmdb`
- **定义源码**: `plugins/ssh/internal/web/handler.go`

| 操作名称 | 完整权限码 | 作用域 | 归属类型 | 暴露状态 | 联动包含权限 | 宿主源码位置 |
|:---|:---|:---|:---|:---|:---|:---|
| 终端连接 | `cmdb:ssh:connect` | 租户级 | 本级 | 正常 | 终端会话 · `cmdb:ssh:ssh_session`<br>查看文件 · `cmdb:ssh:sftp_files` | `plugins/ssh/internal/web/handler.go` 行 93 |
| 压缩文件 | `cmdb:ssh:sftp_archive` | 租户级 | 本级 | 正常 | - | `plugins/ssh/internal/web/handler.go` 行 151 |
| 删除文件 | `cmdb:ssh:sftp_delete` | 租户级 | 本级 | 正常 | - | `plugins/ssh/internal/web/handler.go` 行 166 |
| 下载文件 | `cmdb:ssh:sftp_download` | 租户级 | 本级 | 正常 | - | `plugins/ssh/internal/web/handler.go` 行 116 |
| 查看文件 | `cmdb:ssh:sftp_files` | 租户级 | 本级 | 静默 (不暴露) | - | `plugins/ssh/internal/web/handler.go` 行 110 |
| 移动文件 | `cmdb:ssh:sftp_move` | 租户级 | 本级 | 正常 | - | `plugins/ssh/internal/web/handler.go` 行 146 |
| 创建文件 | `cmdb:ssh:sftp_new_file` | 租户级 | 本级 | 正常 | - | `plugins/ssh/internal/web/handler.go` 行 136 |
| 创建目录 | `cmdb:ssh:sftp_new_folder` | 租户级 | 本级 | 正常 | - | `plugins/ssh/internal/web/handler.go` 行 131 |
| 预览文件 | `cmdb:ssh:sftp_preview` | 租户级 | 本级 | 正常 | - | `plugins/ssh/internal/web/handler.go` 行 126 |
| 重命名文件 | `cmdb:ssh:sftp_rename` | 租户级 | 本级 | 正常 | - | `plugins/ssh/internal/web/handler.go` 行 141 |
| 保存文件内容 | `cmdb:ssh:sftp_save` | 租户级 | 本级 | 正常 | - | `plugins/ssh/internal/web/handler.go` 行 161 |
| 搜索文件 | `cmdb:ssh:sftp_search` | 租户级 | 本级 | 正常 | - | `plugins/ssh/internal/web/handler.go` 行 121 |
| 解压文件 | `cmdb:ssh:sftp_unarchive` | 租户级 | 本级 | 正常 | - | `plugins/ssh/internal/web/handler.go` 行 156 |
| 上传文件 | `cmdb:ssh:sftp_upload` | 租户级 | 本级 | 正常 | - | `plugins/ssh/internal/web/handler.go` 行 171 |
| 上传文件 | `cmdb:ssh:sftp_upload_ws` | 租户级 | 本级 | 正常 | - | `plugins/ssh/internal/web/handler.go` 行 176 |
| 终端会话 | `cmdb:ssh:ssh_session` | 租户级 | 本级 | 静默 (不暴露) | - | `plugins/ssh/internal/web/handler.go` 行 99 |

---


