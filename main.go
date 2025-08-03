package main

import (
	"fmt"
	"log"
	"math/rand"
	"sync"
	"time"
)

var wg sync.WaitGroup

func SayGreetings(greeting string, times int) {
	for range times {
		log.Println(greeting)
		d := time.Second * time.Duration(rand.Intn(5)) / 2
		time.Sleep(d)
	}
	wg.Done()

}
func main() {
	// log.SetFlags(0)
	// wg.Add(2)
	// go SayGreetings("Hi", 10)
	// go SayGreetings("Hello", 10)
	// wg.Wait()

	//fmt.Println(Triple(5))

	// func() {
	// 	var x = 0
	// 	for i := 0; i < 3; i++ {
	// 		defer fmt.Println("a:", i+x)
	// 	}
	// 	x = 10
	// }()
	// fmt.Println()
	// func() {
	// 	var x = 0
	// 	for i := 0; i < 3; i++ {
	// 		defer func() {
	// 			fmt.Println("b:", i+x)
	// 		}()
	// 	}
	// 	x = 10
	// }()

	var a = 123
	go func(x int) {
		time.Sleep(time.Second)
		fmt.Println(x, a)
	}(a)
	a = 789
	time.Sleep(time.Second * 2)

}
