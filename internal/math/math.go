package math

import "math"

// обычное решето
func SimpleSieve(limit int) []int {
	isNotPrime := make([]bool, limit+1) // <-- with big range == big allocation, MAX_RANGE_SIZE control this case

	for i := 0; i < 2; i++ {
		isNotPrime[i] = true
	}

	for i := 2; i*i <= limit; i++ {
		if !isNotPrime[i] {
			for j := i * i; j <= limit; j += i {
				isNotPrime[j] = false
			}
		}
	}

	var primes []int
	for i := 2; i <= limit; i++ {
		if !isNotPrime[i] {
			primes = append(primes, i)
		}
	}

	return primes
}

// сегментированное решето для [L, R]
func SegmentedSieve(L, R int, next func(int) bool, isSkip func() bool, anotherCompleted func()) {
	limit := int(math.Sqrt(float64(R)))
	primes := SimpleSieve(limit)

	isNotPrime := make([]bool, R-L+1)

	for _, p := range primes {
		if isSkip() {
			return
		}

		start := max(p*p, ((L+p-1)/p)*p)
		for j := start; j <= R; j += p {
			isNotPrime[j-L] = true
		}
	}

	for i := 0; i <= R-L; i++ {
		if !isNotPrime[i] && (i+L) > 1 {
			if !next(i + L) {
				return
			}
		}

		anotherCompleted()
	}
}
