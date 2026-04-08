# Lem-in

**Authors:** Elomito, Odingaval, Aloduor, Sjarso  

---

## Project Overview

**Lem-in** Lem-in is a Go-based program that simulates an ant colony moving through a network of rooms and tunnels.

The objective is to move all ants from the start room (##start) to the end room (##end) in the minimum number of turns, while respecting strict movement rules.

This project demonstrates concepts in:

- Graph theory
- Pathfinding algorithms
- Simulation systems
- Input parsing and validation


This project includes:

- **File parsing** – Read a `.txt` map file with rooms, coordinates, and connections.  
- **Validation** – Ensure the map is correct, connected, and free of errors like duplicate coordinates.  
- **Pathfinding** – Compute multiple paths using BFS and optimize ant distribution.  
- **Turn-based simulation** – Move ants along paths without collisions in the terminal.  

---

## Features

1. **File Parsing** – Reads a .txt file describing:

- Number of ants
- Rooms with coordinates
- Links (tunnels) between rooms
- Start and end rooms

2. **Validation** – Ensures the input is correct and safe to process:

- Valid number of ants
- Exactly one start and one end room
- No duplicate coordinates
- No invalid room formats
- No self-links or duplicate links
- A valid path exists between start and end

3. **Graph Representation** 
   The ant farm is modeled as a graph:

- Rooms → Nodes
- Links → Edges

This allows efficient traversal and pathfinding.

4. **Pathfinding & Optimization** 
- Uses Breadth-First Search (BFS) to find shortest paths
- Supports multiple paths using flow-based logic
- Distributes ants across paths to minimize total turns  
     
5. **Simulation Engine**
- Moves ants turn by turn
- Ensures:
One ant per room (except start/end)
One move per turn
No collisions
- Outputs only ants that moved in each turn

6. **Terminal Output**
Displays:

- Original input file
- Ant movements in the format:

L1-room L2-room L3-room
Each line represents one turn.

## Project Structure
```
├── cmd/main.go
├── internal/
│   ├── domain/
│   │   ├── graph.go
│   │   ├── room.go
│   │   └── ant.go
│   ├── parser/
│   │   ├── parser.go
│   │   └── validation.go
│   ├── solver/
│   │   ├── bfs.go
│   │   ├── paths.go
│   │   └── optimizer.go
│   ├── simulation/
│   │   ├── engine.go
│   │   └── scheduler.go
│   └── output/
├── test.txt
├── go.mod
└── README.md
```

## Usage

Run the program with:

```
go run cmd/main.go test.txt
```

## Constraints
- One ant per room (except start and end)
- One move per ant per turn
- Rooms must have unique names and coordinates
- No duplicate or invalid links

 