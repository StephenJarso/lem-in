#!/bin/bash


echo "🚀 Creating professional Go project structure..."

mkdir -p cmd/lem-in
mkdir -p internal/app
mkdir -p internal/domain
mkdir -p internal/parser
mkdir -p internal/solver
mkdir -p internal/simulation
mkdir -p internal/output
mkdir -p internal/errors
mkdir -p pkg
mkdir -p testdata/valid
mkdir -p testdata/invalid

# Entry point
touch /cmd/lem-in/main.go

# Core layers
touch internal/app/app.go

touch internal/domain/room.go
touch internal/domain/ant.go
touch internal/domain/graph.go

touch internal/parser/parser.go
touch internal/parser/validation.go

touch internal/solver/bfs.go
touch internal/solver/paths.go
touch internal/solver/optimizer.go

touch internal/simulation/engine.go
touch internal/simulation/scheduler.go

touch internal/output/printer.go
touch internal/errors/errors.go

touch README.md
touch .gitignore

cd  || exit
go mod init lem-in

echo "✅ Done. Professional structure ready."