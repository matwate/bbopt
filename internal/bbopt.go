// Package opt provides interfaces and utilities for black-box optimization.
// The core abstraction is the Optimizer interface, which allows plugging in
// different algorithms (e.g., DE, PSO) seamlessly. Optimizers only see scalar
// objective values and variable bounds; no gradients or constraints.
//
// Key concepts:
// - Ask/Tell pattern: Ask for candidates, evaluate them externally, Tell the results.
// - Bounds: Enforced by clamping/reflecting before sending to evaluator.
// - Determinism: Seed controls all randomness for reproducibility.
// - Batching: Optimizers can request multiple candidates at once for efficiency.
//
// Usage: Implement Optimizer for new algorithms, then use with an Evaluator client.
package algo

import (
	"context"
	"math"
)

// Vector represents a point in R^n.
type Vector []float64

// Bounds define the search space: [l[i], u[i]] for each dimension i.
type Bounds struct {
	L, U []float64 // Lower and upper bounds per dimension.
}

// Clamp reflects or clamps a vector into bounds.
// Strategy: "clamp" sets to bounds, "reflect" bounces off bounds.
func (b Bounds) Clamp(x Vector, strategy string) Vector {
	y := make(Vector, len(x))
	for i := range x {
		switch strategy {
		case "reflect":
			// Reflect: if out, bounce back.
			if x[i] < b.L[i] {
				y[i] = 2*b.L[i] - x[i]
			} else if x[i] > b.U[i] {
				y[i] = 2*b.U[i] - x[i]
			} else {
				y[i] = x[i]
			}
		default: // "clamp"
			y[i] = math.Max(b.L[i], math.Min(b.U[i], x[i]))
		}
	}
	return y
}

// Optimizer defines the interface for black-box optimization algorithms.
// Implementations should be stateless except for internal state updated via Tell.
// Ask/Tell allows batching and external evaluation.
type Optimizer interface {
	// Init initializes the optimizer with problem dimensions, bounds, and seed.
	// Seed ensures deterministic behavior for reproducibility.
	Init(dim int, bounds Bounds, seed int64)

	// Ask requests up to n candidate vectors to evaluate.
	// Returns fewer if the algorithm is done or has limited suggestions.
	Ask(n int) []Vector

	// Tell provides the objective values for the last Ask's candidates.
	// f must align with the vectors from the last Ask; NaN/Inf treated as +Inf.
	Tell(f []float64)

	// Best returns the best candidate and its objective found so far.
	// Returns nil, +Inf if no evaluations yet.
	Best() (Vector, float64)

	// Done checks if the optimizer has converged or exhausted its budget.
	Done() bool
}

// Evaluator defines how to evaluate candidates externally (e.g., via gRPC).
// Implementations handle communication with the function server.
type Evaluator interface {
	// Eval sends candidates to the function server and returns costs.
	// Handles batching, retries, and status mapping (invalid -> +Inf).
	Eval(ctx context.Context, X []Vector) ([]float64, error)
}
