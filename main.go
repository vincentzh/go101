package main

import (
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
	log.SetFlags(0)
	wg.Add(2)
	go SayGreetings("Hi", 10)
	go SayGreetings("Hello", 10)
	wg.Wait()

}
