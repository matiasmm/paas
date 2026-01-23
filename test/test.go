package main

import (
	"fmt"
	"sync"
)


func print(x int, ch chan int) {
	fmt.Println(x);
	fmt.Println("Sending", x, "to channel");
	ch <- x;
}

func main() {
	ch := make(chan int);

	var wg sync.WaitGroup;
	
	for i:= range 10 {
		wg.Add(1);
		go func() {
			defer wg.Done();
			print(i, ch);
		}();
	}

	go func () {
		wg.Wait();
		close(ch);
	}();

	for v := range ch {
		fmt.Println("Received", v, "from channel");
	}


}