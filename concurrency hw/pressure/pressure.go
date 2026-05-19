package pressure

import (
	"concur2/coordinate"
	"context"
	"fmt"
	"math/rand"
	"sync"
	"time"
)

func Pressure(ctx context.Context, wg *sync.WaitGroup, transferPoint chan<- int, n int, coordinates string) {
	defer wg.Done()

	for {
		select {
		case <-ctx.Done():
			fmt.Println("Работа датчика измерения давления завершена.")
			return
		default:
			fmt.Println("Начало работы датчика измерения давления..")
			time.Sleep(1 * time.Second)
			pressure := rand.Intn(765-745+1) + 745
			fmt.Printf("Давление: %d мм рт. ст. (Координаты датчика: %s)\n", pressure, coordinates)
			transferPoint <- pressure
		}
	}
}

func PressurePool(ctx context.Context, pressureSensorCount int) <-chan int {
	pressureTransferPoint := make(chan int)

	wg := &sync.WaitGroup{}
	for i := 1; i <= pressureSensorCount; i++ {
		wg.Add(1)
		go Pressure(ctx, wg, pressureTransferPoint, i, coordinate.SensorCoordinates(i))
	}

	go func() {
		wg.Wait()
		close(pressureTransferPoint)
	}()
	return pressureTransferPoint
}
