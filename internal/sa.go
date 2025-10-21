// Package algo provides optimization algorithms.
// SAOptimizer implements Simulated Annealing.
package algo

import (
	"math"
	"math/rand"
)

// SAOptimizer implements Simulated Annealing.
type SAOptimizer struct {
	Dim      int
	Bounds   Bounds
	Seed     int64
	Rng      *rand.Rand
	Current  Vector
	CurrentF float64
	T        float64  // Current temperature
	T0       float64  // Initial temperature
	Alpha    float64  // Cooling rate
	K        int      // Iteration count
	LastX    []Vector // Last asked candidates
}

// Init initializes the SA optimizer.
func (sa *SAOptimizer) Init(dim int, bounds Bounds, seed int64) {
	sa.Dim = dim
	sa.Bounds = bounds
	sa.Seed = seed
	sa.Rng = rand.New(rand.NewSource(seed))
	sa.Current = make(Vector, dim)
	sa.CurrentF = math.Inf(1)
	for j := 0; j < dim; j++ {
		sa.Current[j] = bounds.L[j] + sa.Rng.Float64()*(bounds.U[j]-bounds.L[j])
	}
	sa.T = sa.T0
	sa.K = 0
}

// Ask generates n neighbor candidates by perturbing the current solution.
func (sa *SAOptimizer) Ask(n int) []Vector {
	X := make([]Vector, n)
	for i := 0; i < n; i++ {
		x := make(Vector, sa.Dim)
		for j := 0; j < sa.Dim; j++ {
			// Gaussian perturbation
			pert := sa.Rng.NormFloat64() * 0.1 * (sa.Bounds.U[j] - sa.Bounds.L[j])
			x[j] = sa.Current[j] + pert
			// Clamp to bounds
			if x[j] < sa.Bounds.L[j] {
				x[j] = sa.Bounds.L[j]
			} else if x[j] > sa.Bounds.U[j] {
				x[j] = sa.Bounds.U[j]
			}
		}
		X[i] = x
	}
	sa.LastX = X
	return X
}

// Tell updates the current solution based on the fitness of candidates.
func (sa *SAOptimizer) Tell(f []float64) {
	// Find the best candidate
	bestIdx := 0
	bestF := f[0]
	for i := 1; i < len(f); i++ {
		if f[i] < bestF {
			bestF = f[i]
			bestIdx = i
		}
	}
	// Accept if better or with probability
	delta := bestF - sa.CurrentF
	if delta < 0 || sa.Rng.Float64() < math.Exp(-delta/sa.T) {
		sa.Current = make(Vector, sa.Dim)
		copy(sa.Current, sa.LastX[bestIdx])
		sa.CurrentF = bestF
	}
	// Cool down
	sa.T *= sa.Alpha
	sa.K++
}

// Best returns the best solution found.
func (sa *SAOptimizer) Best() (Vector, float64) {
	return sa.Current, sa.CurrentF
}

// Done checks if optimization is complete.
func (sa *SAOptimizer) Done() bool {
	return false // Never done; rely on budget
}
