// Package algo provides optimization algorithms.
// PSOptimizer implements Particle Swarm Optimization.
package algo

import (
	"math"
	"math/rand"
)

// Particle represents a PSO particle.
type Particle struct {
	X      Vector  // Position
	V      Vector  // Velocity
	Pbest  Vector  // Personal best position
	PbestF float64 // Personal best fitness
}

// PSOptimizer implements PSO.
type PSOptimizer struct {
	Dim       int
	Bounds    Bounds
	Seed      int64
	Rng       *rand.Rand
	BestX     Vector
	BestF     float64
	NP        int     // Population size
	W         float64 // Inertia weight
	C1        float64 // Cognitive coefficient
	C2        float64 // Social coefficient
	Particles []Particle
}

// Init initializes the PSO optimizer.
func (pso *PSOptimizer) Init(dim int, bounds Bounds, seed int64) {
	pso.Dim = dim
	pso.Bounds = bounds
	pso.Seed = seed
	pso.Rng = rand.New(rand.NewSource(seed))
	pso.BestF = math.Inf(1)
	if pso.NP == 0 {
		pso.NP = 10 * dim
	}
	pso.Particles = make([]Particle, pso.NP)
	for i := 0; i < pso.NP; i++ {
		p := &pso.Particles[i]
		p.X = make(Vector, dim)
		p.V = make(Vector, dim)
		p.Pbest = make(Vector, dim)
		p.PbestF = math.Inf(1)
		for j := 0; j < dim; j++ {
			p.X[j] = bounds.L[j] + pso.Rng.Float64()*(bounds.U[j]-bounds.L[j])
			p.V[j] = 0 // Initial velocity 0
		}
		copy(p.Pbest, p.X)
	}
}

// Ask returns current particle positions.
func (pso *PSOptimizer) Ask(n int) []Vector {
	X := make([]Vector, pso.NP)
	for i := 0; i < pso.NP; i++ {
		X[i] = make(Vector, pso.Dim)
		copy(X[i], pso.Particles[i].X)
	}
	return X
}

// Tell updates particles based on fitness.
func (pso *PSOptimizer) Tell(f []float64) {
	// Update personal bests
	for i := 0; i < pso.NP; i++ {
		if f[i] < pso.Particles[i].PbestF {
			pso.Particles[i].PbestF = f[i]
			copy(pso.Particles[i].Pbest, pso.Particles[i].X)
		}
	}
	// Update global best
	for i := 0; i < pso.NP; i++ {
		if f[i] < pso.BestF {
			pso.BestF = f[i]
			pso.BestX = make(Vector, pso.Dim)
			copy(pso.BestX, pso.Particles[i].X)
		}
	}
	// Update velocities and positions
	for i := 0; i < pso.NP; i++ {
		p := &pso.Particles[i]
		for j := 0; j < pso.Dim; j++ {
			r1 := pso.Rng.Float64()
			r2 := pso.Rng.Float64()
			p.V[j] = pso.W*p.V[j] + pso.C1*r1*(p.Pbest[j]-p.X[j]) + pso.C2*r2*(pso.BestX[j]-p.X[j])
			p.X[j] += p.V[j]
			// Clamp to bounds
			if p.X[j] < pso.Bounds.L[j] {
				p.X[j] = pso.Bounds.L[j]
				p.V[j] = 0 // Stop
			} else if p.X[j] > pso.Bounds.U[j] {
				p.X[j] = pso.Bounds.U[j]
				p.V[j] = 0
			}
		}
	}
}

// Best returns the best solution found.
func (pso *PSOptimizer) Best() (Vector, float64) {
	return pso.BestX, pso.BestF
}

// Done checks if optimization is complete.
func (pso *PSOptimizer) Done() bool {
	return false // Never done; rely on budget
}
