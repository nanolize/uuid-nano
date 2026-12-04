# uuid-nano

[![nanolized by nanolize](https://img.shields.io/badge/nanolized_by-nanolize-76B900?style=flat&labelColor=050607)](https://nanolize.github.io/nanolize-project-page/)
[![Upstream](https://img.shields.io/badge/upstream-google%2Fuuid%402d3c2a9c-050607?style=flat&labelColor=16181B)](https://github.com/google/uuid/tree/2d3c2a9cc518326daf99a383f07c4d3c44317e4d)
[![Source Tokens](https://img.shields.io/badge/source_tokens-%E2%88%9262.0%25-76B900?style=flat&labelColor=050607)](#2-size--scope-breakdown)
[![Behavior Checks](https://img.shields.io/badge/behavior_checks-53%2F53_pass-76B900?style=flat&labelColor=050607)](#3-verification--benchmarks)
[![License](https://img.shields.io/badge/license-BSD--3--Clause-4C7614?style=flat&labelColor=050607)](LICENSE)
[![Verification Demo](https://img.shields.io/badge/demo-verification_report-76B900?style=flat&labelColor=050607)](https://nanolize.github.io/nanolize-project-page/results/uuid/)

A [*nanolize*](https://nanolize.github.io/nanolize-project-page/) rewrite of [`google/uuid`](https://github.com/google/uuid/tree/2d3c2a9cc518326daf99a383f07c4d3c44317e4d) at commit `2d3c2a9c` — **62.0% fewer source tokens** (**−63.2%** source & config), consolidating `16` Go source files into `6` while keeping all **15 / 15 capabilities** and passing all **53 / 53 frozen behavior checks** and **2 / 2 installation checks**.

> The original upstream README is preserved in [`README.md`](README.md). To inspect the exact rewrite diff against the upstream snapshot, run `git diff 9ac18226 e8e95474` (the upstream snapshot and the rewrite, the first two commits of this repository).

---

## 1. Nanolization Summary

| Field | Value |
|---|---|
| **Upstream Repository** | [`google/uuid`](https://github.com/google/uuid) |
| **Base Commit** | [`2d3c2a9cc518326daf99a383f07c4d3c44317e4d`](https://github.com/google/uuid/tree/2d3c2a9cc518326daf99a383f07c4d3c44317e4d) (`2d3c2a9c`) |
| **License** | BSD 3-Clause License ([`LICENSE`](LICENSE)) |
| **Domain / Language** | RFC 4122 / RFC 9562 UUID generation & parsing · Go |
| **Scope** | `all` — **15 / 15** capabilities retained & verified (`0` dropped) |
| **Source-Only Size** | `11,600 → 4,404` tokens (**−62.0%**, 37.97% retained) · `1,391 → 665` lines (**−52.2%**) · `16 → 6` files |
| **Source & Config Size (job-reported)** | `11,953 → 4,404` tokens (**−63.2%**, 36.84% retained) |
| **Kept Verbatim** | `0` source files (`0` tokens carried) |
| **Behavior Checks** | **53 / 53 passed** (`769` test cases; `26` designed test files + `14` scenario files = `40` files under `tests/nanolize_contracts/`) |
| **Installation Checks** | **2 / 2 passed** (`go build`, `go vet` / package import) |
| **Performance Criteria** | Not measured (`performance=off`) |
| **Run Status** | `succeeded` (no gaps; see [Section 4](#4-verification-scope--known-gaps)) |
| **Harness & Agent** | *nanolize* (`main@e79de5dd`, v0.8.0) · Claude Fable 5.2 (`effort=high`, `scope=all`, `unattended=on`, `pair=on`, `parallel=on`, `untested=rewrite`) · `2026-12-02` |
| **Interactive Demo** | [nanolize.github.io/nanolize-project-page/results/uuid/](https://nanolize.github.io/nanolize-project-page/results/uuid/) |

---

## 2. Size & Scope Breakdown

Measured across source and configuration files (excluding tests; tiktoken `cl100k_base`):

| Category | Files (Orig → Nano) | Lines (Orig → Nano) | Tokens (Orig → Nano) | Token Change |
|---|---:|---:|---:|---:|
| **Rewritten Go source** | 16 → 6 | 1,391 → 665 | 11,600 → 4,404 | **−62.0%** |
| **Total (source & config, excl. tests)** | — | — | 11,953 → 4,404 | **−63.2%** |
| **Kept verbatim** | 0 → 0 | 0 → 0 | 0 → 0 | 0.0% |

- `16` upstream non-test Go source files were consolidated into `6` clean files: `uuid.go`, `encoding.go`, `generate.go`, `time.go`, `node_js.go`, and `node_net.go` (merging `dce.go`, `doc.go`, `hash.go`, `marshal.go`, `node.go`, `null.go`, `sql.go`, `util.go`, `version1.go`, `version4.go`, `version6.go`, and `version7.go`).

---

## 3. Verification & Benchmarks

### 3.1 Run Verification Summary

| Verification Track | Result | Notes |
|---|---|---|
| **Frozen behavior checks** | **53 / 53 pass** | `769` test cases (`26` designed test files + `14` scenario files with `301` cases under `tests/nanolize_contracts/`) |
| **Installation checks** | **2 / 2 pass** | Go module builds and compiles cleanly |
| **Performance criteria** | Not measured | `performance=off` for the 2026-12-02 benchmark batch |

### 3.2 Project-Page Demo Reference

- The interactive project-page demo at [nanolize.github.io/nanolize-project-page/results/uuid/](https://nanolize.github.io/nanolize-project-page/results/uuid/) verifies **6 / 6 byte-identical** outputs (name-based v3/v5/v8, multi-format parsing, refused inputs, seeded v4 & rand pool, v1/v6/v7, and text/binary/JSON/SQL marshaling) on the code of this repository against base commit `2d3c2a9c`, and times six Go benchmarks: five run at `0.98×`–`1.00×` of the original's speed, `Parse` at `0.64×` (`32.6` vs `20.8` ns).

---

## 4. Verification Scope & Known Gaps

*nanolize* reports verification outcomes and boundaries explicitly rather than claiming complete equivalence:

- **Run status**: `succeeded` (`0` recorded gaps; all `15 / 15` capabilities verified).
- **Upstream skipped test**: `1` upstream test case skips itself by design on both original and nano trees.
- **No performance checks**: Run executed with `performance=off`.
- **Advisory size target**: Met (`36.84%` retained vs 50% target).

---

## 5. Quick Start

### Installation

Requires Go (tested with Go 1.26+).

```bash
git clone https://github.com/nanolize/uuid-nano.git
cd uuid-nano

go build ./...
```

### Basic Usage

```go
package main

import (
    "fmt"
    "github.com/google/uuid"
)

func main() {
    id := uuid.New()
    fmt.Println(id, id.Version(), id.Variant())
    v7, _ := uuid.NewV7()
    fmt.Println(v7, v7.Version())
}
```

### Running Tests

```bash
# Run all package and nanolize contract tests
go test -v ./...
```

---

## 6. Repository Layout & Differences from Upstream

### Layout

- `uuid.go`, `encoding.go`, `generate.go`, `time.go`, `node_js.go`, `node_net.go` — Rewritten Go UUID package (all versions v1–v8, parsing, marshaling, SQL `NullUUID`, node ID & clock sequence)
- `*_test.go` — Upstream Go unit tests (`uuid_test.go`, `json_test.go`, `null_test.go`, `seq_test.go`, `sql_test.go`, `time_test.go`, `version6_test.go`)
- `tests/nanolize_contracts/` — `40` frozen Go contract & scenario test files
- `go.mod` — Go module manifest (`module github.com/google/uuid`)

### Key Differences from Upstream (`2d3c2a9c`)

- **Consolidated modules**: `16` source files were restructured into `6` (`uuid.go`, `encoding.go`, `generate.go`, `time.go`, `node_js.go`, `node_net.go`), cutting `52.2%` of source lines and `62.0%` of source tokens while preserving the full exported Go API.
- **Non-functional repo files trimmed**: `.github/`, `CHANGELOG.md`, `CONTRIBUTING.md`, and `CONTRIBUTORS` were removed during nanolization.
- **Preserved documentation**: Upstream [`README.md`](README.md) is kept at the repository root with a top notice linking here, and [`LICENSE`](LICENSE) is preserved verbatim.
- **Inspecting exact changes**: Commit 1 (`9ac18226`) is the unmodified upstream snapshot at `2d3c2a9c`; Commit 2 (`e8e95474`) applies the nanolized rewrite and documentation. Later commits change this document only.

---

## 7. About *nanolize*, License & Citation

[*nanolize*](https://nanolize.github.io/nanolize-project-page/) rewrites a repository from scratch into a nano one — cutting code tokens while preserving selected behaviors under frozen verification.

- **Project Page**: [nanolize.github.io/nanolize-project-page/](https://nanolize.github.io/nanolize-project-page/)
- **Documentation**: [ggeeyyi.github.io/nanolize-docs/](https://ggeeyyi.github.io/nanolize-docs/)
- **Organization**: [github.com/nanolize](https://github.com/nanolize)

### License & Attribution

This repository is a derivative work of [google/uuid](https://github.com/google/uuid) and remains licensed under the **BSD 3-Clause License** (see [`LICENSE`](LICENSE)). All original copyrights belong to Google Inc.

### Citation

```bibtex
@misc{google_uuid,
  title        = {google/uuid: Go package for UUIDs based on RFC 4122 and DCE 1.1},
  author       = {{Google Inc.}},
  howpublished = {\url{https://github.com/google/uuid}},
  year         = {2014}
}

@techreport{nanolize2026,
  title  = {nanolize Code with Agents},
  author = {{nanolize Contributors}},
  year   = {2026}
}
```
