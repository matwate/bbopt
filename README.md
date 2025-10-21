# bbopt: Black-Box Optimization System

> I basically vibe coded this, I understand the general aspects but not the specifics, like explaining to you the general idea of the Optimizer algorithms but I have no idea on the precise line by line implementation details or how to make GRPC and stuff cuz this connects to the function we're optimizing via GRPC with batch requests and all that jazz. Don't ask me, this was for LP class, this is not even LP related but I can always flex a little bit.

A Go-based black-box optimization system with gRPC communication, multiple algorithms, and TUI interfaces for easy configuration and monitoring.

## Features

- **Multiple Algorithms**: Differential Evolution (DE), Particle Swarm Optimization (PSO), Simulated Annealing (SA)
- **gRPC Communication**: Decoupled solver and function evaluation via efficient batch requests
- **Dynamic Objectives**: Runtime-defined objective functions using Go code evaluation
- **TUI Interfaces**: Interactive TUIs for optimization monitoring and function editing
- **YAML Configuration**: Centralized config for algorithms, bounds, and parameters

## Architecture

- **Solver**: Runs optimization algorithms, sends candidate batches to function server
- **Function Server**: Evaluates objectives using dynamic Go code
- **TUIs**: 
  - `tui`: Configure and run optimizations with real-time progress
  - `editor`: Edit objective code, dimension, and bounds

## Quick Start

1. **Build**:
   ```bash
   go build -o solver cmd/solver/main.go
   go build -o function cmd/function/main.go
   go build -o tui cmd/tui/main.go
   go build -o editor cmd/editor/main.go
   ```

2. **Edit Objective** (optional):
   ```bash
   ./editor
   ```
   Edit the Go code for the objective function, dimension, and bounds. Save with Ctrl+S.

3. **Run Function Server**:
   ```bash
   ./function
   ```

4. **Run Optimization** (in another terminal):
   ```bash
   ./solver
   ```
   Or use the TUI:
   ```bash
   ./tui
   ```

## Configuration

Edit `config.yaml` or use the editor TUI:

- `algo`: Algorithm ("de", "pso", "sa")
- `dim`: Problem dimension
- `bounds`: List of [min, max] pairs
- `budget`: Max evaluations
- `batch`: Batch size
- `seed`: Random seed
- `maximize`: True for maximization
- `code`: Go code defining `func Objective(x []float64) float64`

Algorithm-specific params:
- DE: `f`, `cr`, `pop_size`
- PSO: `w`, `c1`, `c2`, `pop_size`
- SA: `t0`, `alpha`

## Usage

### Command-Line Solver
```bash
./solver --config config.yaml
```

### TUI Solver
```bash
./tui
```
Configure params, start optimization, view progress.

### Function Editor
```bash
./editor
```
Edit code, dim, bounds; saves to config.

### Function Server
```bash
./function --config config.yaml --port 50051
```

## Example

Default config optimizes the LP: minimize 2*x1 + 3*x2 + x3 + 4*x4 with bounds [0,10]^4.

Change `code` in config.yaml for custom objectives.

## Dependencies

- Go 1.21+
- gRPC
- Bubbletea (for TUIs)
- Yaegi (for code evaluation)

## License

MIT