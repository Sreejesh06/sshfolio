# Drake

**AI Workflows · MCP · OpenAPI · Infrastructure**

> An AI workflow automation platform and MCP proxy for enterprise infrastructure APIs.

### The Problem
Enterprise APIs expose hundreds of endpoints. Giving all of these directly to an LLM creates tool overload.
`714+ APIs → 120k+ tokens → tool overload and hallucinations`

### Architecture
Drake analyzes OpenAPI specs and groups related endpoints into dependency-aware DAGs (Directed Acyclic Graphs).

```text
OpenAPI Spec → Embeddings → Graph Construction → Leiden Community Detection → Workflow Clusters → DAG → MCP Tools
```

### State Aware Rollback
Multi-step infrastructure operations can fail halfway through. Drake includes a **State Aware Universal Rollback**:
```text
Snapshot → Execute Workflow → Failure → Restore State
```

### Progressive Tool Disclosure
Instead of flooding the agent with 1200 tools, Drake exposes 15 high-level workflows and progressively discloses lower-level operations as needed. It includes:
* Audit Logs & OpenTelemetry
* Human Approval & Risk Engine

### Stack
* Python, FastAPI
* LangGraph, LangChain, RAG
* Ollama, Next.js, SQLite
