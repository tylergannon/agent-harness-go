correction: Include `Closes #4` on the PR. The issue specifically requires live Pi verification for coding, text-only, and a restricted allowlist across separate invocations.

friction: Pi reconstructs the active tool list from transcript entries during native resume. Reapply the requested policy after loading history so a plan-to-run transition restores coding tools and the base allowlist remains enforced.

friction: Codex headless plan mode can emit a completed `plan` item without a final `agentMessage`. Return and project that item in both the live and recovered turn paths. Returning only the last agent message can send the introductory commentary to stdout instead of the plan.

friction: Antigravity preserves the initial custom agent's tool inventory when a conversation resumes. Use session-only native permission rules for plan mode on a normal coding session so a conversation created in plan can become writable in run. Reserve the custom agent for a fixed read-only tool selection.

decision: Keep deprecated flags callable but hidden so old callers can continue using restricted native tool selections. Codex and Antigravity lack a verified tool-free inventory, so return the typed unsupported-policy error for those combinations. Separate native file tools prevent claiming that a terminal-only sandbox covers all writes.
