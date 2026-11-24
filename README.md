# Alien Dictionary

> NeetCode 150 · Advanced Graphs · Blind 75 — each adjacent word pair's first differing letter is one precedence edge; topological sort rebuilds the alphabet, with two distinct impossibility modes. Go, stdlib only, tested.

## Problem

Words sorted by an unknown alphabet; recover a consistent letter order, or "" if none exists. The classic "model the problem as a graph" interview finale.

## Approach

Only *adjacent* words carry information, and each pair yields exactly one fact: at the first differing position, the first word's letter precedes the second's — one directed edge. Everything after that difference is noise. Two failure modes need separating: a **cycle** (contradictory facts, caught by Kahn's count falling short, as in dsa-158) and the sneaky **prefix violation** — "abc" sorted before "ab" is impossible in every alphabet and produces no edge at all, so it must be rejected during pair-scanning, not left for the topo sort. Kahn's with a sorted ready-pool makes the (generally non-unique) answer deterministic; a property test verifies the returned order actually sorts the input.

**Complexity:** O(total characters + alphabet²) time.

## Visual walkthrough

Read the picture top to bottom — each numbered frame is one moment of the algorithm
running on this repo's test example.

![Step-by-step visual walkthrough](viz.svg)

## Run

    go test ./...   # verify
    go run .        # demo

---

Part of a 275-repo DSA series in Go — Striver's SDE Sheet (dsa-001–191) plus the NeetCode 150 / Blind 75 additions (dsa-192–275), stdlib only, every solution tested. Browse: [`dsa-*` repos](https://github.com/Sreenivas-Sadhu-Prabhakara?tab=repositories&q=dsa-&type=source).
