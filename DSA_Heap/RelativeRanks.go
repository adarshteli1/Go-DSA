package dsaheap

import (
	"container/heap"
	"strconv"
)

func RelativeRank(nums []int) []string {
	h := &MaxHeapAthlete{}
	heap.Init(h)
	for i, val := range nums {
		heap.Push(h, Athelete{Score: val, idx: i})
	}
	res := make([]string, len(nums))
	for i := 0; 0 < h.Len(); i++ {
		top := heap.Pop(h).(Athelete)
		switch i {
		case 0:
			res[top.idx] = "Gold medal"
		case 1:
			res[top.idx] = "Silver Medal"
		case 2:
			res[top.idx] = "Bronze Medal"
		default:
			res[top.idx] = strconv.Itoa(i + 1)
		}
	}
	return res

}

type Athelete struct {
	Score int
	idx   int
}

type MaxHeapAthlete []Athelete

func (h MaxHeapAthlete) Len() int {
	return len(h)
}
func (h MaxHeapAthlete) Less(i, j int) bool {
	return h[i].Score > h[j].Score
}
func (h MaxHeapAthlete) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
}

func (h *MaxHeapAthlete) Push(val any) {
	*h = append(*h, val.(Athelete))
}

func (h *MaxHeapAthlete) Pop() any {
	old := *h
	x := old[len(old)-1]
	*h = old[:len(old)-1]
	return x
}
