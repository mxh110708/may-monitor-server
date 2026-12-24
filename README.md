# May Monitor

自托管的服务器监控系统：采集主机指标，保存分层历史，执行指定节点的网络探测，并通过确认、恢复、冷却与静默规则管理告警。Server、Agent 和 Web 独立维护；May Status 提供可选的公开状态页。

[English](README.en.md) · [中文入口](README_zh-cn.md) · [发行版](https://github.com/mxh110708/may-monitor-server/releases/latest) · [安装与维护](docs/OPERATIONS.zh-CN.md) · [文档目录](docs/README.md)

## 组件和当前基线

| 组件 | 职责 | 文档基线 |
| --- | --- | --- |
| 本仓库 Server | 节点身份、指标存储、历史、探测任务、告警及 HTTP／RPC 接口 | 0.1.2 |
| [May Monitor Agent](https://github.com/mxh110708/may-monitor-agent) | 主机采集、连接与上报、执行已配置探测 | 0.1.1 |
| [May Monitor Web](https://github.com/mxh110708/may-monitor-web) | 默认前端、初始化、管理、历史和告警界面，构建后嵌入 Server | 0.1.2 |
| [May Status](https://github.com/mxh110708/may-monitor-theme-status) | 经审查、摘要固定的公开状态主题 | 2.2.2-may.19 |
| [May VPS Manager](https://github.com/mxh110708/may-vps-manager) | Windows 运维控制端，管理组件、私人归档、HTTPS 来源和只读接入 | 1.0.1 |

以上为配套版本。升级前仍要核对所选 Release、锁文件和兼容说明。正式生命周期验收目标为 Debian 12／13 amd64；ARM 等交叉编译附件不等于对应平台已完成运行验收。

## 功能与默认边界

- CPU、内存、磁盘、流量等主机指标，区分在线、首次等待、报告过期、无效值和服务不可达。
- 有界采集、分层指标历史与探测历史；延迟和探测失败率保留实际数据口径。
- 离线、延迟、探测失败率、CPU、内存及磁盘规则，支持连续确认、恢复条件、冷却、维护静默和事件记录。
- 可选邮件投递、本地回环 HTTP 接收器；邮件需私密 SMTP 配置和显式启用。配置就绪不等于已收到真实邮件。
- 独立鉴权、指定节点、带期限的只读快照；管理员、Agent 和读取凭据互不替代。
- 同一 Linux 程序提供独立 `watchdog` 子命令，可放到另一台主机观察 Server 失联。
- 静态主题按固定来源与摘要启用；后台、初始化和恢复继续使用内置 Web。

远程终端／命令／文件控制、任意 SQL、通用扩展、调试和 Agent 自动更新默认关闭。默认监控能力不需要开启它们。具体边界、依赖审查与已知限制见 [SECURITY.md](SECURITY.md)。

## 开始使用

1. **准备主控。** 通过 [Manager 实例维护](https://github.com/mxh110708/may-vps-manager/blob/main/docs/MONITOR-OPERATIONS.zh-CN.md)安装固定 Server，核对服务归属和回环监听。配置 HTTPS，确认 SSH 与 HTTPS 对应同一安装 UUID。
2. **初始化后台。** 用私人初始化链接创建管理员。进入内嵌 Web 创建节点，每个节点单独保管自己的令牌。
3. **安装 Agent。** 核对主机和节点 UUID，等待连续新报告。已有节点重装前先核对旧 Agent 已离线，沿用原节点身份保留历史。
4. **设置探测与告警。** 为任务明确选择参与节点，检查实际样本和失败比例，再配置告警。新增节点后逐项检查任务成员。
5. **按需接入。** Manager 的监测视图使用限时只读授权。公开页使用单独审核的 May Status 主题。两者均可在基础采集通过后再配置。

手动运维者应先核对发行附件、SHA-256、工作目录、专用账户和 HTTPS 入口，再启动首次初始化。独立二进制的默认监听为 `0.0.0.0:25774`，**不会因为使用 May 名称就自动只监听回环**；受管部署显式传入回环地址。不要直接运行旧上游安装脚本或将后台无保护暴露到公网。

管理员账户在首次初始化中创建；它不是 VPS root 密码、Agent Token 或只读令牌。初始化链接与归档均为私人材料。找不到密码时先核对自己的私人归档和受管恢复流程，不能从公开 README 查到通用默认密码。

## 阅读顺序

| 任务 | 文档 |
| --- | --- |
| 安装、HTTPS、初始化、Agent 和日常维护 | [运维教程](docs/OPERATIONS.zh-CN.md) / [English](docs/OPERATIONS.en.md) |
| 历史、探测、阈值、静默和通知 | [数据与告警](docs/MONITORING.zh-CN.md) |
| SMTP、重试与独立检查发信 | [邮件](docs/EMAIL.zh-CN.md) |
| Manager／watchdog 读取授权 | [只读接口](docs/READ-ONLY-INTEGRATION.zh-CN.md) |
| 固定前端和源码构建 | [Build](docs/BUILD.md) |
| 旧轮次验收、已知缺口与变更 | [文档目录](docs/README.md)、[0.1.2 说明](RELEASE-0.1.2.md)、[CHANGELOG](CHANGELOG.md) |

## 证据与来源

[0.1.1](RELEASE-0.1.1.md) 修正失败探测对平均延迟的影响，限制上报积压并分批清理历史。升级前保留一致性备份，升级后检查报告新鲜度、历史连续性和探测任务。[早期长测](https://github.com/mxh110708/may-vps-manager/blob/main/docs/MONITOR-CLOSEOUT-2026-10-27.zh-CN.md)使用冻结候选版本，保留当时的异常和修订记录，不能推算当前版本的长测结果。

反馈请附 Server／Agent／Web／主题版本、浏览器、发生时间、数据是否推进和脱敏错误；不要上传数据库、完整备份、节点 Token 或 SMTP 配置。

## 上游与许可

May Monitor Server 源自 [Komari](https://github.com/komari-monitor/komari)，以独立 GitHub 仓库维护，不属于上游的 fork 网络。上游变更按需选择、审查和适配，不自动跟随其发行。

保留上游提交历史、版权、[LICENSE](LICENSE) 与 [NOTICE](NOTICE)。Go 模块、部分数据文件及协议字段中的 `komari` 是保留的技术名称；不代表通用扩展或旧迁移工具仍获支持。独立建库不改变代码来源或许可要求。
