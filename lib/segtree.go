package lib

import (
	"math/bits"
)

type Segtree[S any] struct {
	_data []S
	_n    int
	_size int
	_op   func(S, S) S
	_e    S
}

func NewSegtree[S any](data []S, N int, op func(S, S) S, e S) *Segtree[S] {
	_size := 1 << (bits.Len(uint(N - 1)))
	_data := make([]S, 2*_size)
	for i := range _data {
		_data[i] = e
	}
	for i := 0; i < N; i++ {
		_data[_size+i] = data[i]
	}
	seg := &Segtree[S]{
		_data: _data,
		_n:    N,
		_size: _size,
		_op:   op,
		_e:    e,
	}
	seg.update()

	return seg
}

func (seg *Segtree[S]) _prod(i int) {
	seg._data[i] = seg._op(seg._data[2*i], seg._data[2*i+1])
}

func (seg *Segtree[S]) update() {
	for i := seg._size - 1; i >= 1; i-- {
		seg._prod(i)
	}
}

func (seg *Segtree[S]) Get(i int) S {
	return seg._data[seg._size+i]
}

func (seg *Segtree[S]) Prod(l int, r int) S {
	l += seg._size
	r += seg._size
	opl := seg._e
	opr := seg._e
	for l < r {
		if l&1 != 0 {
			opl = seg._op(opl, seg._data[l])
			l++
		}
		if r&1 != 0 {
			r--
			opr = seg._op(seg._data[r], opr)
		}
		l >>= 1
		r >>= 1
	}
	return seg._op(opl, opr)
}

func (seg *Segtree[S]) All() S {
	return seg._data[1]
}

func (seg *Segtree[S]) Set(i int, x S) {
	i += seg._size
	seg._data[i] = x
	i >>= 1
	for i != 0 {
		seg._prod(i)
		i >>= 1
	}
}

func (seg *Segtree[S]) MaxRight(l int, f func(S) bool) int {
	if l == seg._n {
		return seg._n
	}
	l += seg._size
	sum := seg._e
	for {
		for l&1 == 0 {
			l >>= 1
		}
		if !f(seg._op(sum, seg._data[l])) {
			for l < seg._size {
				l <<= 1
				if f(seg._op(sum, seg._data[l])) {
					sum = seg._op(sum, seg._data[l])
					l++
				}
			}
			return l - seg._size
		}
		sum = seg._op(sum, seg._data[l])
		l++
		if l&(l-1) == 0 {
			break
		}
	}
	return seg._n
}

func (seg *Segtree[S]) MinLeft(r int, f func(S) bool) int {
	if r == 0 {
		return 0
	}
	r += seg._size
	sum := seg._e
	for {
		r--
		for r&1 != 0 && r > 1 {
			r >>= 1
		}
		if !f(seg._op(seg._data[r], sum)) {
			for r < seg._size {
				r <<= 1
				r++
				if f(seg._op(seg._data[r], sum)) {
					sum = seg._op(seg._data[r], sum)
					r--
				}
			}
			return r + 1 - seg._size
		}
		sum = seg._op(seg._data[r], sum)
		if r&(r-1) == 0 {
			break
		}
	}
	return 0
}

type LazySegtree[S, F any] struct {
	_dataS       []S
	_dataF       []F
	_n           int
	_size        int
	_log         int
	_e           S
	_id          F
	_op          func(S, S) S
	_mapping     func(S, F) S
	_composition func(F, F) F
}

func NewLazySegtree[S, F any](
	data []S,
	op func(S, S) S,
	e S,
	composition func(F, F) F,
	id F,
	mapping func(S, F) S,
) *LazySegtree[S, F] {
	N := len(data)
	log := bits.Len(uint(N - 1))
	size := 1 << log
	_data := make([]S, 2*size)
	for i := size; i < len(_data); i++ {
		if i < size+N {
			_data[i] = data[i-size]
		} else {
			_data[i] = e
		}
	}
	_dataF := make([]F, size)
	for i := range _dataF {
		_dataF[i] = id
	}
	lseg := &LazySegtree[S, F]{
		_data,
		_dataF,
		N,
		size,
		log,
		e,
		id,
		op,
		mapping,
		composition,
	}
	lseg.update()
	return lseg
}

