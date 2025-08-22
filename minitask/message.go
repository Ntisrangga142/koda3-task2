package minitask

import (
	"fmt"
	"sync"
)

type Pesan struct {
	Pemilik string
	Konten  string
}

func NewPesan(pemilik, konten string) Pesan {
	return Pesan{
		Pemilik: pemilik,
		Konten:  konten,
	}
}

func (x Pesan) MengirimPesan(channel chan Pesan) {
	channel <- x
}

func PapanTulis(channel chan Pesan, wg *sync.WaitGroup) {
	defer wg.Done()

	for pesan := range channel {
		fmt.Printf("Pemilik : %s\n", pesan.Pemilik)
		fmt.Printf("Konten  : %s\n", pesan.Konten)
	}
}
