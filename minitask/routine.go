package minitask

import (
	"log"
	"time"
)

func MakeCoffee() {
	time.Sleep(10 * time.Millisecond)
	log.Printf("Drink Coffee")
}

func Jogging() {
	time.Sleep(20 * time.Millisecond)
	log.Printf("Jogging")
}

func Shower() {
	time.Sleep(30 * time.Millisecond)
	log.Printf("Shower")
}

func Breakfast() {
	time.Sleep(40 * time.Millisecond)
	log.Printf("Breakfast")
}

func TidyUp() {
	time.Sleep(50 * time.Millisecond)
	log.Printf("TidyUp Bed")
}
