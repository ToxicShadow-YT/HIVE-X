# Risk Scoring and Threat Intelligence

## Explainable event risk score

The rule engine in `internal/risk/` uses additive points and caps the result at 100. Each matched rule contributes a human-readable reason. Default weights are configurable with the `risk` section in `config.yaml`.

| Indicator | Default points | Evidence condition |
| --- | ---: | --- |
| Failed authentication | 20 | Current event is `login.failed` |
| Repeated authentication | 20 | At least five failed authentication events from the same source IP within five minutes |
| Scan | 15 | Current event is classified as `scan.detected` |
| Exploit attempt | 35 | Current event is classified as `exploit.attempt` by a decoy |
| Suspicious command | 25 | Structured command contains one of the implemented markers: `wget`, `curl`, `chmod +x`, `/etc/shadow`, `crontab`, `xmrig`, or `stratum+tcp` |
| Rapid activity | 10 | At least five events from one source IP within one minute |
| Multi-service activity | 15 | At least three distinct services contacted by one source IP within one minute |

Severity bands are low 0–19, medium 20–44, high 45–69, and critical 70–100. A score is per event with short-window indicators; it is not a probability or a claim that an observed source is malicious. The attacker profile shows the maximum persisted event score. Rules and reasons are visible in event data and risk history.

## Cross-service correlation

The correlation store groups events with the same source IP inside one configured UTC time bucket. `correlation_window_minutes` defaults to 10. The timeline includes event timestamps, services, risk details, and evidence explaining the shared-source/time-window relationship. The grouping is deterministic and does not associate different IPs.

## MITRE ATT&CK

The existing `internal/mitre` detector uses explicit event-type and command-pattern rules plus sliding windows. These are rule-based classifications. Review each rule's observable evidence before interpreting a technique as a confirmed adversary action; the current detector's evidence detail is limited and confidence semantics need further work.

## IOCs and STIX

The repository already contains IOC extraction, STIX bundle export, and blocklist formats. The processor wiring currently persists source-IP IOCs; URL/domain/user-agent helper coverage and export schema validation need integration tests before claiming broad IOC coverage. Observed indicators are evidence, not proof of maliciousness.

## Limitations

- Rules can over-score bursts of benign lab traffic; test scenarios should measure this.
- Time-window state is in process memory and resets on restart; persisted scores remain in PostgreSQL.
- Risk rules are configurable in YAML, but rule changes require restart and do not have a dedicated UI.
- No ML model or external reputation feed is used by this scoring module.
