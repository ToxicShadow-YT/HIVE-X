# KTU S6 Project Report Outline

## Title

**HIVE-X: Intelligent Honeypot Network and Threat Intelligence Platform**

## Problem statement

Traditional monitoring may provide limited visibility into suspicious interactions across exposed services. A controlled cyber deception environment can capture interactions with decoy services and present structured evidence for investigation.

## Proposed solution

HIVE-X builds on a multi-service honeypot network, central event processing, PostgreSQL storage, rule-based threat enrichment, and an interactive dashboard. Its additional work includes explainable event risk scoring, source-IP/time-window correlation groups, and a single-PC Kali Docker testing workflow.

## Objectives

1. Deploy simulated SSH, HTTP, FTP, SMB, MySQL, and Redis services.
2. Capture and centralize controlled interactions.
3. Present attacker/source profiles and event evidence.
4. Score observable activity with documented rules and reasons.
5. Group same-source events across services and show timelines.
6. Exercise the platform from an isolated Kali container.
7. Evaluate actual capture, persistence, correlation, and UI behavior.

## Existing foundation and contribution

The repository includes an AGPL-3.0 Go/React honeypot project with six protocol services, session tracking, event processing, MITRE rules, IOC/STIX helpers, and a dashboard. HIVE-X changes add a risk engine with persistent reasons, same-source time-bucket correlation APIs/views, and Docker Kali integration. The root Python demo is a separate legacy implementation. Do not claim that every planned enhancement is complete.

## Evaluation method

Use only the repeatable Kali smoke script and other documented controlled cases. Record environment, exact commands, event IDs, database evidence, correlation details, and dashboard observations. Measure latency and false positives only from collected runs.

## Current limitations

Docker-based end-to-end validation is pending because Docker Desktop is unavailable in the current environment. Risk rules and correlation behavior have Go unit coverage/build checks, but PostgreSQL migration execution and six-service integration remain unverified. Existing event bus buffering can drop events under load; the API lacks authentication; and sensitive data retention/access controls need more work.
