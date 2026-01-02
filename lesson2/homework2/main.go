package main

import (
	"fmt"
	"sync"
	"time"
)

func dowmload(filename string,wg *sync.WaitGroup,result chan<- string){
	defer wg.Done()
	time.Sleep(time.Second)
	result<-filename+" 下载完成"
}

func main(){
	var wg sync.WaitGroup
	var names =[]string{"file1.zip","file2.pdf","file3.mp4"}
	ch:=make(chan string,3)
	fmt.Println("开始下载3个文件...")
	for i:=0;i<3;i++{
		wg.Add(1)
		go dowmload(names[i],&wg,ch)
	}
	
	go func(){
		wg.Wait()
		close(ch)
	}()
	for value:=range ch{
		fmt.Println(value)
	}
	
	fmt.Println("所有文件下载完成!")
	
}