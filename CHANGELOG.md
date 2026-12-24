# Changelog

## 0.1.2 — 2026-12-24

内嵌 Web 0.1.2，配套 May Status 2.2.2-may.19，可继续使用 Agent 0.1.1。升级前做好一致性备份。

- 每个节点可按周、月、年或自定义天数重置用量，分别选择时间与时区。默认保留原始统计。使用服务商已用量校准本期额度，历史与实时速率保持不变。
- 到期日期按原账期补齐。HTTP 上报与 WebSocket 在线节点均参与检查。仅更新监控记录，不触发付款。
- 支持手动指定国家代码。地区缺失时可从规范节点名识别旗帜。

## 0.1.1 — 2026-12-23

Exclude failed probes from average latency and keep their counts in packet loss. Bound the report backlog, batch retention cleanup and preserve recent buckets on policy reload. Correct month-end renewal, GPU temperature precision and theme directory permissions.

## 0.1.0 — 2026-10-27

Promote the accepted RC9 monitoring implementation to the first stable release, pin Web 0.1.0 and retain all security defaults. Real SMTP configuration is explicitly deferred by the operator. See RELEASE-0.1.0.md for acceptance boundaries and unchanged frozen M5 evidence.

## 0.1.0-rc.9 — 2026-10-27

Add opt-in encrypted SMTP notifications for alerts and the independent watchdog, with private configuration, pinned public destinations, bounded sends and stable retry IDs. Keep local HTTP receivers loopback-only. Add a Linux state-file lock to reject concurrent watchdogs. Real email configuration and inbox verification remain an explicit operator step. See RELEASE-0.1.0-rc.9.md.

## 0.1.0-rc.7 — 2026-10-27

Publish the reviewed M4–M9 monitoring, maintenance, alerts and pinned-theme work with the exact May Web 0.1.0-rc.3 source lock. Retire completed Komari password/configuration/timestamp/history import paths and the old upgrade-notice RPC. Keep current May schema upgrades, backup/recovery and identity boundaries. Reject unsupported pre-May tables before AutoMigrate, and preserve the snapshot capture-order regression and its evidence limits. See RELEASE-0.1.0-rc.7.md.

## 0.1.0-rc.3 — 2026-10-25

Drain spawned child stdout and stderr before waiting and emitting close, so fast processes do not lose their final output. Keep execution disabled unless AllowExec is explicitly enabled. Add repeated, multi-chunk stdout/stderr coverage and include the retained runtime in race checks; synchronize the test console before reading its buffer.

Add an optional opaque installation identity to authenticated snapshots and agent credential confirmation. The paired Deploy workflow compares SSH ownership with the HTTPS origin and verifies advancing telemetry before marking a node ready for trial. Keep schema 1 readers compatible; unset identities cannot prove an origin. No hardware identity, administrator privilege, automatic migration or upstream update is added.

Add a default-off, scoped and expiring read-only metrics integration for May Deploy. Keep credential namespaces separate, return only registered authorized nodes and scalar metrics, and retain private-site, administrator and agent boundaries. Add router-level, malformed-scope and revocation regressions. No automatic installation or migration.

Add a non-mutating agent credential confirmation endpoint for the paired Deploy lifecycle. Keep operator-provided first-run setup tokens out of service logs. Use transport-specific online state: WebSocket reports no longer renew POST fallback leases, and reconnecting WebSockets retire their old fallback timer. Validate installation, RC1 upgrades, backups, rollback, restart and real agent metrics on disposable Debian 12/13 systems; production migration remains an explicit per-node operation.

## 0.1.0-rc.1 — 2026-10-24

Harden first-run enrollment, sessions and WebSocket revocation, agent field ownership, password storage, OAuth state and request limits. Disable remote control, arbitrary SQL, extensions and archive imports by default. Pin the compatible frontend; retain the documented unused OpenPGP advisory.

Initial prerelease based on Komari. Security defaults remain enabled. Existing Komari, Deploy and Route installations are not modified by publishing this release. See SECURITY.md and the shared review for test coverage and limits.

Release validation also fixes prerelease plugin-version parsing and rejects unknown version claims instead of bypassing compatibility checks.
