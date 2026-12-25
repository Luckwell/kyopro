package lib

import "math"

// O(logmod) for getting power of a
func PowMod(a, b, mod int) int {
	if mod == 0 {
		mod = math.MaxInt
	}
	ret := 1
	power := (a%mod + mod) % mod
	if b < 0 {
		var x, y int
		_ = Extgcd(power, mod, &x, &y)
		return PowMod(x, -b, mod)
	}
	for b > 0 {
		if b&1 != 0 {
			ret *= power
			ret %= mod
		}
		power *= power
		power %= mod
		b >>= 1
	}
	return ret
}

func Extgcd(a, b int, x, y *int) int {
	if b == 0 {
		*x = 1
		*y = 0
		return a
	}
	d := Extgcd(b, a%b, y, x)
	*y -= (a / b) * (*x)
	return d
}

// O(NloglogN) for getting list of bool if the number is prime
func Sieve(N int) []bool {
	ret := make([]bool, N+1)
	if N < 2 {
		return ret
	}
	for i := 2; i < N+1; i++ {
		ret[i] = true
	}
	for i := 2; i*i <= N; i++ {
		if ret[i] {
			for j := i * i; j <= N; j += i {
				ret[j] = false
			}
		}
	}
	return ret
}

// O(NloglogN) for getting list of prime numbers
func Primes(N int) []int {
	isPrime := Sieve(N)
	var ret []int
	for i := 2; i <= N; i++ {
		if isPrime[i] {
			ret = append(ret, i)
		}
	}
	return ret
}

// O(log(max(a,b))) for getting gcd of a and b
func Gcd(a, b int) int {
	if a < b {
		a, b = b, a
	}
	if a%b == 0 {
		return b
	}
	return Gcd(b, a%b)
}

// O(log(max(a,b))) for getting lcm of a and b
func Lcm(a, b int) int {
	return a / Gcd(a, b) * b
}

type Modulos struct {
	facts, invfacts []int
	mod             int
}

func NewModulos(mod int) *Modulos {
	return &Modulos{
		make([]int, 0), make([]int, 0),
		mod,
	}
}

func (m *Modulos) ensure(n int) {
	if len(m.facts) <= n {
		s := len(m.facts)
		if cap(m.facts) <= n {
			oldf := m.facts
			oldi := m.invfacts
			m.facts = make([]int, n+1, max(2*cap(m.facts), n+1))
			m.invfacts = make([]int, n+1, cap(m.facts))
			copy(m.facts, oldf)
			copy(m.invfacts, oldi)
		}
		for i := s; i < n+1; i++ {
			if len(m.facts) <= i {
				m.facts = append(m.facts, 0)
				m.invfacts = append(m.invfacts, 0)
			}
			if i == 0 {
				m.facts[i] = 1
			} else {
				m.facts[i] = m.facts[i-1] * (i % m.mod) % m.mod
			}
		}
		m.invfacts[len(m.facts)-1] = PowMod(m.facts[len(m.facts)-1], -1, m.mod)
		for i := len(m.invfacts) - 2; i >= s; i-- {
			m.invfacts[i] = m.invfacts[i+1] * ((i + 1) % m.mod) % m.mod
		}
	}
}

func (m *Modulos) GetFact(n int) int {
	m.ensure(n)
	return m.facts[n]
}

func (m *Modulos) GetInvFact(n int) int {
	m.ensure(n)
	return m.invfacts[n]
}

func (m *Modulos) GetBinom(n, k int) int {
	m.ensure(n)
	return m.facts[n] * m.invfacts[n-k] % m.mod * m.invfacts[k] % m.mod
}
