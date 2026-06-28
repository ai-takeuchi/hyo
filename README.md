# HYO - Hyper Yield Operator

Precise tabular computation.

Embedded decimal spreadsheet engine.

HYO is a general-purpose dataflow computation engine built around a **table-oriented execution model**.

It is not just a spreadsheet.

It is a programmable **table engine** that can be embedded into applications, pipelines, generators, and static processors.

---

## Features

* decimal arithmetic
* expression parser
* dependency graph evaluation
* range expansion (`A1:B10`)
* abstract source interface

---

## Concept

HYO treats tabular structures as a universal computation model.

This makes it useful for far more than spreadsheets:

* structured documents
* CSV transformations
* stream filtering
* static document generation
* HTML templating
* embedded calculations

A table is both:

* data storage
* execution graph

This enables precise, deterministic computation over arbitrary structured inputs.

---

## Architecture

HYO consists of:

### `formula`

Expression parser and evaluator.

Features:

* AST parser
* dependency resolution
* range expansion
* decimal-safe evaluation
* source abstraction

---

### `tir`

Table IR (Intermediate Representation).

A normalized internal representation for:

* CSV
* JSON
* HTML
* Markdown

Allows conversion, validation, normalization, and execution.

---

## CLI Usage

HYO works as a stdin/stdout processor.

---

### 1. Markdown table processor

```bash
cat report.md | hyo
```

Embedded formulas:

```markdown
| price | qty | total  |
|-------|-----|--------|
| 120   | 3   | =A2*B2 |
```

Output:

```markdown
| price | qty | total |
|-------|-----|-------|
| 120   | 3   | 360   |
```

---

### 2. CSV calculator

```bash
cat sales.csv | hyo
```

Evaluate formulas directly in CSV streams.

---

### 3. Filter language

```bash
ps aux | hyo
```

Column reference:

```text
SUM(CPU)
AVG(MEM)
```

Useful for ad-hoc structured stream analysis.

---

### 4. Template engine

HTML:

```html
<td>=SUM(A1:A10)</td>
```

Evaluate inline expressions during rendering.

---

### 5. Build-time static computation

Generate computed documents:

```bash
hyo README.md > README.out.md
```

Useful for:

* documentation generation
* static sites
* reports
* reproducible builds

---

## Embedding

Use HYO as a Go package:

```go
import "github.com/yourname/hyo/formula"
import "github.com/yourname/hyo/tir"
```

This allows integration into:

* web apps
* report generators
* ETL pipelines
* static builders
* DSL engines

---

## Philosophy

HYO is designed around:

* precision over approximation
* explicit dependencies
* deterministic execution
* composable table structures
* universal dataflow semantics

---

## License

MIT
