package main

import (
	"channel/feature"
	"fmt"
	"sync"
	"time"
)

type menu struct {
	menu string
	durasi int
}

func order(timer *int, menu *string, sm *sync.Mutex, wg *sync.WaitGroup) {
	defer sm.Unlock()
	defer wg.Done()
	
	for progres := range *timer{
		fmt.Printf("Menu %s Process dalam (%d) Detik\n", *menu, *timer - progres)
		time.Sleep(time.Second)
	}
	fmt.Printf("Menu %s Siap Dihidangkan\n", *menu)
	time.Sleep(time.Second)

}

func main() {
	feature.CallClear()
	fmt.Println("Mulai Pesanan: ")
	time.Sleep(time.Second)

	wg := sync.WaitGroup{}
	// ch := make(chan string)
	sm := sync.Mutex{}

	menu := []menu{
		{
			menu: "Nasi Goreng",
			durasi: 5,
		},
		{
			menu: "Mie Goreng",
			durasi: 3,
		},
		{
			menu: "Kopi Luwak",
			durasi: 2,
		},
		{
			menu: "Es Teh",
			durasi: 2,
		},
		{
			menu: "Nasi Rebus",
			durasi: 4,
		},
	}
	defer sm.Lock()
	wg.Add(len(menu))
	for _, men := range menu{	
		sm.Lock()
		go order(&men.durasi, &men.menu, &sm, &wg)
	}
	wg.Wait()

}
