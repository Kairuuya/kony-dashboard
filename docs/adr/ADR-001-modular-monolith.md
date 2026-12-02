# ADR-001: Use a Modular Monolith for the Initial Application

- **Status:** Proposed
- **Date:** 2026-11-29

## Context

The first application is an internal production dashboard with a small set of related capabilities: authentication, Excel import, production-order browsing, analytics, and reports. There is no demonstrated need for independent service scaling or a distributed event architecture.

## Decision

Build one Go codebase with internal modules and two process entry points (`api` and `worker`). Build the web frontend separately. Use PostgreSQL as the shared system of record.

## Consequences

- One codebase and one deployment pipeline reduce initial operational overhead.
- API and worker can scale independently as containers without splitting domain code into microservices.
- Module boundaries must be enforced through package ownership and interfaces.
- A future service extraction remains possible if actual scaling or ownership needs justify it.
