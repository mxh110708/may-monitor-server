# May Monitor

A self-hosted monitoring system for host telemetry, tiered history, scheduled network probes and confirmed alerts. This repository contains the Server; Agent and Web are maintained separately, and May Status is an optional public status theme.

[简体中文](README.md) · [Releases](https://github.com/mxh110708/may-monitor-server/releases/latest) · [Operations](docs/OPERATIONS.en.md) · [Documentation](docs/README.md)

## First deployment

Install Server with a private working directory and a trusted HTTPS endpoint. Initialize the embedded Web UI, register one identity per node, then install its Agent. Check fresh samples and add the intended nodes to each probe task. Configure read grants, notifications and the public theme separately. See the [Manager operations guide](https://github.com/mxh110708/may-vps-manager/blob/main/docs/MONITOR-OPERATIONS.zh-CN.md) for managed installations.

## Components and scope

The documentation baseline is Server/Web **0.1.2**, Agent **0.1.1**, May Status **2.2.2-may.19** and Manager **1.0.1**. Debian 12/13 amd64 is the lifecycle acceptance target; a cross-compiled artifact is not native runtime acceptance.

- Server stores identities, metrics, history, probe tasks, alert policies and events.
- [Agent](https://github.com/mxh110708/may-monitor-agent) collects host data and runs configured probes.
- [Web](https://github.com/mxh110708/may-monitor-web) supplies the embedded default UI, setup and administration.
- [May Status](https://github.com/mxh110708/may-monitor-theme-status) displays public status; it is not an administration server.
- [Manager](https://github.com/mxh110708/may-vps-manager) manages component lifecycle and private archives from Windows.

Monitoring supports offline, latency, probe-failure-rate, CPU, memory and disk rules, with confirmation, recovery, cooldown, silence and bounded events. Optional TLS SMTP delivery requires a private sender configuration and explicit activation. A configured sender does not prove inbox delivery.

Remote control, terminal/file access, arbitrary SQL, general extensions, debug endpoints and Agent auto-update are disabled by default. Read [SECURITY.md](SECURITY.md) before changing any capability.

## Deployment

Use Manager's managed lifecycle or follow the [operations guide](docs/OPERATIONS.en.md). Verify fixed release assets and checksums, create a dedicated account and private data directory, bind explicitly to loopback, configure HTTPS and compare installation identities before connecting agents.

The standalone Server default is `0.0.0.0:25774`; the managed installation explicitly overrides it with a loopback listener. Do not assume that downloading a May binary configures network exposure or a firewall. Historical upstream installers are disabled references, not current deployment instructions.

The administrator account is created during first-run setup. Its password is different from the VPS root password, Agent Token and scoped read credential. There is no public universal default password.

## Interfaces and maintenance

The [read-only endpoint](docs/READ-ONLY-INTEGRATION.zh-CN.md) requires one explicit node scope, token digest and expiry. Administrator keys and Agent tokens cannot replace it. Renewing or rotating the current grant affects all clients sharing that grant, including Manager and an independent watchdog.

The Linux `watchdog` subcommand should run on a different host to observe a Server-host outage. It uses normal HTTPS verification and an expected installation UUID, and persists exclusively owned state. It does not replace per-node probes.

Read the [data and alert guide](docs/MONITORING.zh-CN.md), [email operations](docs/EMAIL.zh-CN.md), [lifecycle contract](docs/DEPLOY-LIFECYCLE.zh-CN.md) and [build instructions](docs/BUILD.md). Preserve component-scoped backups and current database schema procedures. The completed legacy migration bridges are not a general backup format.

## Evidence and attribution

[0.1.1](RELEASE-0.1.1.md) excludes failed probes from average latency while retaining their contribution to failure counts. It also bounds ingestion backlog and batches cleanup. The historical M5 soak used frozen RC4/RC2 artifacts and does not measure this release.

## Upstream and licensing

May Monitor Server is derived from [Komari](https://github.com/komari-monitor/komari) and maintained in a standalone GitHub repository outside its fork network. Upstream changes are selected, reviewed and adapted as needed; upstream releases are not adopted automatically.

Upstream commit history, copyright, [LICENSE](LICENSE) and [NOTICE](NOTICE) are retained. Existing Go module names and protocol fields are technical identities, not an endorsement of every upstream feature. Creating a standalone repository does not change the source attribution or licensing obligations.
