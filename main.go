package main

import (
	"errors"
	"fmt"
)

type Deque struct {
	Items []int
}

func (d *Deque) PushFront(item int) {
	d.Items = append(d.Items, item)
}

func (d *Deque) PushBack(item int) {
	res := append([]int{item}, d.Items...)
	d.Items = res
}
func (d *Deque) PopFront() (int, error) {
	if len(d.Items) == 0 {
		return -1, errors.New("pop from empty deque")
	}
	lastItem := d.Items[len(d.Items)-1]
	d.Items = d.Items[:len(d.Items)-1]
	return lastItem, nil
}
func (d *Deque) PopBack() (int, error) {
	if len(d.Items) == 0 {
		return -1, errors.New("pop from empty deque")
	}
	fstItem := d.Items[0]
	d.Items = d.Items[1:]
	return fstItem, nil
}
func (d *Deque) IsEmpty() bool {
	return len(d.Items) == 0
}
func (d *Deque) Size() int {
	return len(d.Items)
}
func (d *Deque) Clear() {
	d.Items = []int{}
}

func NewDeque() *Deque {
	return &Deque{}
}
func main() {
	d := NewDeque()
	d.PushFront(1)
	d.PushFront(2)
	d.PushFront(3)
	d.PushBack(21)
	d.PushFront(7)
	fmt.Printf("start condtion: %v\n", d.Items)

	d.PopBack()
	d.PopBack()
	d.PopFront()
	fmt.Printf("after pops: %v\n", d.Items)
}
