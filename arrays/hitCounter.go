package arrays

type HitCounter struct {
	TimeStampQueue *[]int
}

//func Constructor() HitCounter {
//	return HitCounter{
//		TimeStampQueue : &[]int{},
//	}
//}

func (this *HitCounter) evcitOldRequest(timestamp int) {

	for i := len(*(this.TimeStampQueue)) - 1; i >= 0; i-- {
		if timestamp-(*this.TimeStampQueue)[i] >= 300 {
			(*this.TimeStampQueue) = (*this.TimeStampQueue)[i+1:]
			return
		}
	}

}

func (this *HitCounter) Hit(timestamp int) {
	*this.TimeStampQueue = append(*this.TimeStampQueue, timestamp)
}

func (this *HitCounter) GetHits(timestamp int) int {
	this.evcitOldRequest(timestamp)
	return len((*this.TimeStampQueue))
}

/**
 * Your HitCounter object will be instantiated and called as such:
 * obj := Constructor();
 * obj.Hit(timestamp);
 * param_2 := obj.GetHits(timestamp);
 */
