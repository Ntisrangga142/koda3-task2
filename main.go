package main

import (
	"fmt"
	"log"
	"minitask/minitask"
	"sync"
	"time"
)

func main() {
	fmt.Printf("======================= Nomor 1 =======================\n\n")
	log.Printf("Wake Up Early\n")
	go minitask.MakeCoffee()
	go minitask.Shower()
	go minitask.Breakfast()
	go minitask.Jogging()
	go minitask.TidyUp()
	time.Sleep(60 * time.Millisecond)
	log.Printf("Ready to Go to Work\n")
	fmt.Println()

	// Nomor 2
	var wg sync.WaitGroup
	fmt.Printf("======================= Nomor 2 =======================\n\n")
	pesan_1 := minitask.NewPesan("Titus", "Hallo 1")
	pesan_2 := minitask.NewPesan("Inkam", "Hallo 2")
	pesan_3 := minitask.NewPesan("Anggi", "Hallo 3")
	pesan_4 := minitask.NewPesan("Feder", "Hallo 4")
	pesan_5 := minitask.NewPesan("Febri", "Hallo 5")

	var channel = make(chan minitask.Pesan)

	wg.Add(1)
	go minitask.PapanTulis(channel, &wg)

	pesan_1.MengirimPesan(channel)
	pesan_2.MengirimPesan(channel)
	pesan_3.MengirimPesan(channel)
	pesan_4.MengirimPesan(channel)
	pesan_5.MengirimPesan(channel)

	close(channel)

	//Nomor 3
	var mu sync.Mutex
	chn := make(chan string, 6)

	penghuni := []string{"Andi", "Inkam", "Bonai", "Slamet", "Fepp", "Sdck"}

	for _, v := range penghuni {
		wg.Add(1)
		go minitask.UsingMicrowave(&wg, chn, &mu, v)
	}

	wg.Wait()
	close(chn)

	fmt.Printf("\n======================= Nomor 3 =======================\n\n")
	for msg := range chn {
		log.Println(msg)
	}
}
