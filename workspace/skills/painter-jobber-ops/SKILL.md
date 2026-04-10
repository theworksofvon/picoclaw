---
name: painter-jobber-ops
description: Operate a painting business workflow through Jobber over MCP. Use when the user wants to record completed jobs, create or send invoices, follow up on overdue payments, confirm upcoming jobs, or manage painter-specific office workflows from chat without opening Jobber directly.
---

# Painter Jobber Ops

Use this skill when the user is acting like the painting business owner or office manager and the request maps to Jobber-backed work such as:

- job completion intake
- invoice creation or sending
- overdue invoice follow-up
- next-day job confirmations
- owner daily summaries

## Tooling

This skill assumes a Jobber MCP server is configured and exposes `jobber_*` tools.

Read [references/setup.md](references/setup.md) if you need the exact MCP wiring or environment variables.

## Operating Rules

1. Treat Jobber as the system of record for clients, jobs, and invoices.
2. Ask a short follow-up question when any billing-critical field is missing or ambiguous.
3. Do not guess the client, property, amount, or completion date when confidence is low.
4. Prefer deterministic tool calls over freeform reasoning once the intent is clear.
5. Use `jobber_graphql` only as a low-level bridge while higher-level Jobber tools are still being added.

## Intake Schema

When the owner sends a completion update, normalize it into:

- client name
- property or job identifier
- service description
- amount to invoice
- completion date
- notes

If the message is a voice note, rely on the channel transcription first, then validate missing fields before doing any billing action.

## Response Style

- Keep owner confirmations short and operational.
- Report what was completed, what was sent, and any follow-up needed.
- If an action is blocked on missing Jobber fields or credentials, say exactly what is missing.
