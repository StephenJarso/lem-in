# Lem-in Project Architecture

## Overview

The **lem-in** project is a simulation and optimization program that models an ant farm as a graph.  
The goal is to move all ants from the `##start` room to the `##end` room in the minimum number of turns while respecting movement constraints.

This document defines the **architecture**, **module responsibilities**, and **data flow** to ensure clear ownership and clean implementation.

---

## High-Level Architecture
File Input
│
▼
Parser ──▶ Validation ──▶ Graph ──▶ Pathfinding ──▶ Simulation ──▶ Output

Each stage has **one responsibility** and passes structured data to the next stage.

---

## Module Breakdown

### 1. main.go (Orchestrator)

**Responsibilities**
- Handle command-line arguments
- Call modules in correct order
- Handle fatal errors
- Start the program flow

**Rules**
- No parsing logic
- No pathfinding logic
- No simulation logic

---

### 2. Parser Module

**Purpose**
Convert raw input text into structured data.

**Responsibilities**
- Read file line by line
- Ignore comments (`#`)
- Detect commands (`##start`, `##end`)
- Extract:
  - number of ants
  - rooms
  - links

**Output**
- Parsed farm structure or error

---

### 3. Validation Layer

**Purpose**
Ensure the input data is valid and safe to process.

**Validations**
- Ant count > 0
- Exactly one start and one end room
- No duplicate room names
- Valid room coordinates (int)
- No invalid room names (starting with `L` or `#`)
- Links connect existing rooms
- No duplicate tunnels
- No self-links

**Error Handling**
- On any failure, return:ERROR: invalid data format

---

### 4. Graph Module

**Purpose**
Represent the ant farm as a graph.

**Responsibilities**
- Convert rooms into nodes
- Convert tunnels into bidirectional edges
- Store adjacency lists

**Notes**
- No algorithm logic here
- No printing
- No simulation

---

### 5. Pathfinding Module

**Purpose**
Find the shortest path(s) from `##start` to `##end`.

**Responsibilities**
- Use BFS or equivalent algorithm
- Avoid cycles and infinite loops
- Return one or more valid paths

**Output**
- List of paths (each path is an ordered list of rooms)

**Rules**
- No ant movement
- No output printing

---

### 6. Ant Assignment Strategy

**Purpose**
Distribute ants across available paths to minimize total turns.

**Responsibilities**
- Decide how many ants go on each path
- Account for path length and congestion

**Note**
This logic may be merged with the pathfinding module for simplicity.

---

### 7. Simulation Engine

**Purpose**
Simulate ant movement turn by turn.

**Responsibilities**
- Track ant positions
- Enforce movement rules:
- One ant per room (except start/end)
- One tunnel use per turn
- One move per ant per turn
- Generate valid moves per turn

**Output**
- Ordered list of turns
- Each turn contains only ants that moved

---

### 8. Output Formatter

**Purpose**
Produce output exactly as specified.

**Responsibilities**
- Print:
- number of ants
- rooms
- links
- Print ant movements in correct format: Lx-room Lz-room


**Rules**
- Strict formatting
- No extra output

---

## Data Flow
Input File
↓
Parser
↓
Validation
↓
Graph
↓
Pathfinding
↓
Simulation
↓
Output


Data flows in **one direction only**.

---

## Dependency Rules

### Allowed
- Parser → Validation
- Validation → Graph
- Graph → Pathfinding
- Pathfinding → Simulation
- Simulation → Output

### Not Allowed
- Simulation calling Parser
- Pathfinding printing output
- Parser knowing about ant movement
- Circular dependencies

---

## Suggested Folder Structure
.
├── architecture.md
├── cmd
│   └── lem-in
│       └── main.go
├── go.mod
├── internal
│   ├── app
│   │   └── app.go
│   ├── domain
│   │   ├── ant.go
│   │   ├── graph.go
│   │   └── room.go
│   ├── errors
│   │   └── errors.go
│   ├── output
│   │   └── printer.go
│   ├── parser
│   │   ├── parser.go
│   │   └── validation.go
│   ├── simulation
│   │   ├── engine.go
│   │   └── scheduler.go
│   └── solver
│       ├── bfs.go
│       ├── optimizer.go
│       └── paths.go
├── README.md
└── tree.txt

11 directories, 18 files

---

## Team Ownership

- **Parser & Validation**: Member 1
- **Graph & Pathfinding**: Member 2
- **Simulation & Output**: Member 3
- **Integration & Reviews**: Group Lead

---

## Architecture Principles

- One module = one responsibility
- No global shared state
- Errors propagate upward
- Modules are independently testable
- Correctness before optimization

---

## Next Steps

1. Freeze data structures
2. Agree on function signatures
3. Assign modules
4. Begin implementation

---