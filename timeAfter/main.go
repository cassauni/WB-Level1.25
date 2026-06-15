package main

import (
	"fmt"
	"time"
)

func MySleep(tempo time.Duration) {
	<-time.After(tempo)
}
func main() {
	fmt.Println("Start:", time.Now())
	MySleep(2 * time.Second)
	fmt.Println("End:", time.Now())
}
