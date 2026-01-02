package main

import (
	"fmt"
	"sync"
	
)

type Counter struct {
mu sync.Mutex
count int
}

func (Cou *Counter)Increase(){
	Cou.mu.Lock()
	Cou.count++
	Cou.mu.Unlock()
}

func (Cou *Counter)Value()int{
	Cou.mu.Lock()
	defer Cou.mu.Unlock()
	return Cou.count
}

func main(){
	fmt.Println("启动 100 个协程,每个协程累加 10 次..")
	Cou:= &Counter{}
	var wg sync.WaitGroup
	for i:=0;i<100;i++{
		wg.Add(1)
		go func(){
			for j:=0;j<10;j++{
				Cou.Increase()
			}
			wg.Done()
		}()
	}

	
		wg.Wait()

	fmt.Println("最终计数：",Cou.Value())
}