func (lseg *LazySegtree[S, F]) update() {
	for i := lseg._size - 1; i > 0; i-- {
		lseg._prod(i)
	}
}
func (lseg *LazySegtree[S, F]) _prod(i int) {
	lseg._dataS[i] = lseg._op(lseg._dataS[2*i], lseg._dataS[2*i+1])
}

func (lseg *LazySegtree[S, F]) propagate(i int) {
	lz := lseg._dataF[i]
	lseg._dataF[i] = lseg._id
	lseg._dataS[2*i] = lseg._mapping(lseg._dataS[2*i], lz)
	lseg._dataS[2*i+1] = lseg._mapping(lseg._dataS[2*i+1], lz)
	if 2*i < lseg._size {
		lseg._dataF[2*i] = lseg._composition(lz, lseg._dataF[2*i])
		lseg._dataF[2*i+1] = lseg._composition(lz, lseg._dataF[2*i+1])
	}
}

func (lseg *LazySegtree[S, F]) Prod(l int, r int) S {
	l += lseg._size
	r += lseg._size
	for i := lseg._log; i >= 1; i-- {
		if (l>>i)<<i != l {
			lseg.propagate(l >> i)
		}
		if (r>>i)<<i != r {
			lseg.propagate((r - 1) >> i)
		}
	}

	opl := lseg._e
	opr := lseg._e
	for l < r {
		if l&1 != 0 {
			opl = lseg._op(opl, lseg._dataS[l])
			l++
		}
		if r&1 != 0 {
			r--
			opr = lseg._op(lseg._dataS[r], opr)
		}
		l >>= 1
		r >>= 1
	}
	return lseg._op(opl, opr)
}

func (lseg *LazySegtree[S, F]) AllProd() S {
	return lseg._dataS[1]
}

func (lseg *LazySegtree[S, F]) Apply(l int, r int, f F) {
	l += lseg._size
	r += lseg._size
	l2, r2 := l, r
	for i := lseg._log; i >= 1; i-- {
		if (l>>i)<<i != l {
			lseg.propagate(l >> i)
		}
		if (r>>i)<<i != r {
			lseg.propagate((r - 1) >> i)
		}
	}

	for l != r {
		if l&1 == 1 {
			lseg._dataS[l] = lseg._mapping(lseg._dataS[l], f)
			if l < lseg._size {
				lseg._dataF[l] = lseg._composition(f, lseg._dataF[l])
			}
			l++
		}
		if r&1 == 1 {
			r--
			lseg._dataS[r] = lseg._mapping(lseg._dataS[r], f)
			if r < lseg._size {
				lseg._dataF[r] = lseg._composition(f, lseg._dataF[r])
			}
		}
		l >>= 1
		r >>= 1
	}

	for i := 1; i <= lseg._log; i++ {
		if (l2>>i)<<i != l2 {
			lseg._prod(l2 >> i)
		}
		if (r2>>i)<<i != r2 {
			lseg._prod((r2 - 1) >> i)
		}
	}
}

func (lseg *LazySegtree[S, F]) AllApply(f F) {
	lseg._dataF[1] = lseg._composition(f, lseg._dataF[1])
	lseg._dataS[1] = lseg._mapping(lseg._dataS[1], f)
}

func (lseg *LazySegtree[S, F]) Get(p int) S {
	p += lseg._size
	for i := lseg._log; i > 0; i-- {
		lseg.propagate(p >> i)
	}
	return lseg._dataS[p]
}

func (lseg *LazySegtree[S, F]) Set(p int, a S) {
	p += lseg._size
	for i := lseg._log; i > 0; i-- {
		lseg.propagate(p >> i)
	}
	lseg._dataS[p] = a
	p >>= 1
	for p != 0 {
		lseg._prod(p)
		p >>= 1
	}
}
