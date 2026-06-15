package main

import (
	"fmt"
	"time"
)

func MySleep(d time.Duration) {
	timer := time.NewTimer(d)
	<-timer.C
}
func main() {
	fmt.Println("Start:", time.Now())
	MySleep(2 * time.Second)
	fmt.Println("End:", time.Now())
}
