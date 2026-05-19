package main

import (
	"concur2/humidity"
	"concur2/pressure"
	seismicactivity "concur2/seismicActivity"
	"context"
	"fmt"
	"sync"
	"time"
)

func main() {
	var pressuresValueCounter []int
	var humidityValueCounter []int
	var seismicValueCounter []int

	mtx := sync.Mutex{}

	pressureContext, pressureCancel := context.WithCancel(context.Background())
	humidityContext, humidityCancel := context.WithCancel(context.Background())
	seismicContext, seismicCancel := context.WithCancel(context.Background())

	humidityTransferPoint := humidity.HumidityPool(humidityContext, 6)
	pressureTransferPoint := pressure.PressurePool(pressureContext, 7)
	seismicTransferPoint := seismicactivity.SeismicActivityPool(seismicContext, 10)

	go func() {
		time.Sleep(3 * time.Second)
		humidityCancel()
	}()

	go func() {
		time.Sleep(3 * time.Second)
		seismicCancel()
	}()

	go func() {
		time.Sleep(3 * time.Second)
		pressureCancel()
	}()

	wg := &sync.WaitGroup{}
	wg.Add(1)
	go func() {
		defer wg.Done()
		for pressureValue := range pressureTransferPoint {
			mtx.Lock()
			pressuresValueCounter = append(pressuresValueCounter, pressureValue)
			mtx.Unlock()
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		for humidityValue := range humidityTransferPoint {
			mtx.Lock()
			humidityValueCounter = append(humidityValueCounter, humidityValue)
			mtx.Unlock()
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		for seismicValue := range seismicTransferPoint {
			mtx.Lock()
			seismicValueCounter = append(seismicValueCounter, seismicValue)
			mtx.Unlock()
		}
	}()

	wg.Wait()

	fmt.Println("Всего показаний собрано: ", len(pressuresValueCounter)+len(humidityValueCounter)+len(seismicValueCounter))
	fmt.Println("Показаний сейсмической активности собрано: ", len(seismicValueCounter))
	fmt.Println("Показаний влажности собрано: ", len(humidityValueCounter))
	fmt.Println("Показаний давления собрано: ", len(pressuresValueCounter))
}
