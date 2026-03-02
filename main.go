package main

import (
	"fmt"
	"math/rand"
	"sync"
	"errors"
)

type ConcurrentQueue struct{
	queue []int32
	mu sync.Mutex
}

func (q *ConcurrentQueue) Enqueue(num int32) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.queue = append(q.queue,num)

}


func(q *ConcurrentQueue) Dequeue() (int32,error) {
	q.mu.Lock()
	defer q.mu.Unlock()

	if len(q.queue) == 0 {
		return 0,errors.New("Concurrent Queue is empty")
	}

	num := q.queue[0]
	q.queue = q.queue[1:]
	return num,nil
}



func main(){
	var q ConcurrentQueue;
	q.queue = make([]int32, 0)

	var wg sync.WaitGroup
	iterations:= 1000000

	wg.Add(iterations)
	for i:=0; i<iterations;i++ {
		go func(){
			defer wg.Done()
			q.Enqueue(rand.Int31())
		}()
	}
	wg.Wait()

	fmt.Println(len(q.queue))

	wg.Add(iterations)
	for i:=0; i<iterations;i++ {
		go func(){
			defer wg.Done()
			_, err := q.Dequeue()
			if err != nil {
				panic("dequeue operation on empty queue !!")
			}
				
		}()
	}
	wg.Wait()
	fmt.Println(len(q.queue))


}