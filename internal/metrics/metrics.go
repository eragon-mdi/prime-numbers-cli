package metrics

import "sync/atomic"

type metricUint64 uint64

func (m *metricUint64) Inc() {
	atomic.AddUint64((*uint64)(m), 1)
}

func (m *metricUint64) Add(i int) {
	atomic.AddUint64((*uint64)(m), uint64(i))
}

func (m *metricUint64) Load() uint64 {
	return atomic.LoadUint64((*uint64)(m))
}

type Metrics struct {
	RangeLen            metricUint64
	CountStarted        metricUint64
	CountFinished       metricUint64
	CoutFindedPrimaries metricUint64
}

func New() *Metrics {
	return &Metrics{
		RangeLen:            0,
		CoutFindedPrimaries: 0,
		CountStarted:        0,
	}
}
