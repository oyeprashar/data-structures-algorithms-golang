package arrays

import "sync"

type HitCounterThreadSafe struct {
	TimeStampQueue *[]int
	lock           sync.Mutex
}

func NewHitCounterThreadSafe() HitCounterThreadSafe {
	return HitCounterThreadSafe{
		TimeStampQueue: &[]int{},
		lock:           sync.Mutex{},
	}
}

func (this *HitCounterThreadSafe) evcitOldRequestThreadSafe(timestamp int) {

	for i := len(*(this.TimeStampQueue)) - 1; i >= 0; i-- {
		if timestamp-(*this.TimeStampQueue)[i] >= 300 {
			(*this.TimeStampQueue) = (*this.TimeStampQueue)[i+1:]
			return
		}
	}

}

func (this *HitCounterThreadSafe) HitThreadSafe(timestamp int) {
	this.lock.Lock()
	defer this.lock.Unlock()
	*this.TimeStampQueue = append(*this.TimeStampQueue, timestamp)
}

func (this *HitCounterThreadSafe) GetHitsThreadSafe(timestamp int) int {
	this.lock.Lock()
	defer this.lock.Unlock()
	this.evcitOldRequestThreadSafe(timestamp)
	return len((*this.TimeStampQueue))
}

/**
 * Your HitCounter object will be instantiated and called as such:
 * obj := Constructor();
 * obj.Hit(timestamp);
 * param_2 := obj.GetHits(timestamp);
 */
