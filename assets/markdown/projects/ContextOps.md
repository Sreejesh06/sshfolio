# ContextOps

**Incident Response · RAG · MCP · Real-Time Systems**

> An automated incident response engine.

### The Problem
**Context fragmentation**. During an incident, useful information is spread across PagerDuty, Datadog, Grafana, GitHub, and runbooks.

### Stateful Triage
ContextOps uses **LangGraph** to maintain a stateful incident processing loop.
```text
PagerDuty Alert → Need Context? → MCP Tool → Analyze → Retrieve Runbook → Resolution
```

### RAG Layer
Instead of letting the LLM hallucinate procedures, ContextOps performs vector similarity searches against organizational runbooks using **PostgreSQL + pgvector**.

### Real-Time Architecture
A decoupled event-driven architecture using **WebSockets** and **Redis Pub/Sub** to stream state changes directly to the dashboard.

### Stack
* LangGraph, RAG, pgvector
* WebSockets, Redis Pub/Sub
* MCP Integrations (PagerDuty, Datadog, GitHub)
