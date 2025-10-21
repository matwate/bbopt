// Package opt provides optimization algorithms.
// DEOptimizer implements Differential Evolution.
package algo

import (
	"math"
	"math/rand"
)

// DEOptimizer implements Differential Evolution as per Wikipedia.
// Initializes population randomly, then iteratively generates mutants via DE/rand/1/bin,
// evaluates them, and selects better or equal fitness agents.
type DEOptimizer struct {
	Dim     int
	Bounds  Bounds
	Seed    int64
	Rng     *rand.Rand
	BestX   Vector
	BestF   float64
	NP      int       // Population size
	F       float64   // Differential weight
	CR      float64   // Crossover probability
	Agents  []Vector  // Population
	PopF    []float64 // Fitness of population
	First   bool      // First generation flag
	LastX   []Vector  // Last asked candidates
	LastIdx []int     // Indices of agents for lastX
}

// Init initializes the DE optimizer.
func (de *DEOptimizer) Init(dim int, bounds Bounds, seed int64) {
	de.Dim = dim
	de.Bounds = bounds
	de.Seed = seed
	de.Rng = rand.New(rand.NewSource(seed))
	de.BestF = math.Inf(1)
	if de.NP == 0 {
		de.NP = 10 * dim
	}
	de.Agents = make([]Vector, de.NP)
	de.PopF = make([]float64, de.NP)
	for i := range de.PopF {
		de.PopF[i] = math.Inf(1)
	}
	for i := 0; i < de.NP; i++ {
		vec := make(Vector, dim)
		for j := 0; j < dim; j++ {
			vec[j] = bounds.L[j] + de.Rng.Float64()*(bounds.U[j]-bounds.L[j])
		}
		de.Agents[i] = vec
	}
	de.First = true
}

// Ask requests candidates to evaluate.
func (de *DEOptimizer) Ask(n int) []Vector {
	if de.First {
		de.First = false
		de.LastX = make([]Vector, de.NP)
		for i := 0; i < de.NP; i++ {
			de.LastX[i] = make(Vector, de.Dim)
			copy(de.LastX[i], de.Agents[i])
		}
		de.LastIdx = make([]int, de.NP)
		for i := 0; i < de.NP; i++ {
			de.LastIdx[i] = i
		}
		return de.LastX
	} else {
		// Generate mutants for each agent
		de.LastX = make([]Vector, de.NP)
		de.LastIdx = make([]int, de.NP)
		for i := 0; i < de.NP; i++ {
			a, b, c := de.pickDistinct(i)
			R := de.Rng.Intn(de.Dim)
			y := make(Vector, de.Dim)
			for j := 0; j < de.Dim; j++ {
				ri := de.Rng.Float64()
				if ri < de.CR || j == R {
					y[j] = de.Agents[a][j] + de.F*(de.Agents[b][j]-de.Agents[c][j])
				} else {
					y[j] = de.Agents[i][j]
				}
			}
			de.LastX[i] = y
			de.LastIdx[i] = i
		}
		return de.LastX
	}
}

// Tell provides fitness for the last Ask.
func (de *DEOptimizer) Tell(f []float64) {
	for i, idx := range de.LastIdx {
		if f[i] <= de.PopF[idx] {
			de.PopF[idx] = f[i]
			copy(de.Agents[idx], de.LastX[i])
			if f[i] < de.BestF {
				de.BestF = f[i]
				de.BestX = make(Vector, de.Dim)
				copy(de.BestX, de.LastX[i])
			}
		}
	}
}

// Best returns the best solution found.
func (de *DEOptimizer) Best() (Vector, float64) {
	return de.BestX, de.BestF
}

// Done checks if optimization is complete.
func (de *DEOptimizer) Done() bool {
	return false // Never done; rely on budget
}

// pickDistinct picks three distinct indices not equal to except.
func (de *DEOptimizer) pickDistinct(except int) (int, int, int) {
	a := de.randIdx(except)
	b := de.randIdx(except, a)
	c := de.randIdx(except, a, b)
	return a, b, c
}

// randIdx picks a random index not in except.
func (de *DEOptimizer) randIdx(except ...int) int {
	for {
		idx := de.Rng.Intn(de.NP)
		ok := true
		for _, e := range except {
			if idx == e {
				ok = false
				break
			}
		}
		if ok {
			return idx
		}
	}
}
