# Agent Token Optimization Guide

## 1. Core Principles
* **Cost** = (In × Price_In) + (Out × Price_Out)
* **Efficiency** = Output Quality / Total Tokens
* **Rule:** Eliminate redundant tokens; preserve the context window for what truly matters.

---

## 2. Task Classification & Golden Rule

| Task Type | Scope | Strategy |
| :--- | :--- | :--- |
| **Pure Knowledge** | Theory, conceptual explanations | Answer directly, **DO NOT** read files / `.agent/` |
| **No Code Changes** | Reviews, verbal debugging, suggestions | Read only directly related files |
| **Small Change** | Fix one file, add one function | Read only that file, no global scanning |
| **Large Change** | Refactoring, new modules, migration | Read `.agent/` + related files |

> **Golden Rule:** For knowledge-based or no-code-change queries -> Answer immediately, never re-read the `.agent/` directory.

---

## 3. Context Management
* **Load on Demand:** Priority order: Explicitly mentioned files -> Directly imported/exported files -> Config/Types -> `.agent/` folder (only for high-level architecture overview).
* **No Re-reads:** Do not re-read files in the same session unless they were modified or you need to target a different, unread section.
* **Sliding Window:** Retain only: Initial request + Results/decisions from the last 2–3 turns + Core established constraints.

---

## 4. Prompt Optimization
* **System Prompt:** Strip all fluff and politeness. Use keywords, tables, and bullet points. Retain core rules only (e.g., `Role: Coding agent. Stack: Next.js, FastAPI. Priority: Correctness > Readability`).
* **User Prompt:** Be direct and concise (e.g., `Write Python: sum(arr: list[int]) -> int`).
* **Few-shot:** Use only when strict output formatting is mandatory (JSON schema, specific templates). Limit to **1–3 examples**.

---

## 5. Output Optimization
* **Enforce Format:** Set hard structural constraints (e.g., `"Explain in 3 bullets, max 1 line/bullet"`).
* **Disable Chain of Thought (CoT):** Suppress reasoning for straightforward tasks (Append: `"Answer directly, no explanation/reasoning"`).
* **Early Stopping:** Use streaming; abort execution immediately if the output goes off-track. Set task-appropriate `max_tokens` (Yes/No: 50, Code snippet: 500, Feature: 3000).

---

## 6. Caching & Reuse
* **Prompt Caching:** Structure context sequentially: `[Static: System, Codebase context]` (Top -> High cache hit rate) + `[Dynamic: History, New message]` (Bottom).
* **Reusability:** Cache intermediate results (parsed schemas, expensive analysis) within the session; do not rerun automated tools unnecessarily.

---

## 7. Codebase Reading Strategy
* Read strictly on-demand, never defensively ("just in case").
* **Flow:** README/Docs (Once) -> Entry points -> Types/Interfaces -> Target files.
* **Large Files (>500 lines):** Read only file headers/exports + specific chunks containing the target code. Avoid loading the entire file.

---

## 8. Agentic Loop Optimization
* **Plan First:** Before invoking tools, ask: What info do I need? Where is it located? Can I batch it in a single run?
* **Batch Tools:** Parallelize tool execution (e.g., call `read_files([A, B, C])` instead of making separate standalone calls).
* **Fail Fast:** If a task is detected as infeasible/contradictory, abort and report immediately in the first turn.

---

## 9. Metrics & Anti-patterns

### Target Metrics
* Input/Output tokens per task: Progressively decreasing.
* Cache hit rate: > 60%.
* Re-read rate: ~ 0%.

### Anti-patterns to Eliminate
* Reading `.agent/` blindly for every single request.
* Repeating the user's prompt or constraints in the output.
* Using conversational filler text (`"As I mentioned above..."`, `"Sure, I can help with that"`).
* Adding extensive code comments for completely obvious logic.

---

## Quick Reference
```
Knowledge query?         → Ans directly (NO .agent/)
Fix 1 file?              → Read target + direct deps
File > 500 lines?        → Read chunk, not entire
Cache leverage?          → Static at TOP, Dynamic at BOTTOM
Multi-files needed?      → Batch tool calls
```